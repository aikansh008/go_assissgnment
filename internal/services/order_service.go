package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"delivery-management-system/internal/database"
	"delivery-management-system/internal/models"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

var (
	ErrOrderNotFound      = errors.New("order not found")
	ErrOrderNotEditable   = errors.New("order cannot be modified")
	ErrInvalidTransition  = errors.New("invalid status transition")
	ErrUnauthorized       = errors.New("unauthorized access")
)

// OrderService handles order operations and tracking
type OrderService struct {
	orderRepo   *database.OrderRepository
	redisClient *redis.Client
	mu          sync.RWMutex
	ctx         context.Context
}

// NewOrderService creates a new order service
func NewOrderService(orderRepo *database.OrderRepository, redisClient *redis.Client) *OrderService {
	service := &OrderService{
		orderRepo:   orderRepo,
		redisClient: redisClient,
		ctx:         context.Background(),
	}
	
	// Start the order tracking goroutine
	go service.startOrderTracking()
	
	return service
}

// CreateOrder creates a new order
func (s *OrderService) CreateOrder(customerID uuid.UUID, req models.CreateOrderRequest) (*models.Order, error) {
	order := &models.Order{
		ID:              uuid.New(),
		CustomerID:      customerID,
		Items:           req.Items,
		Status:          models.StatusCreated,
		PickupAddress:   req.PickupAddress,
		DeliveryAddress: req.DeliveryAddress,
		TotalAmount:     req.TotalAmount,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	err := s.orderRepo.Create(order)
	if err != nil {
		return nil, err
	}

	// Cache order in Redis for real-time tracking
	s.cacheOrder(order)

	// Queue order for processing
	s.queueOrderForProcessing(order.ID)

	return order, nil
}

// GetOrderByID retrieves an order by ID
func (s *OrderService) GetOrderByID(orderID uuid.UUID, userID uuid.UUID, userRole string) (*models.Order, error) {
	order, err := s.orderRepo.GetByID(orderID)
	if err != nil {
		return nil, ErrOrderNotFound
	}

	// Check authorization
	if userRole != string(models.RoleAdmin) && order.CustomerID != userID {
		return nil, ErrUnauthorized
	}

	return order, nil
}

// GetOrdersByCustomer retrieves orders for a customer
func (s *OrderService) GetOrdersByCustomer(customerID uuid.UUID, page, limit int) (*models.OrderListResponse, error) {
	offset := (page - 1) * limit
	orders, total, err := s.orderRepo.GetByCustomerID(customerID, limit, offset)
	if err != nil {
		return nil, err
	}

	// Convert to slice of orders instead of pointers
	orderList := make([]models.Order, len(orders))
	for i, order := range orders {
		orderList[i] = *order
	}

	return &models.OrderListResponse{
		Orders: orderList,
		Total:  total,
		Page:   page,
		Limit:  limit,
	}, nil
}

// GetAllOrders retrieves all orders (admin only)
func (s *OrderService) GetAllOrders(page, limit int, status string) (*models.OrderListResponse, error) {
	offset := (page - 1) * limit
	orders, total, err := s.orderRepo.GetAll(limit, offset, status)
	if err != nil {
		return nil, err
	}

	// Convert to slice of orders instead of pointers
	orderList := make([]models.Order, len(orders))
	for i, order := range orders {
		orderList[i] = *order
	}

	return &models.OrderListResponse{
		Orders: orderList,
		Total:  total,
		Page:   page,
		Limit:  limit,
	}, nil
}

// UpdateOrderStatus updates an order's status
func (s *OrderService) UpdateOrderStatus(orderID uuid.UUID, userID uuid.UUID, userRole string, req models.UpdateOrderStatusRequest) error {
	order, err := s.orderRepo.GetByID(orderID)
	if err != nil {
		return ErrOrderNotFound
	}

	// Check authorization
	if userRole != string(models.RoleAdmin) && order.CustomerID != userID {
		return ErrUnauthorized
	}

	// For customers, only allow cancellation
	if userRole == string(models.RoleCustomer) && req.Status != models.StatusCancelled {
		return ErrUnauthorized
	}

	// Check if transition is valid
	if !order.Status.CanTransitionTo(req.Status) {
		return ErrInvalidTransition
	}

	err = s.orderRepo.UpdateStatus(orderID, req.Status, req.Notes)
	if err != nil {
		return err
	}

	// Update cache
	order.Status = req.Status
	order.UpdatedAt = time.Now()
	s.cacheOrder(order)

	// Publish status change event
	s.publishStatusChange(orderID, req.Status)

	return nil
}

// CancelOrder cancels an order
func (s *OrderService) CancelOrder(orderID uuid.UUID, userID uuid.UUID, userRole string) error {
	return s.UpdateOrderStatus(orderID, userID, userRole, models.UpdateOrderStatusRequest{
		Status: models.StatusCancelled,
		Notes:  "Order cancelled by user",
	})
}

// TrackOrder returns real-time tracking information
func (s *OrderService) TrackOrder(orderID uuid.UUID, userID uuid.UUID, userRole string) (*models.Order, error) {
	// First check cache for real-time data
	cachedOrder, err := s.getCachedOrder(orderID)
	if err == nil && cachedOrder != nil {
		// Check authorization
		if userRole != string(models.RoleAdmin) && cachedOrder.CustomerID != userID {
			return nil, ErrUnauthorized
		}
		return cachedOrder, nil
	}

	// Fallback to database
	return s.GetOrderByID(orderID, userID, userRole)
}

// cacheOrder stores order in Redis for real-time tracking
func (s *OrderService) cacheOrder(order *models.Order) {
	orderJSON, err := json.Marshal(order)
	if err != nil {
		log.Printf("Failed to marshal order for caching: %v", err)
		return
	}

	key := fmt.Sprintf("order:%s", order.ID.String())
	err = s.redisClient.Set(s.ctx, key, orderJSON, 24*time.Hour).Err()
	if err != nil {
		log.Printf("Failed to cache order: %v", err)
	}
}

// getCachedOrder retrieves order from Redis cache
func (s *OrderService) getCachedOrder(orderID uuid.UUID) (*models.Order, error) {
	key := fmt.Sprintf("order:%s", orderID.String())
	orderJSON, err := s.redisClient.Get(s.ctx, key).Result()
	if err != nil {
		return nil, err
	}

	var order models.Order
	err = json.Unmarshal([]byte(orderJSON), &order)
	if err != nil {
		return nil, err
	}

	return &order, nil
}

// queueOrderForProcessing adds order to processing queue
func (s *OrderService) queueOrderForProcessing(orderID uuid.UUID) {
	err := s.redisClient.LPush(s.ctx, "order_processing_queue", orderID.String()).Err()
	if err != nil {
		log.Printf("Failed to queue order for processing: %v", err)
	}
}

// publishStatusChange publishes status change event
func (s *OrderService) publishStatusChange(orderID uuid.UUID, status models.OrderStatus) {
	event := map[string]interface{}{
		"order_id":   orderID.String(),
		"status":     status,
		"timestamp":  time.Now(),
	}

	eventJSON, err := json.Marshal(event)
	if err != nil {
		log.Printf("Failed to marshal status change event: %v", err)
		return
	}

	channel := fmt.Sprintf("order_status:%s", orderID.String())
	err = s.redisClient.Publish(s.ctx, channel, eventJSON).Err()
	if err != nil {
		log.Printf("Failed to publish status change: %v", err)
	}
}

// startOrderTracking starts the background order tracking system
func (s *OrderService) startOrderTracking() {
	log.Println("Starting order tracking system...")
	
	ticker := time.NewTicker(30 * time.Second) // Check every 30 seconds
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.processOrderQueue()
		}
	}
}

// processOrderQueue processes orders in the queue for automatic status updates
func (s *OrderService) processOrderQueue() {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Get orders that need processing
	orders, err := s.orderRepo.GetOrdersByStatus(models.StatusCreated)
	if err != nil {
		log.Printf("Failed to get created orders: %v", err)
		return
	}

	for _, order := range orders {
		// Simulate automatic progression after 2 minutes
		if time.Since(order.CreatedAt) > 2*time.Minute {
			s.autoUpdateOrderStatus(order, models.StatusDispatched, "Automatically dispatched")
		}
	}

	// Process dispatched orders
	orders, err = s.orderRepo.GetOrdersByStatus(models.StatusDispatched)
	if err != nil {
		log.Printf("Failed to get dispatched orders: %v", err)
		return
	}

	for _, order := range orders {
		// Simulate automatic progression after 3 minutes
		if time.Since(order.UpdatedAt) > 3*time.Minute {
			s.autoUpdateOrderStatus(order, models.StatusInTransit, "Order is now in transit")
		}
	}

	// Process in-transit orders
	orders, err = s.orderRepo.GetOrdersByStatus(models.StatusInTransit)
	if err != nil {
		log.Printf("Failed to get in-transit orders: %v", err)
		return
	}

	for _, order := range orders {
		// Simulate automatic progression after 5 minutes
		if time.Since(order.UpdatedAt) > 5*time.Minute {
			s.autoUpdateOrderStatus(order, models.StatusDelivered, "Order delivered successfully")
		}
	}
}

// autoUpdateOrderStatus automatically updates order status
func (s *OrderService) autoUpdateOrderStatus(order *models.Order, newStatus models.OrderStatus, notes string) {
	err := s.orderRepo.UpdateStatus(order.ID, newStatus, notes)
	if err != nil {
		log.Printf("Failed to auto-update order %s status: %v", order.ID, err)
		return
	}

	// Update cache
	order.Status = newStatus
	order.UpdatedAt = time.Now()
	s.cacheOrder(order)

	// Publish status change event
	s.publishStatusChange(order.ID, newStatus)

	log.Printf("Order %s automatically updated to %s", order.ID, newStatus)
}
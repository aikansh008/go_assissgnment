package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

// OrderStatus represents the possible states of an order
type OrderStatus string

const (
	StatusCreated    OrderStatus = "created"
	StatusDispatched OrderStatus = "dispatched"
	StatusInTransit  OrderStatus = "in_transit"
	StatusDelivered  OrderStatus = "delivered"
	StatusCancelled  OrderStatus = "cancelled"
)

// Order represents a delivery order
type Order struct {
	ID              uuid.UUID     `json:"id" db:"id"`
	CustomerID      uuid.UUID     `json:"customer_id" db:"customer_id"`
	Items           Items         `json:"items" db:"items"`
	Status          OrderStatus   `json:"status" db:"status"`
	PickupAddress   string        `json:"pickup_address" db:"pickup_address"`
	DeliveryAddress string        `json:"delivery_address" db:"delivery_address"`
	TotalAmount     float64       `json:"total_amount" db:"total_amount"`
	CreatedAt       time.Time     `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time     `json:"updated_at" db:"updated_at"`
	StatusHistory   []StatusEvent `json:"status_history,omitempty"`
}

// Item represents an item in an order
type Item struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Quantity    int     `json:"quantity"`
	Price       float64 `json:"price"`
}

// Items is a slice of Item that implements database scanner interfaces
type Items []Item

// Value implements the driver.Valuer interface for database storage
func (items Items) Value() (driver.Value, error) {
	return json.Marshal(items)
}

// Scan implements the sql.Scanner interface for database retrieval
func (items *Items) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}
	
	return json.Unmarshal(bytes, items)
}

// StatusEvent represents a status change event
type StatusEvent struct {
	ID        uuid.UUID   `json:"id" db:"id"`
	OrderID   uuid.UUID   `json:"order_id" db:"order_id"`
	Status    OrderStatus `json:"status" db:"status"`
	ChangedAt time.Time   `json:"changed_at" db:"changed_at"`
	Notes     string      `json:"notes" db:"notes"`
}

// CreateOrderRequest represents a request to create a new order
type CreateOrderRequest struct {
	Items           []Item  `json:"items" binding:"required,min=1"`
	PickupAddress   string  `json:"pickup_address" binding:"required"`
	DeliveryAddress string  `json:"delivery_address" binding:"required"`
	TotalAmount     float64 `json:"total_amount" binding:"required,gt=0"`
}

// UpdateOrderStatusRequest represents a request to update order status
type UpdateOrderStatusRequest struct {
	Status OrderStatus `json:"status" binding:"required"`
	Notes  string      `json:"notes,omitempty"`
}

// OrderListResponse represents a paginated list of orders
type OrderListResponse struct {
	Orders []Order `json:"orders"`
	Total  int     `json:"total"`
	Page   int     `json:"page"`
	Limit  int     `json:"limit"`
}

// GetNextStatus returns the next logical status in the order lifecycle
func (s OrderStatus) GetNextStatus() OrderStatus {
	switch s {
	case StatusCreated:
		return StatusDispatched
	case StatusDispatched:
		return StatusInTransit
	case StatusInTransit:
		return StatusDelivered
	default:
		return s // No further progression for delivered or cancelled
	}
}

// CanTransitionTo checks if the current status can transition to the target status
func (s OrderStatus) CanTransitionTo(target OrderStatus) bool {
	// Can always cancel an order unless it's already delivered or cancelled
	if target == StatusCancelled {
		return s != StatusDelivered && s != StatusCancelled
	}
	
	// Cannot transition from cancelled or delivered
	if s == StatusCancelled || s == StatusDelivered {
		return false
	}
	
	// Check valid forward transitions
	switch s {
	case StatusCreated:
		return target == StatusDispatched
	case StatusDispatched:
		return target == StatusInTransit
	case StatusInTransit:
		return target == StatusDelivered
	default:
		return false
	}
}
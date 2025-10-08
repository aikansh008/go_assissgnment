package database

import (
	"database/sql"
	"fmt"
	"strings"

	"delivery-management-system/internal/models"
	"github.com/google/uuid"
)

// OrderRepository handles order database operations
type OrderRepository struct {
	db *sql.DB
}

// NewOrderRepository creates a new order repository
func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

// Create creates a new order
func (r *OrderRepository) Create(order *models.Order) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Insert order
	query := `
		INSERT INTO orders (id, customer_id, items, status, pickup_address, delivery_address, total_amount, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err = tx.Exec(query, order.ID, order.CustomerID, order.Items, order.Status, order.PickupAddress, order.DeliveryAddress, order.TotalAmount, order.CreatedAt, order.UpdatedAt)
	if err != nil {
		return err
	}

	// Insert initial status history
	statusQuery := `
		INSERT INTO order_status_history (id, order_id, status, changed_at, notes)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err = tx.Exec(statusQuery, uuid.New(), order.ID, order.Status, order.CreatedAt, "Order created")
	if err != nil {
		return err
	}

	return tx.Commit()
}

// GetByID retrieves an order by ID
func (r *OrderRepository) GetByID(id uuid.UUID) (*models.Order, error) {
	order := &models.Order{}
	query := `
		SELECT id, customer_id, items, status, pickup_address, delivery_address, total_amount, created_at, updated_at
		FROM orders 
		WHERE id = $1
	`
	err := r.db.QueryRow(query, id).Scan(
		&order.ID, &order.CustomerID, &order.Items, &order.Status, &order.PickupAddress, &order.DeliveryAddress, &order.TotalAmount, &order.CreatedAt, &order.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	// Load status history
	history, err := r.getStatusHistory(id)
	if err != nil {
		return nil, err
	}
	order.StatusHistory = history

	return order, nil
}

// GetByCustomerID retrieves orders for a specific customer
func (r *OrderRepository) GetByCustomerID(customerID uuid.UUID, limit, offset int) ([]*models.Order, int, error) {
	var orders []*models.Order
	var total int

	// Get total count
	countQuery := `SELECT COUNT(*) FROM orders WHERE customer_id = $1`
	err := r.db.QueryRow(countQuery, customerID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get orders
	query := `
		SELECT id, customer_id, items, status, pickup_address, delivery_address, total_amount, created_at, updated_at
		FROM orders 
		WHERE customer_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`
	rows, err := r.db.Query(query, customerID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	for rows.Next() {
		order := &models.Order{}
		err := rows.Scan(
			&order.ID, &order.CustomerID, &order.Items, &order.Status, &order.PickupAddress, &order.DeliveryAddress, &order.TotalAmount, &order.CreatedAt, &order.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		orders = append(orders, order)
	}

	return orders, total, nil
}

// GetAll retrieves all orders (admin function)
func (r *OrderRepository) GetAll(limit, offset int, status string) ([]*models.Order, int, error) {
	var orders []*models.Order
	var total int
	var args []interface{}
	var whereClause string

	// Build where clause if status is specified
	if status != "" {
		whereClause = "WHERE status = $1"
		args = append(args, status)
	}

	// Get total count
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM orders %s", whereClause)
	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Add limit and offset to args
	args = append(args, limit, offset)
	limitClause := fmt.Sprintf("LIMIT $%d OFFSET $%d", len(args)-1, len(args))

	// Get orders
	query := fmt.Sprintf(`
		SELECT id, customer_id, items, status, pickup_address, delivery_address, total_amount, created_at, updated_at
		FROM orders 
		%s
		ORDER BY created_at DESC
		%s
	`, whereClause, limitClause)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	for rows.Next() {
		order := &models.Order{}
		err := rows.Scan(
			&order.ID, &order.CustomerID, &order.Items, &order.Status, &order.PickupAddress, &order.DeliveryAddress, &order.TotalAmount, &order.CreatedAt, &order.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		orders = append(orders, order)
	}

	return orders, total, nil
}

// UpdateStatus updates an order's status
func (r *OrderRepository) UpdateStatus(orderID uuid.UUID, status models.OrderStatus, notes string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Update order status
	query := `UPDATE orders SET status = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2`
	_, err = tx.Exec(query, status, orderID)
	if err != nil {
		return err
	}

	// Insert status history
	statusQuery := `
		INSERT INTO order_status_history (id, order_id, status, changed_at, notes)
		VALUES ($1, $2, $3, CURRENT_TIMESTAMP, $4)
	`
	_, err = tx.Exec(statusQuery, uuid.New(), orderID, status, notes)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// Delete deletes an order
func (r *OrderRepository) Delete(id uuid.UUID) error {
	query := `DELETE FROM orders WHERE id = $1`
	_, err := r.db.Exec(query, id)
	return err
}

// GetOrdersByStatus retrieves orders with a specific status
func (r *OrderRepository) GetOrdersByStatus(status models.OrderStatus) ([]*models.Order, error) {
	var orders []*models.Order
	query := `
		SELECT id, customer_id, items, status, pickup_address, delivery_address, total_amount, created_at, updated_at
		FROM orders 
		WHERE status = $1
		ORDER BY created_at ASC
	`
	rows, err := r.db.Query(query, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		order := &models.Order{}
		err := rows.Scan(
			&order.ID, &order.CustomerID, &order.Items, &order.Status, &order.PickupAddress, &order.DeliveryAddress, &order.TotalAmount, &order.CreatedAt, &order.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		orders = append(orders, order)
	}

	return orders, nil
}

// getStatusHistory retrieves the status history for an order
func (r *OrderRepository) getStatusHistory(orderID uuid.UUID) ([]models.StatusEvent, error) {
	var history []models.StatusEvent
	query := `
		SELECT id, order_id, status, changed_at, notes
		FROM order_status_history 
		WHERE order_id = $1
		ORDER BY changed_at ASC
	`
	rows, err := r.db.Query(query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		event := models.StatusEvent{}
		err := rows.Scan(&event.ID, &event.OrderID, &event.Status, &event.ChangedAt, &event.Notes)
		if err != nil {
			return nil, err
		}
		history = append(history, event)
	}

	return history, nil
}

// SearchOrders searches orders based on various criteria
func (r *OrderRepository) SearchOrders(customerID *uuid.UUID, status string, limit, offset int) ([]*models.Order, int, error) {
	var orders []*models.Order
	var args []interface{}
	var conditions []string
	argIndex := 1

	if customerID != nil {
		conditions = append(conditions, fmt.Sprintf("customer_id = $%d", argIndex))
		args = append(args, *customerID)
		argIndex++
	}

	if status != "" {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIndex))
		args = append(args, status)
		argIndex++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Get total count
	var total int
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM orders %s", whereClause)
	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Add limit and offset
	args = append(args, limit, offset)
	limitClause := fmt.Sprintf("LIMIT $%d OFFSET $%d", argIndex, argIndex+1)

	// Get orders
	query := fmt.Sprintf(`
		SELECT id, customer_id, items, status, pickup_address, delivery_address, total_amount, created_at, updated_at
		FROM orders 
		%s
		ORDER BY created_at DESC
		%s
	`, whereClause, limitClause)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	for rows.Next() {
		order := &models.Order{}
		err := rows.Scan(
			&order.ID, &order.CustomerID, &order.Items, &order.Status, &order.PickupAddress, &order.DeliveryAddress, &order.TotalAmount, &order.CreatedAt, &order.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		orders = append(orders, order)
	}

	return orders, total, nil
}
package tests

import (
	"sync"
	"testing"
	"time"

	"delivery-management-system/internal/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestConcurrentOrderProcessing(t *testing.T) {
	// Simulate concurrent order processing
	var orders []models.Order
	var mu sync.Mutex
	var wg sync.WaitGroup
	
	numOrders := 100
	numWorkers := 10
	
	// Create order processing function
	processOrder := func(orderID int) {
		defer wg.Done()
		
		order := models.Order{
			ID:         uuid.New(),
			Status:     models.StatusCreated,
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
		}
		
		// Simulate processing time
		time.Sleep(time.Millisecond * 10)
		
		// Update status
		order.Status = models.StatusDispatched
		order.UpdatedAt = time.Now()
		
		// Thread-safe append
		mu.Lock()
		orders = append(orders, order)
		mu.Unlock()
	}
	
	// Start workers
	orderChan := make(chan int, numOrders)
	
	// Start worker goroutines
	for i := 0; i < numWorkers; i++ {
		go func() {
			for orderID := range orderChan {
				processOrder(orderID)
			}
		}()
	}
	
	// Send orders to workers
	for i := 0; i < numOrders; i++ {
		wg.Add(1)
		orderChan <- i
	}
	
	close(orderChan)
	wg.Wait()
	
	// Verify all orders were processed
	assert.Equal(t, numOrders, len(orders))
	
	// Verify all orders have correct status
	for _, order := range orders {
		assert.Equal(t, models.StatusDispatched, order.Status)
		assert.True(t, order.UpdatedAt.After(order.CreatedAt))
	}
}

func TestOrderStatusTransitionConcurrency(t *testing.T) {
	// Test concurrent status transitions on the same order
	order := &models.Order{
		ID:        uuid.New(),
		Status:    models.StatusCreated,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	
	var mu sync.RWMutex
	var wg sync.WaitGroup
	
	numUpdates := 50
	
	// Function to update order status
	updateStatus := func(newStatus models.OrderStatus) {
		defer wg.Done()
		
		mu.Lock()
		defer mu.Unlock()
		
		// Check if transition is valid
		if order.Status.CanTransitionTo(newStatus) {
			order.Status = newStatus
			order.UpdatedAt = time.Now()
		}
	}
	
	// Start concurrent updates
	for i := 0; i < numUpdates; i++ {
		wg.Add(1)
		go updateStatus(models.StatusDispatched)
	}
	
	wg.Wait()
	
	// Verify final state
	assert.Equal(t, models.StatusDispatched, order.Status)
}

func TestChannelBasedOrderQueue(t *testing.T) {
	// Test order queue using channels
	orderQueue := make(chan models.Order, 100)
	processedOrders := make(chan models.Order, 100)
	
	var wg sync.WaitGroup
	
	// Worker function
	worker := func(id int) {
		defer wg.Done()
		for order := range orderQueue {
			// Simulate processing
			time.Sleep(time.Millisecond * 5)
			
			// Update status
			order.Status = order.Status.GetNextStatus()
			order.UpdatedAt = time.Now()
			
			// Send to processed channel
			processedOrders <- order
		}
	}
	
	// Start workers
	numWorkers := 5
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go worker(i)
	}
	
	// Send orders to queue
	numOrders := 20
	for i := 0; i < numOrders; i++ {
		order := models.Order{
			ID:        uuid.New(),
			Status:    models.StatusCreated,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		orderQueue <- order
	}
	
	close(orderQueue)
	wg.Wait()
	close(processedOrders)
	
	// Collect and verify processed orders
	var processed []models.Order
	for order := range processedOrders {
		processed = append(processed, order)
	}
	
	assert.Equal(t, numOrders, len(processed))
	
	// Verify all orders were processed
	for _, order := range processed {
		assert.Equal(t, models.StatusDispatched, order.Status)
	}
}

func TestRaceConditionPrevention(t *testing.T) {
	// Test that our synchronization prevents race conditions
	counter := 0
	var mu sync.Mutex
	var wg sync.WaitGroup
	
	numGoroutines := 100
	incrementsPerGoroutine := 100
	
	// Function that increments counter
	increment := func() {
		defer wg.Done()
		for i := 0; i < incrementsPerGoroutine; i++ {
			mu.Lock()
			counter++
			mu.Unlock()
		}
	}
	
	// Start goroutines
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go increment()
	}
	
	wg.Wait()
	
	// Verify final count
	expected := numGoroutines * incrementsPerGoroutine
	assert.Equal(t, expected, counter)
}
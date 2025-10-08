package tests

import (
	"testing"

	"delivery-management-system/internal/models"
	"github.com/stretchr/testify/assert"
)

func TestOrderStatusTransitions(t *testing.T) {
	// Test valid transitions
	assert.True(t, models.StatusCreated.CanTransitionTo(models.StatusDispatched))
	assert.True(t, models.StatusDispatched.CanTransitionTo(models.StatusInTransit))
	assert.True(t, models.StatusInTransit.CanTransitionTo(models.StatusDelivered))
	
	// Test cancellation from any status except delivered/cancelled
	assert.True(t, models.StatusCreated.CanTransitionTo(models.StatusCancelled))
	assert.True(t, models.StatusDispatched.CanTransitionTo(models.StatusCancelled))
	assert.True(t, models.StatusInTransit.CanTransitionTo(models.StatusCancelled))
	assert.False(t, models.StatusDelivered.CanTransitionTo(models.StatusCancelled))
	assert.False(t, models.StatusCancelled.CanTransitionTo(models.StatusCancelled))
	
	// Test invalid transitions
	assert.False(t, models.StatusCreated.CanTransitionTo(models.StatusInTransit))
	assert.False(t, models.StatusDispatched.CanTransitionTo(models.StatusDelivered))
	assert.False(t, models.StatusDelivered.CanTransitionTo(models.StatusDispatched))
	assert.False(t, models.StatusCancelled.CanTransitionTo(models.StatusDispatched))
}

func TestGetNextStatus(t *testing.T) {
	assert.Equal(t, models.StatusDispatched, models.StatusCreated.GetNextStatus())
	assert.Equal(t, models.StatusInTransit, models.StatusDispatched.GetNextStatus())
	assert.Equal(t, models.StatusDelivered, models.StatusInTransit.GetNextStatus())
	assert.Equal(t, models.StatusDelivered, models.StatusDelivered.GetNextStatus())
	assert.Equal(t, models.StatusCancelled, models.StatusCancelled.GetNextStatus())
}

func TestItemsJSONSerialization(t *testing.T) {
	items := models.Items{
		{
			Name:        "Test Item 1",
			Description: "Description 1",
			Quantity:    2,
			Price:       10.50,
		},
		{
			Name:        "Test Item 2",
			Description: "Description 2",
			Quantity:    1,
			Price:       25.00,
		},
	}
	
	// Test Value() method for database storage
	value, err := items.Value()
	assert.NoError(t, err)
	assert.NotNil(t, value)
	
	// Test Scan() method for database retrieval
	var scannedItems models.Items
	err = scannedItems.Scan(value)
	assert.NoError(t, err)
	assert.Equal(t, len(items), len(scannedItems))
	assert.Equal(t, items[0].Name, scannedItems[0].Name)
	assert.Equal(t, items[1].Price, scannedItems[1].Price)
}
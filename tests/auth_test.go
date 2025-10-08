package tests

import (
	"testing"
	"time"

	"delivery-management-system/internal/auth"
	"github.com/stretchr/testify/assert"
)

func TestHashPassword(t *testing.T) {
	password := "testpassword123"
	
	hash, err := auth.HashPassword(password)
	assert.NoError(t, err)
	assert.NotEmpty(t, hash)
	assert.NotEqual(t, password, hash)
}

func TestCheckPassword(t *testing.T) {
	password := "testpassword123"
	wrongPassword := "wrongpassword"
	
	hash, err := auth.HashPassword(password)
	assert.NoError(t, err)
	
	// Test correct password
	assert.True(t, auth.CheckPassword(password, hash))
	
	// Test wrong password
	assert.False(t, auth.CheckPassword(wrongPassword, hash))
}

func TestJWTManager(t *testing.T) {
	secretKey := "test-secret-key"
	jwtManager := auth.NewJWTManager(secretKey, time.Hour)
	
	userID := "test-user-id"
	username := "testuser"
	role := "customer"
	
	// Test token generation
	token, err := jwtManager.GenerateToken(userID, username, role)
	assert.NoError(t, err)
	assert.NotEmpty(t, token)
	
	// Test token validation
	claims, err := jwtManager.ValidateToken(token)
	assert.NoError(t, err)
	assert.Equal(t, userID, claims.UserID)
	assert.Equal(t, username, claims.Username)
	assert.Equal(t, role, claims.Role)
	
	// Test invalid token
	_, err = jwtManager.ValidateToken("invalid-token")
	assert.Error(t, err)
}
package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"delivery-management-system/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// MockService interfaces for testing
type MockAuthService struct {
	users       map[string]*models.User
	loginError  error
	registerError error
}

func NewMockAuthService() *MockAuthService {
	return &MockAuthService{
		users: make(map[string]*models.User),
	}
}

func (m *MockAuthService) Register(req models.RegisterRequest) (*models.AuthResponse, error) {
	if m.registerError != nil {
		return nil, m.registerError
	}
	
	user := &models.User{
		Username: req.Username,
		Email:    req.Email,
		Role:     req.Role,
	}
	
	m.users[req.Username] = user
	
	return &models.AuthResponse{
		Token: "mock-token",
		User:  *user,
	}, nil
}

func (m *MockAuthService) Login(req models.LoginRequest) (*models.AuthResponse, error) {
	if m.loginError != nil {
		return nil, m.loginError
	}
	
	user, exists := m.users[req.Username]
	if !exists {
		return nil, assert.AnError
	}
	
	return &models.AuthResponse{
		Token: "mock-token",
		User:  *user,
	}, nil
}

func TestRegisterEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)
	
	// Create test cases
	tests := []struct {
		name           string
		requestBody    models.RegisterRequest
		expectedStatus int
	}{
		{
			name: "Valid registration",
			requestBody: models.RegisterRequest{
				Username: "testuser",
				Email:    "test@example.com",
				Password: "password123",
				Role:     "customer",
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name: "Invalid email",
			requestBody: models.RegisterRequest{
				Username: "testuser",
				Email:    "invalid-email",
				Password: "password123",
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "Short password",
			requestBody: models.RegisterRequest{
				Username: "testuser",
				Email:    "test@example.com",
				Password: "123",
			},
			expectedStatus: http.StatusBadRequest,
		},
	}
	
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// Setup
			router := gin.New()
			mockAuthService := NewMockAuthService()
			
			// Register endpoint
			router.POST("/register", func(c *gin.Context) {
				var req models.RegisterRequest
				if err := c.ShouldBindJSON(&req); err != nil {
					c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
					return
				}
				
				response, err := mockAuthService.Register(req)
				if err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": "Registration failed"})
					return
				}
				
				c.JSON(http.StatusCreated, response)
			})
			
			// Create request
			requestBody, _ := json.Marshal(test.requestBody)
			req, _ := http.NewRequest("POST", "/register", bytes.NewBuffer(requestBody))
			req.Header.Set("Content-Type", "application/json")
			
			// Execute request
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			
			// Assert
			assert.Equal(t, test.expectedStatus, w.Code)
		})
	}
}

func TestLoginEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)
	
	// Setup
	router := gin.New()
	mockAuthService := NewMockAuthService()
	
	// Add a user for testing
	mockAuthService.users["testuser"] = &models.User{
		Username: "testuser",
		Email:    "test@example.com",
		Role:     "customer",
	}
	
	// Register endpoint
	router.POST("/login", func(c *gin.Context) {
		var req models.LoginRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		
		response, err := mockAuthService.Login(req)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
			return
		}
		
		c.JSON(http.StatusOK, response)
	})
	
	tests := []struct {
		name           string
		requestBody    models.LoginRequest
		expectedStatus int
	}{
		{
			name: "Valid login",
			requestBody: models.LoginRequest{
				Username: "testuser",
				Password: "password123",
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "Invalid username",
			requestBody: models.LoginRequest{
				Username: "nonexistent",
				Password: "password123",
			},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name: "Missing password",
			requestBody: models.LoginRequest{
				Username: "testuser",
			},
			expectedStatus: http.StatusBadRequest,
		},
	}
	
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// Create request
			requestBody, _ := json.Marshal(test.requestBody)
			req, _ := http.NewRequest("POST", "/login", bytes.NewBuffer(requestBody))
			req.Header.Set("Content-Type", "application/json")
			
			// Execute request
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			
			// Assert
			assert.Equal(t, test.expectedStatus, w.Code)
		})
	}
}
# API Testing Examples

This file contains example API requests for testing the Delivery Management System.

## Authentication

### Register Customer
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "john_doe",
    "email": "john@example.com", 
    "password": "password123",
    "role": "customer"
  }'
```

### Register Admin
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin_user",
    "email": "admin@company.com",
    "password": "admin123",
    "role": "admin"
  }'
```

### Login
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "john_doe",
    "password": "password123"
  }'
```

### Get Profile
```bash
curl -X GET http://localhost:8080/api/v1/auth/profile \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

## Orders

### Create Order
```bash
curl -X POST http://localhost:8080/api/v1/orders \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN_HERE" \
  -d '{
    "items": [
      {
        "name": "Laptop Computer",
        "description": "High-performance gaming laptop",
        "quantity": 1,
        "price": 1299.99
      },
      {
        "name": "Wireless Mouse",
        "description": "Ergonomic wireless mouse",
        "quantity": 1,
        "price": 49.99
      }
    ],
    "pickup_address": "123 Tech Store Ave, Tech City, TC 12345",
    "delivery_address": "456 Customer St, Customer City, CC 67890",
    "total_amount": 1349.98
  }'
```

### Get My Orders
```bash
curl -X GET "http://localhost:8080/api/v1/orders/my?page=1&limit=10" \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

### Get Specific Order
```bash
curl -X GET http://localhost:8080/api/v1/orders/ORDER_ID_HERE \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

### Track Order
```bash
curl -X GET http://localhost:8080/api/v1/orders/ORDER_ID_HERE/track \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

### Update Order Status (Admin Only)
```bash
curl -X PUT http://localhost:8080/api/v1/orders/ORDER_ID_HERE/status \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer ADMIN_TOKEN_HERE" \
  -d '{
    "status": "dispatched",
    "notes": "Order has been picked up and is being prepared for dispatch"
  }'
```

### Cancel Order
```bash
curl -X POST http://localhost:8080/api/v1/orders/ORDER_ID_HERE/cancel \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

## Admin Operations

### Get All Orders
```bash
curl -X GET "http://localhost:8080/api/v1/admin/orders?page=1&limit=20&status=created" \
  -H "Authorization: Bearer ADMIN_TOKEN_HERE"
```

## Health Check

### System Health
```bash
curl -X GET http://localhost:8080/health
```

## Sample Test Workflow

Here's a complete workflow to test the system:

1. **Start the system**:
   ```bash
   docker-compose up -d
   ```

2. **Check health**:
   ```bash
   curl http://localhost:8080/health
   ```

3. **Register a customer**:
   ```bash
   curl -X POST http://localhost:8080/api/v1/auth/register \
     -H "Content-Type: application/json" \
     -d '{"username":"testcustomer","email":"test@example.com","password":"password123","role":"customer"}'
   ```

4. **Login and save token**:
   ```bash
   TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
     -H "Content-Type: application/json" \
     -d '{"username":"testcustomer","password":"password123"}' | jq -r '.token')
   ```

5. **Create an order**:
   ```bash
   ORDER_RESPONSE=$(curl -s -X POST http://localhost:8080/api/v1/orders \
     -H "Content-Type: application/json" \
     -H "Authorization: Bearer $TOKEN" \
     -d '{
       "items": [{"name":"Test Item","description":"Test","quantity":1,"price":10.00}],
       "pickup_address":"123 Test St",
       "delivery_address":"456 Test Ave",
       "total_amount":10.00
     }')
   ```

6. **Extract order ID**:
   ```bash
   ORDER_ID=$(echo $ORDER_RESPONSE | jq -r '.id')
   ```

7. **Track the order**:
   ```bash
   curl -X GET http://localhost:8080/api/v1/orders/$ORDER_ID/track \
     -H "Authorization: Bearer $TOKEN"
   ```

8. **Check order progression** (wait and check again to see automatic status updates):
   ```bash
   # Wait 3 minutes and check again
   sleep 180
   curl -X GET http://localhost:8080/api/v1/orders/$ORDER_ID/track \
     -H "Authorization: Bearer $TOKEN"
   ```

## PowerShell Examples (for Windows)

### Register and Login (PowerShell)
```powershell
# Register
$registerBody = @{
    username = "testuser"
    email = "test@example.com"
    password = "password123"
    role = "customer"
} | ConvertTo-Json

$registerResponse = Invoke-RestMethod -Uri "http://localhost:8080/api/v1/auth/register" -Method Post -Body $registerBody -ContentType "application/json"

# Login
$loginBody = @{
    username = "testuser"
    password = "password123"
} | ConvertTo-Json

$loginResponse = Invoke-RestMethod -Uri "http://localhost:8080/api/v1/auth/login" -Method Post -Body $loginBody -ContentType "application/json"
$token = $loginResponse.token

# Create Order
$orderBody = @{
    items = @(
        @{
            name = "Test Product"
            description = "A test product"
            quantity = 1
            price = 25.99
        }
    )
    pickup_address = "123 Pickup St"
    delivery_address = "456 Delivery Ave"
    total_amount = 25.99
} | ConvertTo-Json -Depth 3

$headers = @{
    "Authorization" = "Bearer $token"
    "Content-Type" = "application/json"
}

$orderResponse = Invoke-RestMethod -Uri "http://localhost:8080/api/v1/orders" -Method Post -Body $orderBody -Headers $headers
```

## Response Examples

### Successful Registration Response
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": "123e4567-e89b-12d3-a456-426614174000",
    "username": "john_doe",
    "email": "john@example.com",
    "role": "customer",
    "created_at": "2023-10-08T10:30:00Z",
    "updated_at": "2023-10-08T10:30:00Z"
  }
}
```

### Order Creation Response
```json
{
  "id": "987fcdeb-51a2-4321-9876-543210987654",
  "customer_id": "123e4567-e89b-12d3-a456-426614174000",
  "items": [
    {
      "name": "Laptop Computer",
      "description": "High-performance gaming laptop",
      "quantity": 1,
      "price": 1299.99
    }
  ],
  "status": "created",
  "pickup_address": "123 Tech Store Ave",
  "delivery_address": "456 Customer St",
  "total_amount": 1299.99,
  "created_at": "2023-10-08T10:35:00Z",
  "updated_at": "2023-10-08T10:35:00Z"
}
```

### Order Tracking Response
```json
{
  "id": "987fcdeb-51a2-4321-9876-543210987654",
  "customer_id": "123e4567-e89b-12d3-a456-426614174000",
  "status": "in_transit",
  "pickup_address": "123 Tech Store Ave",
  "delivery_address": "456 Customer St",
  "total_amount": 1299.99,
  "status_history": [
    {
      "id": "abc123",
      "order_id": "987fcdeb-51a2-4321-9876-543210987654",
      "status": "created",
      "changed_at": "2023-10-08T10:35:00Z",
      "notes": "Order created"
    },
    {
      "id": "def456",
      "order_id": "987fcdeb-51a2-4321-9876-543210987654",
      "status": "dispatched",
      "changed_at": "2023-10-08T10:37:00Z",
      "notes": "Automatically dispatched"
    },
    {
      "id": "ghi789",
      "order_id": "987fcdeb-51a2-4321-9876-543210987654",
      "status": "in_transit",
      "changed_at": "2023-10-08T10:40:00Z",
      "notes": "Order is now in transit"
    }
  ],
  "created_at": "2023-10-08T10:35:00Z",
  "updated_at": "2023-10-08T10:40:00Z"
}
```
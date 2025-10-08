# 🚀 Quick Start Guide - Delivery Management System

## ⚡ 5-Minute Setup

### Step 1: Start the System
```bash
docker-compose up -d
```

### Step 2: Verify It's Running
```bash
curl http://localhost:8080/health
```

### Step 3: Register a User
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "password123"
  }'
```

Save the `token` from the response!

### Step 4: Create an Order
```bash
curl -X POST http://localhost:8080/api/v1/orders \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN_HERE" \
  -d '{
    "items": [
      {
        "name": "Test Product",
        "description": "Sample item",
        "quantity": 1,
        "price": 99.99
      }
    ],
    "pickup_address": "123 Store St",
    "delivery_address": "456 Home Ave",
    "total_amount": 99.99
  }'
```

Save the `id` from the response!

### Step 5: Track Your Order
```bash
curl http://localhost:8080/api/v1/orders/YOUR_ORDER_ID/track \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

Watch as your order automatically progresses:
- Created → Dispatched (after ~5 min) → In Transit (after ~5 min) → Delivered (after ~5 min)

---

## 🧪 Run Tests
```bash
docker run --rm -v "${PWD}:/app" -w /app golang:1.21-alpine go test ./tests/... -v
```

---

## 🎯 All Available Endpoints

### Authentication
- `POST /api/v1/auth/register` - Create account
- `POST /api/v1/auth/login` - Login
- `GET /api/v1/auth/profile` - Get profile (requires token)

### Orders
- `POST /api/v1/orders` - Create order (requires token)
- `GET /api/v1/orders/my` - Get my orders (requires token)
- `GET /api/v1/orders/:id` - Get specific order (requires token)
- `PUT /api/v1/orders/:id/status` - Update status (requires token)
- `POST /api/v1/orders/:id/cancel` - Cancel order (requires token)
- `GET /api/v1/orders/:id/track` - Track order (requires token)

### Admin
- `GET /api/v1/admin/orders` - Get all orders (requires admin token)

---

## 🛑 Stop the System
```bash
docker-compose down
```

---

## 📊 View Logs
```bash
docker-compose logs -f app
```

---

## 🔧 Troubleshooting

**Port already in use?**
```bash
docker-compose down
# Find and kill process on port 8080
netstat -ano | findstr :8080
```

**Database connection error?**
```bash
docker-compose down -v
docker-compose up -d
```

**Need to reset everything?**
```bash
docker-compose down -v
docker-compose up -d
```

---

## 📝 Pre-configured Users

| Username | Password | Role |
|----------|----------|------|
| admin | admin123 | admin |
| customer | customer123 | customer |

---

## 🎓 What to Explore

1. **Automatic Order Progression**: Create an order and watch it automatically move through states
2. **Concurrency**: Create multiple orders simultaneously and see them all process correctly
3. **Real-time Tracking**: Track orders to see complete status history
4. **Role-based Access**: Try accessing admin endpoints with customer tokens
5. **Caching**: Notice fast response times due to Redis caching

---

## 📚 More Information

- Full documentation: `README.md`
- Assignment completion: `ASSIGNMENT_COMPLETION.md`
- Code structure: See `internal/` directory

---

**System is ready! Start testing at http://localhost:8080** 🚀

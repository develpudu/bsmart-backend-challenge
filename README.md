# BSmart Backend Challenge

A comprehensive RESTful API with real-time WebSocket communication for product and category management, built with Go, PostgreSQL, and following Clean Architecture principles.

## 🌐 Live Demo

**API Base URL**: https://bsmart-backend-challenge-production.up.railway.app

**Documentation**: https://bsmart-backend-challenge-production.up.railway.app/swagger/index.html

**WebSocket Endpoint**: wss://bsmart-backend-challenge-production.up.railway.app/ws

## 🚀 Features

- **Complete CRUD Operations** for products and categories
- **Real-time WebSocket Notifications** for all data changes
- **JWT Authentication** with role-based access control (Admin/Client)
- **Advanced Search & Filtering** with pagination and sorting
- **Product History Tracking** with automatic price/stock change logging
- **Comprehensive API Documentation** with Swagger/OpenAPI
- **Production-ready** with Docker containerization
- **Extensive Testing** with unit, integration, and end-to-end tests

## 🏗️ Architecture

The project follows **Clean Architecture** principles with clear separation of concerns:

```
├── cmd/                    # Application entry points
│   ├── server/            # Main server application
│   └── seeder/            # Database seeder utility
├── internal/              # Private application code
│   ├── config/           # Configuration management
│   ├── database/         # Database connection and migrations
│   ├── domain/           # Business entities and DTOs
│   ├── handler/          # HTTP handlers (controllers)
│   ├── middleware/       # HTTP middleware
│   ├── repository/       # Data access layer
│   ├── service/          # Business logic layer
│   ├── server/           # Server setup and routing
│   └── websocket/        # WebSocket hub and client management
├── pkg/                  # Public/shared utilities
├── docs/                 # API documentation (Swagger/OpenAPI)
└── documentation/        # Project documentation
```

## 🛠️ Technology Stack

- **Language**: Go 1.25.1
- **Web Framework**: Gin (HTTP router and middleware)
- **Database**: PostgreSQL with GORM ORM
- **Authentication**: JWT tokens with golang-jwt/jwt/v5
- **WebSockets**: Gorilla WebSocket for real-time communication
- **Configuration**: Viper for environment management
- **Logging**: Logrus with structured JSON logging
- **Documentation**: Swagger/OpenAPI
- **Containerization**: Docker & Docker Compose
- **Testing**: Testify with comprehensive mocking

## 🚀 Quick Start

### Prerequisites

- Go 1.25.1 or later
- PostgreSQL 12+ (or use Docker)
- Git

### Option 1: Docker (Recommended)

1. **Clone the repository**
   ```bash
   git clone https://github.com/develpudu/bsmart-backend-challenge.git
   cd bsmart-backend-challenge
   ```

2. **Start with Docker Compose**
   ```bash
   # Production (uses published Docker image)
   docker-compose up -d
   
   # Development (builds from source)
   docker-compose -f docker-compose.dev.yml up -d
   
   # Production with specific version
   APP_VERSION=v0.3.0 docker-compose -f docker-compose.prod.yml up -d
   ```

3. **Seed the database**
   ```bash
   docker-compose exec app ./seeder -all
   ```

4. **Access the API**
   - API: http://localhost:8080
   - Health Check: http://localhost:8080/health
   - WebSocket: ws://localhost:8080/ws

### Option 2: Local Development

1. **Clone and setup**
   ```bash
   git clone https://github.com/develpudu/bsmart-backend-challenge.git
   cd bsmart-backend-challenge
   cp .env.example .env
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Setup PostgreSQL**
   ```bash
   # Install PostgreSQL (macOS with Homebrew)
   brew install postgresql
   brew services start postgresql
   createdb bsmart_challenge
   ```

4. **Configure environment**
   Edit `.env` with your database credentials:
   ```env
   DATABASE_HOST=localhost
   DATABASE_PORT=5432
   DATABASE_USER=postgres
   DATABASE_PASSWORD=your_password
   DATABASE_DBNAME=bsmart_challenge
   ```

5. **Run the application**
   ```bash
   # Using Makefile (recommended)
   make run
   
   # Or directly with Go
   go run cmd/server/main.go
   ```

6. **Seed the database**
   ```bash
   # Using Makefile (recommended)
   make seed-all
   
   # Or directly with Go
   go run cmd/seeder/main.go -all
   ```

## 🛠️ Development Commands (Makefile)

The project includes a comprehensive Makefile for easy development:

```bash
# View all available commands
make help

# Development
make run              # Run the development server
make build            # Build the application binary
make test             # Run all tests
make test-cover       # Run tests with coverage
make test-api         # Run comprehensive API tests

# Database
make seed-all         # Seed all test data
make seed-users       # Seed test users only
make seed-categories  # Seed categories only
make seed-products    # Seed products only
make clear-db         # Clear all data from database

# Documentation
make swagger          # Generate Swagger documentation
make docs             # Open API documentation in browser

# Utilities
make clean            # Clean build artifacts
make fmt              # Format Go code
make lint             # Run linter (requires golangci-lint)
make tidy             # Tidy Go modules
```

## 📖 Interactive API Documentation

The project includes comprehensive **Swagger/OpenAPI documentation** with interactive testing capabilities:

### Access Swagger UI
- **URL:** http://localhost:8080/swagger/index.html
- **Features:** Interactive API testing, request/response examples, authentication
- **Endpoints:** 18 fully documented API endpoints

### Generate Documentation
```bash
# Generate/update Swagger docs
make swagger

# Open documentation in browser
make docs
```

### API Testing Script
```bash
# Run comprehensive API tests
make test-api

# Test specific endpoints
./scripts/test-api.sh health      # Health check only
./scripts/test-api.sh auth        # Authentication only
./scripts/test-api.sh products    # Products API only
./scripts/test-api.sh categories  # Categories API only
```

## 📚 API Documentation

### Authentication

All write operations require authentication. Get a JWT token by logging in:

```bash
# Register a new user
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "password123",
    "role": "client"
  }'

# Login
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "password": "admin123"
  }'
```

Use the returned token in the Authorization header:
```bash
Authorization: Bearer <your-jwt-token>
```

### Products API

#### Get All Products
```bash
GET /api/v1/products?page=1&page_size=20
```

#### Get Product by ID
```bash
GET /api/v1/products/{id}
```

#### Create Product (Admin only)
```bash
POST /api/v1/products
Content-Type: application/json
Authorization: Bearer <token>

{
  "name": "iPhone 15 Pro",
  "description": "Latest Apple smartphone",
  "price": 999.99,
  "stock": 50,
  "category_ids": [1, 2]
}
```

#### Update Product (Admin only)
```bash
PUT /api/v1/products/{id}
Content-Type: application/json
Authorization: Bearer <token>

{
  "name": "iPhone 15 Pro Max",
  "price": 1099.99
}
```

#### Delete Product (Admin only)
```bash
DELETE /api/v1/products/{id}
Authorization: Bearer <token>
```

#### Get Product History
```bash
GET /api/v1/products/{id}/history?start=2025-01-01T00:00:00Z&end=2025-12-31T23:59:59Z
```

#### Search Products
```bash
GET /api/v1/products/search?q=iphone&min_price=500&max_price=1500&category_id=1&sort_by=price&sort_order=desc
```

### Categories API

#### Get All Categories
```bash
GET /api/v1/categories
```

#### Create Category (Admin only)
```bash
POST /api/v1/categories
Content-Type: application/json
Authorization: Bearer <token>

{
  "name": "Electronics",
  "description": "Electronic devices and gadgets"
}
```

### Search API

#### Unified Search
```bash
GET /api/v1/search?type=product&q=smartphone&page=1&page_size=10
GET /api/v1/search?type=category&q=electronics
```

### Admin Endpoints

**⚠️ Security Notice**: These endpoints require the `X-Admin-Secret` header and should only be used for initial deployment setup. Remove or secure these endpoints in production.

#### Database Status
Check the current status of database tables:
```bash
GET /api/v1/admin/status
X-Admin-Secret: your-admin-secret
```

#### Run Database Migrations
Safely run database migrations (handles existing tables):
```bash
POST /api/v1/admin/migrate
X-Admin-Secret: your-admin-secret
```

#### Seed Database
Populate database with test data:
```bash
# Seed with existing data preserved
POST /api/v1/admin/seed
X-Admin-Secret: your-admin-secret

# Clear existing data and seed fresh
POST /api/v1/admin/seed?clear=true
X-Admin-Secret: your-admin-secret
```

**Live Deployment Examples:**
```bash
# Check database status
curl -H "X-Admin-Secret: your-secret" \
  https://bsmart-backend-challenge-production.up.railway.app/api/v1/admin/status

# Run migrations
curl -X POST -H "X-Admin-Secret: your-secret" \
  https://bsmart-backend-challenge-production.up.railway.app/api/v1/admin/migrate

# Seed database
curl -X POST -H "X-Admin-Secret: your-secret" \
  https://bsmart-backend-challenge-production.up.railway.app/api/v1/admin/seed
```

### WebSocket API

Connect to `ws://localhost:8080/ws` to receive real-time events:

```javascript
const ws = new WebSocket('ws://localhost:8080/ws');

ws.onmessage = function(event) {
    const message = JSON.parse(event.data);
    console.log('Received:', message);
    
    switch(message.type) {
        case 'product_created':
            console.log('New product:', message.data);
            break;
        case 'product_updated':
            console.log('Product updated:', message.data);
            break;
        // Handle other events...
    }
};
```

## 🧪 Testing

### Comprehensive API Testing
```bash
# Run complete API test suite
make test-api

# Test specific endpoints
./scripts/test-api.sh health      # Health check
./scripts/test-api.sh auth        # Authentication
./scripts/test-api.sh products    # Products CRUD
./scripts/test-api.sh categories  # Categories CRUD
./scripts/test-api.sh search      # Search functionality
./scripts/test-api.sh history     # Product history
./scripts/test-api.sh admin       # Admin endpoints
./scripts/test-api.sh websocket   # WebSocket connection
```

### Unit and Integration Tests
```bash
# Run all Go tests
make test

# Run tests with coverage
make test-cover

# Run specific test suites
go test ./internal/repository/... -v
go test ./internal/service/... -v
go test ./internal/handler/... -v

# Integration tests
go test ./internal/repository/... -tags=integration
```



### Project Structure Details

- **`cmd/`**: Application entry points
- **`internal/config/`**: Configuration management with Viper
- **`internal/database/`**: Database connection, migrations, and seeders
- **`internal/domain/`**: Business entities, DTOs, and mappers
- **`internal/handler/`**: HTTP handlers with comprehensive validation
- **`internal/middleware/`**: Authentication, CORS, logging, and error handling
- **`internal/repository/`**: Data access layer with GORM
- **`internal/service/`**: Business logic with WebSocket event emission
- **`internal/websocket/`**: Real-time communication hub
- **`pkg/`**: Shared utilities and helpers

## 🐳 Docker Deployment

### Docker Compose Files

The project includes multiple Docker Compose configurations:

- **`docker-compose.yml`**: Production setup using published Docker images
- **`docker-compose.dev.yml`**: Development setup that builds from source
- **`docker-compose.prod.yml`**: Production with environment variables and resource limits

### Build and Run
```bash
# Pull and run published image (recommended)
docker pull ghcr.io/develpudu/bsmart-backend-challenge:latest
docker-compose up -d

# Development (builds from source)
docker-compose -f docker-compose.dev.yml up -d

# Production with specific version
APP_VERSION=v0.3.0 docker-compose -f docker-compose.prod.yml up -d

# View logs
docker-compose logs -f app

# Stop services
docker-compose down
```

### Production Deployment
```bash
# Use production docker-compose
docker-compose -f docker-compose.prod.yml up -d

# Scale the application (production)
docker-compose -f docker-compose.prod.yml up -d --scale app=3
```

## 🔒 Security Features

- **JWT Authentication** with configurable expiration
- **Role-based Authorization** (Admin/Client)
- **Rate Limiting** on API endpoints
- **CORS Configuration** with origin validation
- **Input Validation** with comprehensive error handling
- **SQL Injection Prevention** with GORM prepared statements
- **Password Hashing** with bcrypt
- **Security Headers** via Nginx reverse proxy

## 📊 Monitoring & Observability

### Health Checks
- **Application Health**: `GET /health`
- **Database Health**: Included in health endpoint
- **WebSocket Stats**: `GET /api/v1/ws/stats`

### Logging
- **Structured JSON Logging** with Logrus
- **Request/Response Logging** with correlation IDs
- **Error Tracking** with stack traces
- **Performance Metrics** with request duration

### Metrics
```bash
# Get WebSocket statistics
curl http://localhost:8080/api/v1/ws/stats

# Health check with database status
curl http://localhost:8080/health
```

## 🚀 Production Considerations

### Environment Variables
```env
# Server
SERVER_HOST=0.0.0.0
SERVER_PORT=8080

# Database
DATABASE_HOST=your-db-host
DATABASE_PORT=5432
DATABASE_USER=your-db-user
DATABASE_PASSWORD=your-secure-password
DATABASE_DBNAME=bsmart_challenge
DATABASE_SSLMODE=require

# JWT
JWT_SECRET=your-super-secure-jwt-secret-key
JWT_EXPIRATION=24h

# Logging
LOGGER_LEVEL=info
LOGGER_FORMAT=json
```

### Performance Optimization
- **Connection Pooling**: Configured for optimal database performance
- **Indexes**: Automatic creation of performance indexes
- **Caching**: Redis integration ready for future caching needs
- **Rate Limiting**: Configurable rate limits per endpoint

### Scaling
- **Horizontal Scaling**: Stateless design allows multiple instances
- **Load Balancing**: Nginx configuration included
- **Database Scaling**: Read replicas support ready
- **WebSocket Scaling**: Hub design supports clustering

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

### Development Guidelines
- Follow Go best practices and conventions
- Write comprehensive tests for new features
- Update documentation for API changes
- Use conventional commit messages
- Ensure all tests pass before submitting

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🆘 Troubleshooting

### Common Issues

**Database Connection Failed**
```bash
# Check PostgreSQL is running
brew services list | grep postgresql

# Check connection
psql -h localhost -U postgres -d bsmart_challenge
```

**Port Already in Use**
```bash
# Find process using port 8080
lsof -i :8080

# Kill the process
kill -9 <PID>
```

**WebSocket Connection Issues**
- Ensure no firewall blocking WebSocket connections
- Check browser console for connection errors
- Verify WebSocket URL format

**Docker Issues**
```bash
# Clean up Docker resources
docker-compose down -v
docker system prune -f

# Rebuild containers
docker-compose build --no-cache
```

### Getting Help

- Check the [API Documentation](docs/) for Swagger/OpenAPI specs
- Review [WebSocket Documentation](documentation/WEBSOCKET.md)
- Check [Database Documentation](documentation/DATABASE.md)
- See [Seeder Documentation](documentation/SEEDERS.md)
- Review [Challenge Requirements](documentation/CHALLENGE-BACKEND.md)
- Open an issue for bugs or feature requests

## 📈 Roadmap

- [ ] GraphQL API support
- [ ] Redis caching layer
- [ ] Elasticsearch integration for advanced search
- [ ] Prometheus metrics
- [ ] Kubernetes deployment manifests
- [ ] API versioning
- [ ] File upload support for product images
- [ ] Email notifications
- [ ] Audit logging
- [ ] Multi-tenant support

---

**Built with ❤️ using Go and Clean Architecture principles**
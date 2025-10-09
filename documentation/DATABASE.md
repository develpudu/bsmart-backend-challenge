# Database Configuration

## Overview

The application uses PostgreSQL as the primary database with GORM as the ORM. The database layer includes connection pooling, health checks, automatic migrations, and custom indexing for optimal performance.

## Database Schema

The database follows a normalized design with proper relationships and constraints:

```mermaid
erDiagram
    USERS {
        uint id PK
        string username UK
        string email UK
        string password_hash
        string role
        timestamp created_at
        timestamp updated_at
    }
    
    CATEGORIES {
        uint id PK
        string name UK
        string description
        timestamp created_at
        timestamp updated_at
    }
    
    PRODUCTS {
        uint id PK
        string name
        string description
        decimal price
        int stock
        timestamp created_at
        timestamp updated_at
    }
    
    PRODUCT_CATEGORIES {
        uint product_id FK
        uint category_id FK
    }
    
    PRODUCT_HISTORIES {
        uint id PK
        uint product_id FK
        decimal price
        int stock
        timestamp changed_at
    }

    USERS ||--o{ PRODUCTS : "creates/updates"
    USERS ||--o{ CATEGORIES : "creates/updates"
    PRODUCTS ||--o{ PRODUCT_HISTORIES : "has history"
    PRODUCTS }o--o{ CATEGORIES : "belongs to"
    PRODUCT_CATEGORIES }o--|| PRODUCTS : "product_id"
    PRODUCT_CATEGORIES }o--|| CATEGORIES : "category_id"
```

### Key Relationships
- **Users**: Manage products and categories (tracked via audit fields)
- **Products ↔ Categories**: Many-to-many relationship via junction table
- **Products → Product History**: One-to-many for price/stock tracking
- **Unique Constraints**: Username, email, category names
- **Indexes**: Optimized for search, filtering, and joins

## Configuration

Database configuration is managed through environment variables:

```env
DATABASE_HOST=localhost
DATABASE_PORT=5432
DATABASE_USER=postgres
DATABASE_PASSWORD=password
DATABASE_DBNAME=bsmart_challenge
DATABASE_SSLMODE=disable
```

## Features

### Connection Management
- **Connection Pooling**: Configured with optimal settings for production use
- **Health Checks**: Comprehensive health monitoring with latency tracking
- **Graceful Shutdown**: Proper connection cleanup on application termination

### Migration System
- **Auto Migration**: Automatic schema migration on startup
- **Custom Indexes**: Performance-optimized indexes for search and filtering
- **Safe Operations**: Concurrent index creation to avoid blocking

### Performance Optimizations
- **Connection Pool Settings**:
  - Max Idle Connections: 10
  - Max Open Connections: 100
  - Connection Max Lifetime: 1 hour
- **Custom Indexes**:
  - Full-text search indexes for product and category names
  - Performance indexes for price, stock, and date fields
  - Foreign key indexes for optimal join performance

## Health Monitoring

The database health check endpoint provides:
- Connection status and latency
- Connection pool statistics
- Query execution testing
- Detailed error reporting

Access health information at:
- `GET /health` - Overall application health including database
- Database-specific metrics included in response

## Usage

### Initialization
```go
// Initialize database with configuration
db, err := database.Initialize(&cfg.Database)
if err != nil {
    log.Fatal("Database initialization failed:", err)
}

// Initialize with automatic migrations
db, err := database.InitializeWithMigrations(&cfg.Database, models...)
if err != nil {
    log.Fatal("Database initialization with migrations failed:", err)
}
```

### Health Checks
```go
// Check database health
status := db.CheckHealth()
if status.Status != "healthy" {
    log.Warn("Database health check failed:", status.Message)
}

// Get connection statistics
stats := db.GetConnectionStats()
log.Info("Connection pool stats:", stats)
```

## Development Setup

1. **Install PostgreSQL**:
   ```bash
   # macOS with Homebrew
   brew install postgresql
   brew services start postgresql
   
   # Create database
   createdb bsmart_challenge
   ```

2. **Configure Environment**:
   ```bash
   cp .env.example .env
   # Edit .env with your database credentials
   ```

3. **Run Application**:
   ```bash
   go run cmd/server/main.go
   ```

The application will automatically:
- Connect to the database
- Run migrations
- Create performance indexes
- Start the server with health checks enabled

## Production Considerations

- Use connection pooling settings appropriate for your load
- Monitor connection pool metrics regularly
- Set up database monitoring and alerting
- Use SSL connections in production (`DATABASE_SSLMODE=require`)
- Implement proper backup and recovery procedures
- Consider read replicas for high-read workloads
# Database Seeders

## Overview

The seeder system provides a convenient way to populate the database with test data for development and testing purposes. It includes seeders for users, categories, and products with realistic sample data.

## Available Seeders

### UserSeeder
Creates test users with different roles:
- **admin** (admin@bsmart.com) - Administrator with full access
- **client1** (client1@example.com) - Regular client user
- **client2** (client2@example.com) - Regular client user  
- **testuser** (test@example.com) - Additional test user

All users have secure bcrypt-hashed passwords that are automatically generated.

### CategorySeeder
Creates 10 product categories:
- Electronics
- Clothing
- Books
- Home & Garden
- Sports & Outdoors
- Health & Beauty
- Toys & Games
- Automotive
- Food & Beverages
- Office Supplies

### ProductSeeder
Creates 20 sample products with:
- Realistic names and descriptions
- Varied pricing ($12.99 - $1199.99)
- Different stock levels (15 - 500 units)
- Category associations (many-to-many relationships)
- Sample product history entries

## Usage

### Command Line Interface

The seeder system includes a dedicated CLI tool:

```bash
# Seed all data (recommended for initial setup)
go run cmd/seeder/main.go -all

# Seed specific data types
go run cmd/seeder/main.go -seed UserSeeder
go run cmd/seeder/main.go -seed CategorySeeder
go run cmd/seeder/main.go -seed ProductSeeder

# Clear all data (useful for testing)
go run cmd/seeder/main.go -clear

# Show help
go run cmd/seeder/main.go -help
```

### Using Makefile

For convenience, use the provided Makefile commands:

```bash
# Seed all data
make seed-all

# Seed specific types
make seed-users
make seed-categories
make seed-products

# Clear database
make clear-db
```

### Programmatic Usage

You can also use seeders programmatically in your code:

```go
import (
    "bsmart-backend-challenge/internal/database/seeders"
    "bsmart-backend-challenge/internal/domain/models"
)

// Initialize database
db, err := database.InitializeWithMigrations(&cfg.Database, models.GetAllModels()...)
if err != nil {
    log.Fatal(err)
}

// Create seeder manager
seederManager := seeders.NewSeederManager(db.GetDB())

// Seed all data
if err := seederManager.SeedAll(); err != nil {
    log.Fatal(err)
}

// Or seed specific data
if err := seederManager.SeedSpecific("UserSeeder"); err != nil {
    log.Fatal(err)
}
```

## Seeder Features

### Idempotent Operations
- Seeders check for existing data before creating new records
- Safe to run multiple times without creating duplicates
- Logs when skipping existing records

### Realistic Test Data
- Products have varied prices and stock levels
- Categories are properly associated with relevant products
- Product history includes realistic price/stock changes over time
- User accounts include both admin and client roles

### Dependency Management
- Seeders run in the correct order (Users → Categories → Products)
- Foreign key relationships are properly maintained
- Many-to-many relationships are correctly established

### Logging and Feedback
- Detailed logging of seeder operations
- Progress indicators for long-running operations
- Error reporting with specific failure details

## Development Workflow

### Initial Setup
1. Configure your database connection in `.env`
2. Run migrations: `make run` (migrations run automatically)
3. Seed test data: `make seed-all`

### Testing Workflow
1. Clear existing data: `make clear-db`
2. Seed fresh test data: `make seed-all`
3. Run your tests

### Adding New Seeders

To add a new seeder:

1. Create a new seeder file in `internal/database/seeders/`
2. Implement the `Seeder` interface:
   ```go
   type MySeeder struct{}
   
   func (s *MySeeder) GetName() string {
       return "MySeeder"
   }
   
   func (s *MySeeder) Seed(db *gorm.DB) error {
       // Your seeding logic here
       return nil
   }
   ```
3. Add it to the seeder manager in `seeder.go`
4. Update documentation

## Sample Data Details

### Test Users
| Username | Email | Role | Password |
|----------|-------|------|----------|
| admin | admin@bsmart.com | admin | admin123 |
| client1 | client1@example.com | client | client123 |
| client2 | client2@example.com | client | client123 |
| testuser | test@example.com | client | test123 |

### Product Categories
The system includes 10 diverse categories covering electronics, fashion, books, home goods, sports, health, toys, automotive, food, and office supplies.

### Sample Products
20 realistic products ranging from smartphones and laptops to books and household items, with proper category associations and varied pricing.

## Best Practices

1. **Always run migrations first** before seeding
2. **Use `make seed-all`** for initial development setup
3. **Clear data between test runs** to ensure clean state
4. **Check logs** for any seeding errors or warnings
5. **Backup production data** before running seeders in production environments

## Troubleshooting

### Common Issues

**"Failed to connect to database"**
- Check your `.env` configuration
- Ensure PostgreSQL is running
- Verify database credentials

**"Table doesn't exist"**
- Run migrations first: `make run` or start the server
- Ensure all models are included in migration

**"Duplicate key error"**
- This is normal - seeders skip existing records
- Use `make clear-db` if you want fresh data

**"Foreign key constraint violation"**
- Ensure seeders run in correct order (handled automatically)
- Check that referenced records exist

For additional help, check the application logs for detailed error messages.
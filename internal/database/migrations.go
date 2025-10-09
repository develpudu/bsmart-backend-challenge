package database

import (
	"fmt"

	"github.com/develpudu/bsmart-backend-challenge/develop/internal/logger"

	"gorm.io/gorm"
)

// Migrator handles database migrations
type Migrator struct {
	db *gorm.DB
}

// NewMigrator creates a new migrator instance
func NewMigrator(db *gorm.DB) *Migrator {
	return &Migrator{db: db}
}

// AutoMigrate runs automatic migrations for all models
func (m *Migrator) AutoMigrate(models ...interface{}) error {
	logger.Info("Starting database migrations...")

	for _, model := range models {
		if err := m.db.AutoMigrate(model); err != nil {
			return fmt.Errorf("failed to migrate model %T: %w", model, err)
		}
		logger.Infof("Successfully migrated model: %T", model)
	}

	logger.Info("Database migrations completed successfully")
	return nil
}

// CreateIndexes creates custom indexes that aren't handled by GORM tags
func (m *Migrator) CreateIndexes() error {
	logger.Info("Creating custom database indexes...")

	// Create indexes for better query performance
	indexes := []string{
		"CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_products_name ON products USING gin(to_tsvector('english', name))",
		"CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_products_price ON products (price)",
		"CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_products_stock ON products (stock)",
		"CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_products_created_at ON products (created_at)",
		"CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_categories_name ON categories USING gin(to_tsvector('english', name))",
		"CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_product_history_product_id ON product_histories (product_id)",
		"CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_product_history_changed_at ON product_histories (changed_at)",
		"CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_users_username ON users (username)",
		"CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_users_email ON users (email)",
	}

	for _, indexSQL := range indexes {
		if err := m.db.Exec(indexSQL).Error; err != nil {
			// Log warning but don't fail - indexes might already exist
			logger.Warnf("Failed to create index: %v", err)
		}
	}

	logger.Info("Custom database indexes creation completed")
	return nil
}

// DropAllTables drops all tables (useful for testing)
func (m *Migrator) DropAllTables(models ...interface{}) error {
	logger.Warn("Dropping all database tables...")

	// Reverse order for proper foreign key handling
	for i := len(models) - 1; i >= 0; i-- {
		if err := m.db.Migrator().DropTable(models[i]); err != nil {
			return fmt.Errorf("failed to drop table for model %T: %w", models[i], err)
		}
	}

	logger.Info("All database tables dropped successfully")
	return nil
}
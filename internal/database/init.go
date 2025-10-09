package database

import (
	"fmt"

	"bsmart-backend-challenge/internal/config"
	"bsmart-backend-challenge/internal/logger"
)

// Initialize sets up the database connection and runs migrations
func Initialize(cfg *config.DatabaseConfig) (*Database, error) {
	logger.Info("Initializing database connection...")

	// Create database connection
	db, err := New(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	// Test the connection
	if err := db.HealthCheck(); err != nil {
		return nil, fmt.Errorf("database health check failed: %w", err)
	}

	logger.Info("Database initialized successfully")
	return db, nil
}

// InitializeWithMigrations initializes the database and runs migrations
func InitializeWithMigrations(cfg *config.DatabaseConfig, models ...interface{}) (*Database, error) {
	db, err := Initialize(cfg)
	if err != nil {
		return nil, err
	}

	// Run migrations
	migrator := NewMigrator(db.DB)
	if err := migrator.AutoMigrate(models...); err != nil {
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	// Create custom indexes
	if err := migrator.CreateIndexes(); err != nil {
		logger.Warnf("Failed to create some custom indexes: %v", err)
		// Don't fail initialization for index creation failures
	}

	return db, nil
}
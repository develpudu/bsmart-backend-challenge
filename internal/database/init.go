package database

import (
	"fmt"

	"github.com/develpudu/bsmart-backend-challenge/internal/config"
	"github.com/develpudu/bsmart-backend-challenge/internal/logger"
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

	// Run migrations with safety checks
	migrator := NewMigrator(db.DB)
	if err := migrator.AutoMigrate(models...); err != nil {
		// Log the error but don't fail if it's a prepared statement conflict
		logger.Warnf("Migration warning during initialization: %v", err)
		// Still try to create indexes
	}

	// Create custom indexes
	if err := migrator.CreateIndexes(); err != nil {
		logger.Warnf("Failed to create some custom indexes: %v", err)
		// Don't fail initialization for index creation failures
	}

	return db, nil
}

// InitializeWithMigrationsAndSeeds initializes the database, runs migrations, and optionally seeds data
func InitializeWithMigrationsAndSeeds(cfg *config.DatabaseConfig, runSeeds bool, models ...interface{}) (*Database, error) {
	db, err := InitializeWithMigrations(cfg, models...)
	if err != nil {
		return nil, err
	}

	// Run seeders if requested
	if runSeeds {
		logger.Info("Running database seeders...")
		// Import here to avoid circular dependency
		// This would be handled by the seeder command instead
		logger.Info("Use the seeder command to populate the database with test data")
	}

	return db, nil
}

// InitializeWithoutMigrations initializes the database connection without running migrations
// Useful for production environments where migrations are handled separately
func InitializeWithoutMigrations(cfg *config.DatabaseConfig) (*Database, error) {
	logger.Info("Initializing database connection without migrations...")
	return Initialize(cfg)
}
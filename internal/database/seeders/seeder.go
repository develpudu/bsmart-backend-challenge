package seeders

import (
	"fmt"

	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/models"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/logger"

	"gorm.io/gorm"
)

// Seeder interface for all seeders
type Seeder interface {
	Seed(db *gorm.DB) error
	GetName() string
}

// SeederManager manages all seeders
type SeederManager struct {
	db      *gorm.DB
	seeders []Seeder
}

// NewSeederManager creates a new seeder manager
func NewSeederManager(db *gorm.DB) *SeederManager {
	return &SeederManager{
		db: db,
		seeders: []Seeder{
			&UserSeeder{},
			&CategorySeeder{},
			&ProductSeeder{},
		},
	}
}

// SeedAll runs all seeders
func (sm *SeederManager) SeedAll() error {
	logger.Info("Starting database seeding...")

	for _, seeder := range sm.seeders {
		logger.Infof("Running seeder: %s", seeder.GetName())
		
		if err := seeder.Seed(sm.db); err != nil {
			return fmt.Errorf("failed to run seeder %s: %w", seeder.GetName(), err)
		}
		
		logger.Infof("Seeder %s completed successfully", seeder.GetName())
	}

	logger.Info("Database seeding completed successfully")
	return nil
}

// SeedSpecific runs a specific seeder by name
func (sm *SeederManager) SeedSpecific(name string) error {
	for _, seeder := range sm.seeders {
		if seeder.GetName() == name {
			logger.Infof("Running specific seeder: %s", name)
			
			if err := seeder.Seed(sm.db); err != nil {
				return fmt.Errorf("failed to run seeder %s: %w", name, err)
			}
			
			logger.Infof("Seeder %s completed successfully", name)
			return nil
		}
	}
	
	return fmt.Errorf("seeder %s not found", name)
}

// ClearAll clears all data from tables (useful for testing)
func (sm *SeederManager) ClearAll() error {
	logger.Warn("Clearing all data from database...")

	// Clear in reverse order to handle foreign key constraints
	tables := []interface{}{
		&models.ProductHistory{},
		&models.Product{},
		&models.Category{},
		&models.User{},
	}

	for _, table := range tables {
		if err := sm.db.Unscoped().Where("1 = 1").Delete(table).Error; err != nil {
			return fmt.Errorf("failed to clear table %T: %w", table, err)
		}
	}

	// Clear many-to-many junction table
	if err := sm.db.Exec("DELETE FROM product_categories").Error; err != nil {
		return fmt.Errorf("failed to clear product_categories table: %w", err)
	}

	logger.Info("All data cleared successfully")
	return nil
}
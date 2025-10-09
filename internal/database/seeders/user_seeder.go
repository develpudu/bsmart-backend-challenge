package seeders

import (
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/models"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/logger"

	"gorm.io/gorm"
)

// UserSeeder seeds users for testing
type UserSeeder struct{}

// GetName returns the seeder name
func (s *UserSeeder) GetName() string {
	return "UserSeeder"
}

// Seed creates test users
func (s *UserSeeder) Seed(db *gorm.DB) error {
	users := []models.User{
		{
			Username: "admin",
			Email:    "admin@bsmart.com",
			Password: "admin123", // Will be hashed by the model hook
			Role:     models.RoleAdmin,
		},
		{
			Username: "client1",
			Email:    "client1@example.com",
			Password: "client123", // Will be hashed by the model hook
			Role:     models.RoleClient,
		},
		{
			Username: "client2",
			Email:    "client2@example.com",
			Password: "client123", // Will be hashed by the model hook
			Role:     models.RoleClient,
		},
		{
			Username: "testuser",
			Email:    "test@example.com",
			Password: "test123", // Will be hashed by the model hook
			Role:     models.RoleClient,
		},
	}

	for _, user := range users {
		// Check if user already exists
		var existingUser models.User
		if err := db.Where("username = ? OR email = ?", user.Username, user.Email).First(&existingUser).Error; err == nil {
			logger.Infof("User %s already exists, skipping", user.Username)
			continue
		}

		// Create the user
		if err := db.Create(&user).Error; err != nil {
			return err
		}

		logger.Infof("Created user: %s (%s)", user.Username, user.Role)
	}

	return nil
}
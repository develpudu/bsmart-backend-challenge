package seeders

import (
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/models"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/logger"

	"gorm.io/gorm"
)

// CategorySeeder seeds categories for testing
type CategorySeeder struct{}

// GetName returns the seeder name
func (s *CategorySeeder) GetName() string {
	return "CategorySeeder"
}

// Seed creates test categories
func (s *CategorySeeder) Seed(db *gorm.DB) error {
	categories := []models.Category{
		{
			Name:        "Electronics",
			Description: "Electronic devices and gadgets including smartphones, laptops, and accessories",
		},
		{
			Name:        "Clothing",
			Description: "Fashion and apparel for men, women, and children",
		},
		{
			Name:        "Books",
			Description: "Physical and digital books across all genres and topics",
		},
		{
			Name:        "Home & Garden",
			Description: "Home improvement, furniture, and gardening supplies",
		},
		{
			Name:        "Sports & Outdoors",
			Description: "Sports equipment, outdoor gear, and fitness accessories",
		},
		{
			Name:        "Health & Beauty",
			Description: "Personal care, cosmetics, and health products",
		},
		{
			Name:        "Toys & Games",
			Description: "Toys, board games, and entertainment for all ages",
		},
		{
			Name:        "Automotive",
			Description: "Car parts, accessories, and automotive tools",
		},
		{
			Name:        "Food & Beverages",
			Description: "Groceries, snacks, and beverages",
		},
		{
			Name:        "Office Supplies",
			Description: "Stationery, office equipment, and business supplies",
		},
	}

	for _, category := range categories {
		// Check if category already exists
		var existingCategory models.Category
		if err := db.Where("name = ?", category.Name).First(&existingCategory).Error; err == nil {
			logger.Infof("Category %s already exists, skipping", category.Name)
			continue
		}

		// Create the category
		if err := db.Create(&category).Error; err != nil {
			return err
		}

		logger.Infof("Created category: %s", category.Name)
	}

	return nil
}
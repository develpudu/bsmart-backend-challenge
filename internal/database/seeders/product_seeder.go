package seeders

import (
	"math/rand"
	"time"

	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/models"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/logger"

	"gorm.io/gorm"
)

// ProductSeeder seeds products for testing
type ProductSeeder struct{}

// GetName returns the seeder name
func (s *ProductSeeder) GetName() string {
	return "ProductSeeder"
}

// Seed creates test products
func (s *ProductSeeder) Seed(db *gorm.DB) error {
	// First, get all categories to assign to products
	var categories []models.Category
	if err := db.Find(&categories).Error; err != nil {
		return err
	}

	if len(categories) == 0 {
		logger.Warn("No categories found, products will be created without categories")
	}

	products := []struct {
		Name        string
		Description string
		Price       float64
		Stock       int
		CategoryNames []string
	}{
		{
			Name:        "iPhone 15 Pro",
			Description: "Latest Apple smartphone with advanced camera system and A17 Pro chip",
			Price:       999.99,
			Stock:       50,
			CategoryNames: []string{"Electronics"},
		},
		{
			Name:        "Samsung Galaxy S24",
			Description: "Premium Android smartphone with AI-powered features",
			Price:       899.99,
			Stock:       75,
			CategoryNames: []string{"Electronics"},
		},
		{
			Name:        "MacBook Air M3",
			Description: "Ultra-thin laptop with Apple M3 chip and all-day battery life",
			Price:       1199.99,
			Stock:       30,
			CategoryNames: []string{"Electronics"},
		},
		{
			Name:        "Nike Air Max 270",
			Description: "Comfortable running shoes with Max Air cushioning",
			Price:       150.00,
			Stock:       100,
			CategoryNames: []string{"Clothing", "Sports & Outdoors"},
		},
		{
			Name:        "Levi's 501 Original Jeans",
			Description: "Classic straight-fit jeans made from premium denim",
			Price:       89.99,
			Stock:       200,
			CategoryNames: []string{"Clothing"},
		},
		{
			Name:        "The Great Gatsby",
			Description: "Classic American novel by F. Scott Fitzgerald",
			Price:       12.99,
			Stock:       500,
			CategoryNames: []string{"Books"},
		},
		{
			Name:        "Programming Pearls",
			Description: "Essential book for software developers and computer scientists",
			Price:       45.99,
			Stock:       80,
			CategoryNames: []string{"Books"},
		},
		{
			Name:        "IKEA BILLY Bookshelf",
			Description: "Adjustable shelves bookcase in white finish",
			Price:       59.99,
			Stock:       25,
			CategoryNames: []string{"Home & Garden"},
		},
		{
			Name:        "Dyson V15 Detect",
			Description: "Cordless vacuum cleaner with laser dust detection",
			Price:       749.99,
			Stock:       15,
			CategoryNames: []string{"Home & Garden"},
		},
		{
			Name:        "Wilson Tennis Racket",
			Description: "Professional tennis racket for intermediate to advanced players",
			Price:       199.99,
			Stock:       40,
			CategoryNames: []string{"Sports & Outdoors"},
		},
		{
			Name:        "Yoga Mat Premium",
			Description: "Non-slip exercise mat perfect for yoga and fitness",
			Price:       39.99,
			Stock:       150,
			CategoryNames: []string{"Sports & Outdoors", "Health & Beauty"},
		},
		{
			Name:        "LEGO Creator Expert Set",
			Description: "Advanced building set for adult LEGO enthusiasts",
			Price:       299.99,
			Stock:       20,
			CategoryNames: []string{"Toys & Games"},
		},
		{
			Name:        "Monopoly Board Game",
			Description: "Classic family board game for 2-8 players",
			Price:       24.99,
			Stock:       60,
			CategoryNames: []string{"Toys & Games"},
		},
		{
			Name:        "Car Phone Mount",
			Description: "Universal smartphone holder for car dashboard",
			Price:       19.99,
			Stock:       300,
			CategoryNames: []string{"Automotive", "Electronics"},
		},
		{
			Name:        "Organic Green Tea",
			Description: "Premium organic green tea leaves, 100 tea bags",
			Price:       15.99,
			Stock:       250,
			CategoryNames: []string{"Food & Beverages", "Health & Beauty"},
		},
		{
			Name:        "Wireless Mouse",
			Description: "Ergonomic wireless mouse with precision tracking",
			Price:       29.99,
			Stock:       120,
			CategoryNames: []string{"Electronics", "Office Supplies"},
		},
		{
			Name:        "Notebook Set",
			Description: "Pack of 3 lined notebooks for office or school use",
			Price:       12.99,
			Stock:       400,
			CategoryNames: []string{"Office Supplies"},
		},
		{
			Name:        "Bluetooth Headphones",
			Description: "Noise-cancelling over-ear headphones with 30-hour battery",
			Price:       199.99,
			Stock:       85,
			CategoryNames: []string{"Electronics"},
		},
		{
			Name:        "Coffee Maker",
			Description: "Programmable drip coffee maker with thermal carafe",
			Price:       89.99,
			Stock:       45,
			CategoryNames: []string{"Home & Garden"},
		},
		{
			Name:        "Skincare Set",
			Description: "Complete skincare routine with cleanser, toner, and moisturizer",
			Price:       79.99,
			Stock:       90,
			CategoryNames: []string{"Health & Beauty"},
		},
	}

	// Create a map of category names to category objects for easy lookup
	categoryMap := make(map[string]*models.Category)
	for i := range categories {
		categoryMap[categories[i].Name] = &categories[i]
	}

	for _, productData := range products {
		// Check if product already exists
		var existingProduct models.Product
		if err := db.Where("name = ?", productData.Name).First(&existingProduct).Error; err == nil {
			logger.Infof("Product %s already exists, skipping", productData.Name)
			continue
		}

		// Create the product
		product := models.Product{
			Name:        productData.Name,
			Description: productData.Description,
			Price:       productData.Price,
			Stock:       productData.Stock,
		}

		// Find and assign categories
		var productCategories []models.Category
		for _, categoryName := range productData.CategoryNames {
			if category, exists := categoryMap[categoryName]; exists {
				productCategories = append(productCategories, *category)
			}
		}
		product.Categories = productCategories

		if err := db.Create(&product).Error; err != nil {
			return err
		}

		logger.Infof("Created product: %s (Price: $%.2f, Stock: %d, Categories: %v)", 
			product.Name, product.Price, product.Stock, productData.CategoryNames)
	}

	// Create some product history entries for demonstration
	if err := s.seedProductHistory(db); err != nil {
		logger.Warnf("Failed to seed product history: %v", err)
	}

	return nil
}

// seedProductHistory creates some sample product history entries
func (s *ProductSeeder) seedProductHistory(db *gorm.DB) error {
	var products []models.Product
	if err := db.Limit(5).Find(&products).Error; err != nil {
		return err
	}

	rand.Seed(time.Now().UnixNano())

	for _, product := range products {
		// Create 2-3 history entries per product
		historyCount := rand.Intn(3) + 2
		
		for i := 0; i < historyCount; i++ {
			// Generate random historical data
			daysAgo := rand.Intn(30) + 1
			historicalPrice := product.Price * (0.8 + rand.Float64()*0.4) // ±20% price variation
			historicalStock := rand.Intn(200) + 10

			history := models.ProductHistory{
				ProductID: product.ID,
				Price:     historicalPrice,
				Stock:     historicalStock,
				ChangedAt: time.Now().AddDate(0, 0, -daysAgo),
			}

			if err := db.Create(&history).Error; err != nil {
				logger.Warnf("Failed to create history for product %s: %v", product.Name, err)
			}
		}
	}

	logger.Info("Created sample product history entries")
	return nil
}
package repository

import (
	"testing"
	"time"

	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/dto"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type ProductRepositoryTestSuite struct {
	suite.Suite
	db   *gorm.DB
	repo ProductRepository
}

func (suite *ProductRepositoryTestSuite) SetupSuite() {
	// Use in-memory SQLite for testing
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	suite.Require().NoError(err)

	// Auto-migrate tables
	err = db.AutoMigrate(&models.Product{}, &models.Category{}, &models.ProductHistory{})
	suite.Require().NoError(err)

	suite.db = db
	suite.repo = NewProductRepository(db)
}

func (suite *ProductRepositoryTestSuite) TearDownTest() {
	// Clean up data after each test
	suite.db.Exec("DELETE FROM product_categories")
	suite.db.Exec("DELETE FROM product_histories")
	suite.db.Exec("DELETE FROM products")
	suite.db.Exec("DELETE FROM categories")
}

func (suite *ProductRepositoryTestSuite) TestCreate() {
	// Create test categories
	category1 := &models.Category{Name: "Electronics", Description: "Electronic devices"}
	category2 := &models.Category{Name: "Gadgets", Description: "Cool gadgets"}
	suite.db.Create(category1)
	suite.db.Create(category2)

	// Create product with categories
	product := &models.Product{
		Name:        "Test Product",
		Description: "Test Description",
		Price:       99.99,
		Stock:       10,
		Categories:  []models.Category{*category1, *category2},
	}

	err := suite.repo.Create(product)
	assert.NoError(suite.T(), err)
	assert.NotZero(suite.T(), product.ID)
	assert.Len(suite.T(), product.Categories, 2)
}

func (suite *ProductRepositoryTestSuite) TestGetByID() {
	// Create test product
	product := &models.Product{
		Name:        "Test Product",
		Description: "Test Description",
		Price:       99.99,
		Stock:       10,
	}
	suite.db.Create(product)

	// Test successful retrieval
	retrieved, err := suite.repo.GetByID(product.ID)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), product.Name, retrieved.Name)
	assert.Equal(suite.T(), product.Price, retrieved.Price)

	// Test not found
	_, err = suite.repo.GetByID(999)
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "not found")
}

func (suite *ProductRepositoryTestSuite) TestGetAll() {
	// Create test products
	products := []models.Product{
		{Name: "Product 1", Price: 10.0, Stock: 5},
		{Name: "Product 2", Price: 20.0, Stock: 10},
		{Name: "Product 3", Price: 30.0, Stock: 15},
	}

	for i := range products {
		suite.db.Create(&products[i])
	}

	// Test pagination
	params := &dto.PaginationParams{Page: 1, PageSize: 2}
	result, meta, err := suite.repo.GetAll(params)

	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), result, 2)
	assert.Equal(suite.T(), int64(3), meta.Total)
	assert.Equal(suite.T(), 2, meta.TotalPages)
}

func (suite *ProductRepositoryTestSuite) TestUpdate() {
	// Create test product
	product := &models.Product{
		Name:        "Original Name",
		Description: "Original Description",
		Price:       99.99,
		Stock:       10,
	}
	suite.db.Create(product)

	// Update product
	product.Name = "Updated Name"
	product.Price = 149.99
	err := suite.repo.Update(product)

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "Updated Name", product.Name)
	assert.Equal(suite.T(), 149.99, product.Price)
}

func (suite *ProductRepositoryTestSuite) TestDelete() {
	// Create test product
	product := &models.Product{
		Name:        "Test Product",
		Price:       99.99,
		Stock:       10,
	}
	suite.db.Create(product)

	// Test successful deletion
	err := suite.repo.Delete(product.ID)
	assert.NoError(suite.T(), err)

	// Verify product is soft deleted
	var count int64
	suite.db.Model(&models.Product{}).Where("id = ?", product.ID).Count(&count)
	assert.Equal(suite.T(), int64(0), count)

	// Test deleting non-existent product
	err = suite.repo.Delete(999)
	assert.Error(suite.T(), err)
}

func (suite *ProductRepositoryTestSuite) TestSearch() {
	// Create test products with categories
	category := &models.Category{Name: "Electronics"}
	suite.db.Create(category)

	products := []models.Product{
		{Name: "iPhone", Description: "Apple smartphone", Price: 999.99, Stock: 50, Categories: []models.Category{*category}},
		{Name: "Samsung Galaxy", Description: "Android phone", Price: 799.99, Stock: 30},
		{Name: "iPad", Description: "Apple tablet", Price: 599.99, Stock: 20, Categories: []models.Category{*category}},
	}

	for i := range products {
		suite.db.Create(&products[i])
	}

	// Test search by name (case-insensitive)
	params := &dto.SearchParams{
		Query: "phone",
		PaginationParams: dto.PaginationParams{Page: 1, PageSize: 10},
	}
	result, meta, err := suite.repo.Search(params)

	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), result, 2) // iPhone and Samsung Galaxy (both have "phone" in description)
	assert.Equal(suite.T(), int64(2), meta.Total)

	// Test search by price range
	params = &dto.SearchParams{
		MinPrice: 600.0,
		MaxPrice: 800.0,
		PaginationParams: dto.PaginationParams{Page: 1, PageSize: 10},
	}
	result, meta, err = suite.repo.Search(params)

	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), result, 2) // Samsung Galaxy and iPad
}

func (suite *ProductRepositoryTestSuite) TestGetHistory() {
	// Create test product
	product := &models.Product{Name: "Test Product", Price: 99.99, Stock: 10}
	suite.db.Create(product)

	// Create history entries
	now := time.Now()
	histories := []models.ProductHistory{
		{ProductID: product.ID, Price: 89.99, Stock: 15, ChangedAt: now.Add(-2 * time.Hour)},
		{ProductID: product.ID, Price: 79.99, Stock: 20, ChangedAt: now.Add(-1 * time.Hour)},
	}

	for i := range histories {
		suite.db.Create(&histories[i])
	}

	// Test get all history
	result, err := suite.repo.GetHistory(product.ID, time.Time{}, time.Time{})
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), result, 2)

	// Test get history with date range
	start := now.Add(-90 * time.Minute)
	end := now.Add(-30 * time.Minute)
	result, err = suite.repo.GetHistory(product.ID, start, end)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), result, 1)
}

func TestProductRepositoryTestSuite(t *testing.T) {
	suite.Run(t, new(ProductRepositoryTestSuite))
}
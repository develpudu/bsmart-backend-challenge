package repository

import (
	"fmt"
	"strings"
	"time"

	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/dto"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/models"
	"github.com/develpudu/bsmart-backend-challenge/develop/pkg/utils"

	"gorm.io/gorm"
)

// productRepository implements ProductRepository interface
type productRepository struct {
	db *gorm.DB
}

// NewProductRepository creates a new product repository
func NewProductRepository(db *gorm.DB) ProductRepository {
	return &productRepository{db: db}
}

// Create creates a new product
func (r *productRepository) Create(product *models.Product) error {
	if err := r.db.Create(product).Error; err != nil {
		return fmt.Errorf("failed to create product: %w", err)
	}
	
	// Load the created product with associations
	return r.db.Preload("Categories").First(product, product.ID).Error
}

// GetByID retrieves a product by ID with its categories
func (r *productRepository) GetByID(id uint) (*models.Product, error) {
	var product models.Product
	
	if err := r.db.Preload("Categories").First(&product, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("product with ID %d not found", id)
		}
		return nil, fmt.Errorf("failed to get product: %w", err)
	}
	
	return &product, nil
}

// GetAll retrieves all products with pagination
func (r *productRepository) GetAll(params *dto.PaginationParams) ([]models.Product, *dto.PaginationMeta, error) {
	params = utils.NormalizePaginationParams(params)
	
	var products []models.Product
	var total int64
	
	// Count total records
	if err := r.db.Model(&models.Product{}).Count(&total).Error; err != nil {
		return nil, nil, fmt.Errorf("failed to count products: %w", err)
	}
	
	// Get paginated results
	offset := utils.CalculateOffset(params.Page, params.PageSize)
	if err := r.db.Preload("Categories").
		Offset(offset).
		Limit(params.PageSize).
		Find(&products).Error; err != nil {
		return nil, nil, fmt.Errorf("failed to get products: %w", err)
	}
	
	meta := utils.CreatePaginationMeta(params.Page, params.PageSize, total)
	return products, meta, nil
}

// Update updates an existing product
func (r *productRepository) Update(product *models.Product) error {
	// Start a transaction to handle category associations
	return r.db.Transaction(func(tx *gorm.DB) error {
		// Update the product
		if err := tx.Save(product).Error; err != nil {
			return fmt.Errorf("failed to update product: %w", err)
		}
		
		// Replace category associations
		if err := tx.Model(product).Association("Categories").Replace(product.Categories); err != nil {
			return fmt.Errorf("failed to update product categories: %w", err)
		}
		
		// Reload with associations
		return tx.Preload("Categories").First(product, product.ID).Error
	})
}

// Delete soft deletes a product
func (r *productRepository) Delete(id uint) error {
	result := r.db.Delete(&models.Product{}, id)
	if result.Error != nil {
		return fmt.Errorf("failed to delete product: %w", result.Error)
	}
	
	if result.RowsAffected == 0 {
		return fmt.Errorf("product with ID %d not found", id)
	}
	
	return nil
}

// Search searches products with filters, sorting, and pagination
func (r *productRepository) Search(params *dto.SearchParams) ([]models.Product, *dto.PaginationMeta, error) {
	params = utils.NormalizeSearchParams(params)
	
	var products []models.Product
	var total int64
	
	// Build the query
	query := r.db.Model(&models.Product{}).Preload("Categories")
	
	// Apply search filters
	if params.Query != "" {
		normalizedQuery := utils.NormalizeSearchQuery(params.Query)
		searchPattern := "%" + normalizedQuery + "%"
		query = query.Where("LOWER(name) LIKE ? OR LOWER(description) LIKE ?", searchPattern, searchPattern)
	}
	
	// Apply price filters
	if params.MinPrice > 0 {
		query = query.Where("price >= ?", params.MinPrice)
	}
	if params.MaxPrice > 0 {
		query = query.Where("price <= ?", params.MaxPrice)
	}
	
	// Apply category filter
	if params.CategoryID > 0 {
		query = query.Joins("JOIN product_categories ON products.id = product_categories.product_id").
			Where("product_categories.category_id = ?", params.CategoryID)
	}
	
	// Count total records with filters
	if err := query.Count(&total).Error; err != nil {
		return nil, nil, fmt.Errorf("failed to count filtered products: %w", err)
	}
	
	// Apply sorting
	orderClause := r.buildOrderClause(params.SortBy, params.SortOrder)
	query = query.Order(orderClause)
	
	// Apply pagination
	offset := utils.CalculateOffset(params.Page, params.PageSize)
	if err := query.Offset(offset).Limit(params.PageSize).Find(&products).Error; err != nil {
		return nil, nil, fmt.Errorf("failed to search products: %w", err)
	}
	
	meta := utils.CreatePaginationMeta(params.Page, params.PageSize, total)
	return products, meta, nil
}

// GetHistory retrieves product history within a date range
func (r *productRepository) GetHistory(productID uint, start, end time.Time) ([]models.ProductHistory, error) {
	var history []models.ProductHistory
	
	query := r.db.Where("product_id = ?", productID)
	
	if !start.IsZero() {
		query = query.Where("changed_at >= ?", start)
	}
	if !end.IsZero() {
		query = query.Where("changed_at <= ?", end)
	}
	
	if err := query.Order("changed_at DESC").Find(&history).Error; err != nil {
		return nil, fmt.Errorf("failed to get product history: %w", err)
	}
	
	return history, nil
}

// GetByIDs retrieves multiple products by their IDs
func (r *productRepository) GetByIDs(ids []uint) ([]models.Product, error) {
	if len(ids) == 0 {
		return []models.Product{}, nil
	}
	
	var products []models.Product
	if err := r.db.Preload("Categories").Where("id IN ?", ids).Find(&products).Error; err != nil {
		return nil, fmt.Errorf("failed to get products by IDs: %w", err)
	}
	
	return products, nil
}

// buildOrderClause builds the ORDER BY clause for queries
func (r *productRepository) buildOrderClause(sortBy, sortOrder string) string {
	// Validate sort fields to prevent SQL injection
	validSortFields := map[string]string{
		"name":       "name",
		"price":      "price",
		"stock":      "stock",
		"created_at": "created_at",
		"updated_at": "updated_at",
	}
	
	field, exists := validSortFields[sortBy]
	if !exists {
		field = "name" // Default sort field
	}
	
	order := strings.ToUpper(sortOrder)
	if order != "DESC" {
		order = "ASC" // Default sort order
	}
	
	return fmt.Sprintf("%s %s", field, order)
}
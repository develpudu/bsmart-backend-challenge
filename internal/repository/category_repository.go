package repository

import (
	"fmt"
	"strings"

	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/dto"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/models"
	"github.com/develpudu/bsmart-backend-challenge/develop/pkg/utils"

	"gorm.io/gorm"
)

// categoryRepository implements CategoryRepository interface
type categoryRepository struct {
	db *gorm.DB
}

// NewCategoryRepository creates a new category repository
func NewCategoryRepository(db *gorm.DB) CategoryRepository {
	return &categoryRepository{db: db}
}

// Create creates a new category
func (r *categoryRepository) Create(category *models.Category) error {
	if err := r.db.Create(category).Error; err != nil {
		return fmt.Errorf("failed to create category: %w", err)
	}
	return nil
}

// GetByID retrieves a category by ID
func (r *categoryRepository) GetByID(id uint) (*models.Category, error) {
	var category models.Category
	
	if err := r.db.First(&category, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("category with ID %d not found", id)
		}
		return nil, fmt.Errorf("failed to get category: %w", err)
	}
	
	return &category, nil
}

// GetAll retrieves all categories
func (r *categoryRepository) GetAll() ([]models.Category, error) {
	var categories []models.Category
	
	if err := r.db.Order("name ASC").Find(&categories).Error; err != nil {
		return nil, fmt.Errorf("failed to get categories: %w", err)
	}
	
	return categories, nil
}

// Update updates an existing category
func (r *categoryRepository) Update(category *models.Category) error {
	if err := r.db.Save(category).Error; err != nil {
		return fmt.Errorf("failed to update category: %w", err)
	}
	return nil
}

// Delete soft deletes a category
func (r *categoryRepository) Delete(id uint) error {
	// First check if category has associated products
	hasProducts, err := r.HasProducts(id)
	if err != nil {
		return fmt.Errorf("failed to check category products: %w", err)
	}
	
	if hasProducts {
		return fmt.Errorf("cannot delete category: it has associated products")
	}
	
	result := r.db.Delete(&models.Category{}, id)
	if result.Error != nil {
		return fmt.Errorf("failed to delete category: %w", result.Error)
	}
	
	if result.RowsAffected == 0 {
		return fmt.Errorf("category with ID %d not found", id)
	}
	
	return nil
}

// Search searches categories with filters, sorting, and pagination
func (r *categoryRepository) Search(params *dto.SearchParams) ([]models.Category, *dto.PaginationMeta, error) {
	params = utils.NormalizeSearchParams(params)
	
	var categories []models.Category
	var total int64
	
	// Build the query
	query := r.db.Model(&models.Category{})
	
	// Apply search filters
	if params.Query != "" {
		normalizedQuery := utils.NormalizeSearchQuery(params.Query)
		searchPattern := "%" + normalizedQuery + "%"
		query = query.Where("LOWER(name) LIKE ? OR LOWER(description) LIKE ?", searchPattern, searchPattern)
	}
	
	// Count total records with filters
	if err := query.Count(&total).Error; err != nil {
		return nil, nil, fmt.Errorf("failed to count filtered categories: %w", err)
	}
	
	// Apply sorting
	orderClause := r.buildOrderClause(params.SortBy, params.SortOrder)
	query = query.Order(orderClause)
	
	// Apply pagination
	offset := utils.CalculateOffset(params.Page, params.PageSize)
	if err := query.Offset(offset).Limit(params.PageSize).Find(&categories).Error; err != nil {
		return nil, nil, fmt.Errorf("failed to search categories: %w", err)
	}
	
	meta := utils.CreatePaginationMeta(params.Page, params.PageSize, total)
	return categories, meta, nil
}

// GetByIDs retrieves multiple categories by their IDs
func (r *categoryRepository) GetByIDs(ids []uint) ([]models.Category, error) {
	if len(ids) == 0 {
		return []models.Category{}, nil
	}
	
	var categories []models.Category
	if err := r.db.Where("id IN ?", ids).Find(&categories).Error; err != nil {
		return nil, fmt.Errorf("failed to get categories by IDs: %w", err)
	}
	
	return categories, nil
}

// HasProducts checks if a category has associated products
func (r *categoryRepository) HasProducts(categoryID uint) (bool, error) {
	var count int64
	
	if err := r.db.Model(&models.Product{}).
		Joins("JOIN product_categories ON products.id = product_categories.product_id").
		Where("product_categories.category_id = ?", categoryID).
		Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to count category products: %w", err)
	}
	
	return count > 0, nil
}

// buildOrderClause builds the ORDER BY clause for queries
func (r *categoryRepository) buildOrderClause(sortBy, sortOrder string) string {
	// Validate sort fields to prevent SQL injection
	validSortFields := map[string]string{
		"name":       "name",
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
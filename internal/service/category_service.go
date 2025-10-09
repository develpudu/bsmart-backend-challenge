package service

import (
	"fmt"

	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/dto"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/mapper"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/models"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/validation"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/logger"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/repository"
)

// categoryService implements CategoryService interface
type categoryService struct {
	categoryRepo repository.CategoryRepository
	eventEmitter CategoryEventEmitter
}

// CategoryEventEmitter interface for WebSocket events
type CategoryEventEmitter interface {
	EmitCategoryCreated(category *models.Category, user *models.User)
	EmitCategoryUpdated(category *models.Category, user *models.User)
	EmitCategoryDeleted(categoryID uint, categoryName string, user *models.User)
}

// NewCategoryService creates a new category service
func NewCategoryService(categoryRepo repository.CategoryRepository, eventEmitter CategoryEventEmitter) CategoryService {
	return &categoryService{
		categoryRepo: categoryRepo,
		eventEmitter: eventEmitter,
	}
}

// CreateCategory creates a new category with validation
func (s *categoryService) CreateCategory(req *dto.CreateCategoryRequest) (*models.Category, error) {
	// Validate request
	if errors := validation.ValidateStruct(req); errors != nil {
		return nil, fmt.Errorf("validation failed: %v", errors)
	}

	// Convert DTO to model
	category := mapper.CreateCategoryRequestToModel(req)

	// Create the category
	if err := s.categoryRepo.Create(category); err != nil {
		return nil, fmt.Errorf("failed to create category: %w", err)
	}

	// Emit WebSocket event
	if s.eventEmitter != nil {
		s.eventEmitter.EmitCategoryCreated(category, nil) // TODO: Pass user context
	}

	logger.Infof("Category created: %s (ID: %d)", category.Name, category.ID)
	return category, nil
}

// GetCategory retrieves a category by ID
func (s *categoryService) GetCategory(id uint) (*models.Category, error) {
	if id == 0 {
		return nil, fmt.Errorf("invalid category ID")
	}

	category, err := s.categoryRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get category: %w", err)
	}

	return category, nil
}

// GetCategories retrieves all categories
func (s *categoryService) GetCategories() ([]models.Category, error) {
	categories, err := s.categoryRepo.GetAll()
	if err != nil {
		return nil, fmt.Errorf("failed to get categories: %w", err)
	}

	return categories, nil
}

// UpdateCategory updates an existing category with validation
func (s *categoryService) UpdateCategory(id uint, req *dto.UpdateCategoryRequest) (*models.Category, error) {
	if id == 0 {
		return nil, fmt.Errorf("invalid category ID")
	}

	// Validate request
	if errors := validation.ValidateStruct(req); errors != nil {
		return nil, fmt.Errorf("validation failed: %v", errors)
	}

	// Get existing category
	category, err := s.categoryRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get category: %w", err)
	}

	// Apply updates
	mapper.UpdateCategoryRequestToModel(req, category)

	// Update the category
	if err := s.categoryRepo.Update(category); err != nil {
		return nil, fmt.Errorf("failed to update category: %w", err)
	}

	// Emit WebSocket event
	if s.eventEmitter != nil {
		s.eventEmitter.EmitCategoryUpdated(category, nil) // TODO: Pass user context
	}

	logger.Infof("Category updated: %s (ID: %d)", category.Name, category.ID)
	return category, nil
}

// DeleteCategory deletes a category with cascade protection
func (s *categoryService) DeleteCategory(id uint) error {
	if id == 0 {
		return fmt.Errorf("invalid category ID")
	}

	// Check if category exists
	category, err := s.categoryRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("failed to get category: %w", err)
	}

	// Check if category has associated products
	hasProducts, err := s.categoryRepo.HasProducts(id)
	if err != nil {
		return fmt.Errorf("failed to check category products: %w", err)
	}

	if hasProducts {
		return fmt.Errorf("cannot delete category '%s': it has associated products", category.Name)
	}

	// Delete the category
	if err := s.categoryRepo.Delete(id); err != nil {
		return fmt.Errorf("failed to delete category: %w", err)
	}

	// Emit WebSocket event
	if s.eventEmitter != nil {
		s.eventEmitter.EmitCategoryDeleted(category.ID, category.Name, nil) // TODO: Pass user context
	}

	logger.Infof("Category deleted: %s (ID: %d)", category.Name, category.ID)
	return nil
}

// SearchCategories searches categories with filters, sorting, and pagination
func (s *categoryService) SearchCategories(params *dto.SearchParams) ([]models.Category, *dto.PaginationMeta, error) {
	categories, meta, err := s.categoryRepo.Search(params)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to search categories: %w", err)
	}

	return categories, meta, nil
}
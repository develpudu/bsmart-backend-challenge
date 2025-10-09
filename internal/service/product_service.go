package service

import (
	"fmt"
	"time"

	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/dto"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/mapper"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/models"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/validation"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/logger"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/repository"
)

// productService implements ProductService interface
type productService struct {
	productRepo        repository.ProductRepository
	categoryRepo       repository.CategoryRepository
	productHistoryRepo repository.ProductHistoryRepository
	eventEmitter       EventEmitter
}

// EventEmitter interface for WebSocket events
type EventEmitter interface {
	EmitProductCreated(product *models.Product, user *models.User)
	EmitProductUpdated(product *models.Product, user *models.User)
	EmitProductDeleted(productID uint, productName string, user *models.User)
}

// NewProductService creates a new product service
func NewProductService(
	productRepo repository.ProductRepository,
	categoryRepo repository.CategoryRepository,
	productHistoryRepo repository.ProductHistoryRepository,
	eventEmitter EventEmitter,
) ProductService {
	return &productService{
		productRepo:        productRepo,
		categoryRepo:       categoryRepo,
		productHistoryRepo: productHistoryRepo,
		eventEmitter:       eventEmitter,
	}
}

// CreateProduct creates a new product with validation and category assignment
func (s *productService) CreateProduct(req *dto.CreateProductRequest) (*models.Product, error) {
	// Validate request
	if errors := validation.ValidateStruct(req); errors != nil {
		return nil, fmt.Errorf("validation failed: %v", errors)
	}

	// Convert DTO to model
	product := mapper.CreateProductRequestToModel(req)

	// Assign categories if provided
	if len(req.CategoryIDs) > 0 {
		categories, err := s.categoryRepo.GetByIDs(req.CategoryIDs)
		if err != nil {
			return nil, fmt.Errorf("failed to get categories: %w", err)
		}

		if len(categories) != len(req.CategoryIDs) {
			return nil, fmt.Errorf("some categories not found")
		}

		product.Categories = categories
	}

	// Create the product
	if err := s.productRepo.Create(product); err != nil {
		return nil, fmt.Errorf("failed to create product: %w", err)
	}

	// Emit WebSocket event
	if s.eventEmitter != nil {
		s.eventEmitter.EmitProductCreated(product, nil) // TODO: Pass user context
	}

	logger.Infof("Product created: %s (ID: %d)", product.Name, product.ID)
	return product, nil
}

// GetProduct retrieves a product by ID
func (s *productService) GetProduct(id uint) (*models.Product, error) {
	if id == 0 {
		return nil, fmt.Errorf("invalid product ID")
	}

	product, err := s.productRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get product: %w", err)
	}

	return product, nil
}

// GetProducts retrieves all products with pagination
func (s *productService) GetProducts(params *dto.PaginationParams) ([]models.Product, *dto.PaginationMeta, error) {
	products, meta, err := s.productRepo.GetAll(params)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get products: %w", err)
	}

	return products, meta, nil
}

// UpdateProduct updates an existing product with validation
func (s *productService) UpdateProduct(id uint, req *dto.UpdateProductRequest) (*models.Product, error) {
	if id == 0 {
		return nil, fmt.Errorf("invalid product ID")
	}

	// Validate request
	if errors := validation.ValidateStruct(req); errors != nil {
		return nil, fmt.Errorf("validation failed: %v", errors)
	}

	// Get existing product
	product, err := s.productRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get product: %w", err)
	}

	// Store original values for history tracking
	originalPrice := product.Price
	originalStock := product.Stock

	// Apply updates
	mapper.UpdateProductRequestToModel(req, product)

	// Update categories if provided
	if req.CategoryIDs != nil {
		if len(req.CategoryIDs) > 0 {
			categories, err := s.categoryRepo.GetByIDs(req.CategoryIDs)
			if err != nil {
				return nil, fmt.Errorf("failed to get categories: %w", err)
			}

			if len(categories) != len(req.CategoryIDs) {
				return nil, fmt.Errorf("some categories not found")
			}

			product.Categories = categories
		} else {
			// Clear all categories
			product.Categories = []models.Category{}
		}
	}

	// Update the product
	if err := s.productRepo.Update(product); err != nil {
		return nil, fmt.Errorf("failed to update product: %w", err)
	}

	// Create history entry if price or stock changed
	if originalPrice != product.Price || originalStock != product.Stock {
		history := &models.ProductHistory{
			ProductID: product.ID,
			Price:     originalPrice,
			Stock:     originalStock,
			ChangedAt: time.Now().UTC(),
		}

		if err := s.productHistoryRepo.Create(history); err != nil {
			logger.Warnf("Failed to create product history: %v", err)
			// Don't fail the update for history creation failure
		}
	}

	// Emit WebSocket event
	if s.eventEmitter != nil {
		s.eventEmitter.EmitProductUpdated(product, nil) // TODO: Pass user context
	}

	logger.Infof("Product updated: %s (ID: %d)", product.Name, product.ID)
	return product, nil
}

// DeleteProduct soft deletes a product
func (s *productService) DeleteProduct(id uint) error {
	if id == 0 {
		return fmt.Errorf("invalid product ID")
	}

	// Check if product exists
	product, err := s.productRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("failed to get product: %w", err)
	}

	// Delete the product
	if err := s.productRepo.Delete(id); err != nil {
		return fmt.Errorf("failed to delete product: %w", err)
	}

	// Emit WebSocket event
	if s.eventEmitter != nil {
		s.eventEmitter.EmitProductDeleted(product.ID, product.Name, nil) // TODO: Pass user context
	}

	logger.Infof("Product deleted: %s (ID: %d)", product.Name, product.ID)
	return nil
}

// GetProductHistory retrieves product history within a date range
func (s *productService) GetProductHistory(id uint, start, end time.Time) ([]models.ProductHistory, error) {
	if id == 0 {
		return nil, fmt.Errorf("invalid product ID")
	}

	// Check if product exists
	_, err := s.productRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get product: %w", err)
	}

	// Get history
	history, err := s.productRepo.GetHistory(id, start, end)
	if err != nil {
		return nil, fmt.Errorf("failed to get product history: %w", err)
	}

	return history, nil
}

// SearchProducts searches products with filters, sorting, and pagination
func (s *productService) SearchProducts(params *dto.SearchParams) ([]models.Product, *dto.PaginationMeta, error) {
	products, meta, err := s.productRepo.Search(params)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to search products: %w", err)
	}

	return products, meta, nil
}
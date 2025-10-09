package repository

import (
	"fmt"
	"time"

	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/models"

	"gorm.io/gorm"
)

// productHistoryRepository implements ProductHistoryRepository interface
type productHistoryRepository struct {
	db *gorm.DB
}

// NewProductHistoryRepository creates a new product history repository
func NewProductHistoryRepository(db *gorm.DB) ProductHistoryRepository {
	return &productHistoryRepository{db: db}
}

// Create creates a new product history entry
func (r *productHistoryRepository) Create(history *models.ProductHistory) error {
	if err := r.db.Create(history).Error; err != nil {
		return fmt.Errorf("failed to create product history: %w", err)
	}
	return nil
}

// GetByProductID retrieves all history entries for a product
func (r *productHistoryRepository) GetByProductID(productID uint) ([]models.ProductHistory, error) {
	var history []models.ProductHistory
	
	if err := r.db.Where("product_id = ?", productID).
		Order("changed_at DESC").
		Find(&history).Error; err != nil {
		return nil, fmt.Errorf("failed to get product history: %w", err)
	}
	
	return history, nil
}

// GetByProductIDAndDateRange retrieves history entries for a product within a date range
func (r *productHistoryRepository) GetByProductIDAndDateRange(productID uint, start, end time.Time) ([]models.ProductHistory, error) {
	var history []models.ProductHistory
	
	query := r.db.Where("product_id = ?", productID)
	
	if !start.IsZero() {
		query = query.Where("changed_at >= ?", start)
	}
	if !end.IsZero() {
		query = query.Where("changed_at <= ?", end)
	}
	
	if err := query.Order("changed_at DESC").Find(&history).Error; err != nil {
		return nil, fmt.Errorf("failed to get product history by date range: %w", err)
	}
	
	return history, nil
}

// GetLatestByProductID retrieves the most recent history entry for a product
func (r *productHistoryRepository) GetLatestByProductID(productID uint) (*models.ProductHistory, error) {
	var history models.ProductHistory
	
	if err := r.db.Where("product_id = ?", productID).
		Order("changed_at DESC").
		First(&history).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil // No history found, which is valid
		}
		return nil, fmt.Errorf("failed to get latest product history: %w", err)
	}
	
	return &history, nil
}
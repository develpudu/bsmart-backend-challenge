package repository

import (
	"time"

	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/dto"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/models"
)

// ProductRepository defines the interface for product data operations
type ProductRepository interface {
	Create(product *models.Product) error
	GetByID(id uint) (*models.Product, error)
	GetAll(params *dto.PaginationParams) ([]models.Product, *dto.PaginationMeta, error)
	Update(product *models.Product) error
	Delete(id uint) error
	Search(params *dto.SearchParams) ([]models.Product, *dto.PaginationMeta, error)
	GetHistory(productID uint, start, end time.Time) ([]models.ProductHistory, error)
	GetByIDs(ids []uint) ([]models.Product, error)
}

// CategoryRepository defines the interface for category data operations
type CategoryRepository interface {
	Create(category *models.Category) error
	GetByID(id uint) (*models.Category, error)
	GetAll() ([]models.Category, error)
	Update(category *models.Category) error
	Delete(id uint) error
	Search(params *dto.SearchParams) ([]models.Category, *dto.PaginationMeta, error)
	GetByIDs(ids []uint) ([]models.Category, error)
	HasProducts(categoryID uint) (bool, error)
}

// ProductHistoryRepository defines the interface for product history operations
type ProductHistoryRepository interface {
	Create(history *models.ProductHistory) error
	GetByProductID(productID uint) ([]models.ProductHistory, error)
	GetByProductIDAndDateRange(productID uint, start, end time.Time) ([]models.ProductHistory, error)
	GetLatestByProductID(productID uint) (*models.ProductHistory, error)
}

// UserRepository defines the interface for user data operations
type UserRepository interface {
	Create(user *models.User) error
	GetByID(id uint) (*models.User, error)
	GetByUsername(username string) (*models.User, error)
	GetByEmail(email string) (*models.User, error)
	Update(user *models.User) error
	Delete(id uint) error
	ExistsByUsername(username string) (bool, error)
	ExistsByEmail(email string) (bool, error)
}
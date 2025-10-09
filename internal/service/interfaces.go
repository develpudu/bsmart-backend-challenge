package service

import (
	"time"

	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/dto"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/models"
)

// ProductService defines the interface for product business logic
type ProductService interface {
	CreateProduct(req *dto.CreateProductRequest) (*models.Product, error)
	GetProduct(id uint) (*models.Product, error)
	GetProducts(params *dto.PaginationParams) ([]models.Product, *dto.PaginationMeta, error)
	UpdateProduct(id uint, req *dto.UpdateProductRequest) (*models.Product, error)
	DeleteProduct(id uint) error
	GetProductHistory(id uint, start, end time.Time) ([]models.ProductHistory, error)
	SearchProducts(params *dto.SearchParams) ([]models.Product, *dto.PaginationMeta, error)
}

// CategoryService defines the interface for category business logic
type CategoryService interface {
	CreateCategory(req *dto.CreateCategoryRequest) (*models.Category, error)
	GetCategory(id uint) (*models.Category, error)
	GetCategories() ([]models.Category, error)
	UpdateCategory(id uint, req *dto.UpdateCategoryRequest) (*models.Category, error)
	DeleteCategory(id uint) error
	SearchCategories(params *dto.SearchParams) ([]models.Category, *dto.PaginationMeta, error)
}

// AuthService defines the interface for authentication business logic
type AuthService interface {
	Register(req *dto.RegisterRequest) (*models.User, error)
	Login(req *dto.LoginRequest) (string, *models.User, error)
	ValidateToken(token string) (*models.User, error)
	RefreshToken(token string) (string, error)
}
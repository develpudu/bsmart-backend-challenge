package service

import (
	"bsmart-backend-challenge/internal/config"
	"bsmart-backend-challenge/internal/repository"
)

// Services holds all service instances
type Services struct {
	Product  ProductService
	Category CategoryService
	Auth     AuthService
}

// NewServices creates all service instances
func NewServices(repos *repository.Repositories, cfg *config.Config) *Services {
	return &Services{
		Product:  NewProductService(repos.Product, repos.Category, repos.ProductHistory),
		Category: NewCategoryService(repos.Category),
		Auth:     NewAuthService(repos.User, &cfg.JWT),
	}
}
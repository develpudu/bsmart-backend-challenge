package service

import (
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/config"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/repository"
)

// Services holds all service instances
type Services struct {
	Product  ProductService
	Category CategoryService
	Auth     AuthService
}

// NewServices creates all service instances
func NewServices(repos *repository.Repositories, cfg *config.Config, eventEmitter interface{}) *Services {
	// Type assert the event emitter to the required interfaces
	var productEmitter EventEmitter
	var categoryEmitter CategoryEventEmitter
	
	if emitter, ok := eventEmitter.(EventEmitter); ok {
		productEmitter = emitter
	}
	
	if emitter, ok := eventEmitter.(CategoryEventEmitter); ok {
		categoryEmitter = emitter
	}

	return &Services{
		Product:  NewProductService(repos.Product, repos.Category, repos.ProductHistory, productEmitter),
		Category: NewCategoryService(repos.Category, categoryEmitter),
		Auth:     NewAuthService(repos.User, &cfg.JWT),
	}
}
package repository

import "gorm.io/gorm"

// Repositories holds all repository instances
type Repositories struct {
	Product        ProductRepository
	Category       CategoryRepository
	ProductHistory ProductHistoryRepository
	User           UserRepository
}

// NewRepositories creates all repository instances
func NewRepositories(db *gorm.DB) *Repositories {
	return &Repositories{
		Product:        NewProductRepository(db),
		Category:       NewCategoryRepository(db),
		ProductHistory: NewProductHistoryRepository(db),
		User:           NewUserRepository(db),
	}
}
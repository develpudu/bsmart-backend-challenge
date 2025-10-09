package dto

import "time"

// CreateProductRequest represents the request to create a new product
type CreateProductRequest struct {
	Name        string  `json:"name" binding:"required,min=1,max=255"`
	Description string  `json:"description"`
	Price       float64 `json:"price" binding:"required,min=0"`
	Stock       int     `json:"stock" binding:"required,min=0"`
	CategoryIDs []uint  `json:"category_ids"`
}

// UpdateProductRequest represents the request to update a product
type UpdateProductRequest struct {
	Name        *string  `json:"name,omitempty" binding:"omitempty,min=1,max=255"`
	Description *string  `json:"description,omitempty"`
	Price       *float64 `json:"price,omitempty" binding:"omitempty,min=0"`
	Stock       *int     `json:"stock,omitempty" binding:"omitempty,min=0"`
	CategoryIDs []uint   `json:"category_ids,omitempty"`
}

// ProductResponse represents the response for product operations
type ProductResponse struct {
	ID          uint                `json:"id"`
	Name        string              `json:"name"`
	Description string              `json:"description"`
	Price       float64             `json:"price"`
	Stock       int                 `json:"stock"`
	Categories  []CategoryResponse  `json:"categories"`
	CreatedAt   time.Time           `json:"created_at"`
	UpdatedAt   time.Time           `json:"updated_at"`
}

// ProductHistoryResponse represents the response for product history
type ProductHistoryResponse struct {
	ID        uint      `json:"id"`
	ProductID uint      `json:"product_id"`
	Price     float64   `json:"price"`
	Stock     int       `json:"stock"`
	ChangedAt time.Time `json:"changed_at"`
}
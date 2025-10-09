// Package docs BSmart Backend Challenge API
//
// This is the API documentation for the BSmart Backend Challenge.
// It provides a comprehensive RESTful API for managing products and categories
// with real-time WebSocket notifications.
//
// Terms Of Service: http://swagger.io/terms/
//
// Schemes: http, https
// Host: localhost:8080
// BasePath: /api/v1
// Version: 1.0.0
// License: MIT http://opensource.org/licenses/MIT
// Contact: BSmart Team <team@bsmart.com>
//
// Consumes:
// - application/json
//
// Produces:
// - application/json
//
// Security:
// - BearerAuth: []
//
// SecurityDefinitions:
// BearerAuth:
//   type: apiKey
//   name: Authorization
//   in: header
//   description: JWT token for authentication. Format: "Bearer {token}"
//
// swagger:meta
package docs

// swagger:response ErrorResponse
type ErrorResponseWrapper struct {
	// Error response
	// in: body
	Body struct {
		Error   string            `json:"error" example:"validation_error"`
		Message string            `json:"message" example:"Invalid request data"`
		Details map[string]string `json:"details,omitempty"`
	}
}

// swagger:response ProductResponse
type ProductResponseWrapper struct {
	// Product response
	// in: body
	Body struct {
		ID          uint                    `json:"id" example:"1"`
		Name        string                  `json:"name" example:"iPhone 15 Pro"`
		Description string                  `json:"description" example:"Latest Apple smartphone"`
		Price       float64                 `json:"price" example:"999.99"`
		Stock       int                     `json:"stock" example:"50"`
		Categories  []CategoryResponseItem  `json:"categories"`
		CreatedAt   string                  `json:"created_at" example:"2024-01-01T00:00:00Z"`
		UpdatedAt   string                  `json:"updated_at" example:"2024-01-01T00:00:00Z"`
	}
}

// swagger:response CategoryResponse
type CategoryResponseWrapper struct {
	// Category response
	// in: body
	Body struct {
		ID          uint   `json:"id" example:"1"`
		Name        string `json:"name" example:"Electronics"`
		Description string `json:"description" example:"Electronic devices and gadgets"`
		CreatedAt   string `json:"created_at" example:"2024-01-01T00:00:00Z"`
		UpdatedAt   string `json:"updated_at" example:"2024-01-01T00:00:00Z"`
	}
}

type CategoryResponseItem struct {
	ID          uint   `json:"id" example:"1"`
	Name        string `json:"name" example:"Electronics"`
	Description string `json:"description" example:"Electronic devices and gadgets"`
	CreatedAt   string `json:"created_at" example:"2024-01-01T00:00:00Z"`
	UpdatedAt   string `json:"updated_at" example:"2024-01-01T00:00:00Z"`
}

// swagger:response PaginatedProductResponse
type PaginatedProductResponseWrapper struct {
	// Paginated product response
	// in: body
	Body struct {
		Data       []ProductResponseItem `json:"data"`
		Pagination PaginationMeta        `json:"pagination"`
	}
}

type ProductResponseItem struct {
	ID          uint                   `json:"id" example:"1"`
	Name        string                 `json:"name" example:"iPhone 15 Pro"`
	Description string                 `json:"description" example:"Latest Apple smartphone"`
	Price       float64                `json:"price" example:"999.99"`
	Stock       int                    `json:"stock" example:"50"`
	Categories  []CategoryResponseItem `json:"categories"`
	CreatedAt   string                 `json:"created_at" example:"2024-01-01T00:00:00Z"`
	UpdatedAt   string                 `json:"updated_at" example:"2024-01-01T00:00:00Z"`
}

type PaginationMeta struct {
	Page       int   `json:"page" example:"1"`
	PageSize   int   `json:"page_size" example:"20"`
	Total      int64 `json:"total" example:"100"`
	TotalPages int   `json:"total_pages" example:"5"`
}

// swagger:response UserResponse
type UserResponseWrapper struct {
	// User response
	// in: body
	Body struct {
		ID        uint   `json:"id" example:"1"`
		Username  string `json:"username" example:"admin"`
		Email     string `json:"email" example:"admin@bsmart.com"`
		Role      string `json:"role" example:"admin"`
		CreatedAt string `json:"created_at" example:"2024-01-01T00:00:00Z"`
		UpdatedAt string `json:"updated_at" example:"2024-01-01T00:00:00Z"`
	}
}

// swagger:response LoginResponse
type LoginResponseWrapper struct {
	// Login response
	// in: body
	Body struct {
		Token string `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
		User  struct {
			ID        uint   `json:"id" example:"1"`
			Username  string `json:"username" example:"admin"`
			Email     string `json:"email" example:"admin@bsmart.com"`
			Role      string `json:"role" example:"admin"`
			CreatedAt string `json:"created_at" example:"2024-01-01T00:00:00Z"`
			UpdatedAt string `json:"updated_at" example:"2024-01-01T00:00:00Z"`
		} `json:"user"`
	}
}
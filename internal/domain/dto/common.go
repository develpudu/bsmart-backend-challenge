package dto

// PaginationParams represents pagination parameters for API requests
type PaginationParams struct {
	Page     int `form:"page" binding:"omitempty,min=1" json:"page"`
	PageSize int `form:"page_size" binding:"omitempty,min=1,max=100" json:"page_size"`
}

// PaginationMeta represents pagination metadata for API responses
type PaginationMeta struct {
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

// SearchParams represents search parameters for API requests
type SearchParams struct {
	Query      string  `form:"q" json:"query"`
	MinPrice   float64 `form:"min_price" binding:"omitempty,min=0" json:"min_price"`
	MaxPrice   float64 `form:"max_price" binding:"omitempty,min=0" json:"max_price"`
	CategoryID uint    `form:"category_id" binding:"omitempty,min=1" json:"category_id"`
	SortBy     string  `form:"sort_by" binding:"omitempty,oneof=name price stock created_at" json:"sort_by"`
	SortOrder  string  `form:"sort_order" binding:"omitempty,oneof=asc desc" json:"sort_order"`
	PaginationParams
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string            `json:"error"`
	Message string            `json:"message"`
	Details map[string]string `json:"details,omitempty"`
}

// SuccessResponse represents a generic success response
type SuccessResponse struct {
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// PaginatedResponse represents a paginated response
type PaginatedResponse struct {
	Data       interface{}     `json:"data"`
	Pagination *PaginationMeta `json:"pagination"`
}
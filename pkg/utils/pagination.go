package utils

import (
	"math"

	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/dto"
)

// DefaultPageSize is the default page size for pagination
const DefaultPageSize = 20

// MaxPageSize is the maximum allowed page size
const MaxPageSize = 100

// NormalizePaginationParams normalizes pagination parameters with defaults
func NormalizePaginationParams(params *dto.PaginationParams) *dto.PaginationParams {
	if params == nil {
		params = &dto.PaginationParams{}
	}

	if params.Page <= 0 {
		params.Page = 1
	}

	if params.PageSize <= 0 {
		params.PageSize = DefaultPageSize
	} else if params.PageSize > MaxPageSize {
		params.PageSize = MaxPageSize
	}

	return params
}

// CalculateOffset calculates the offset for database queries
func CalculateOffset(page, pageSize int) int {
	return (page - 1) * pageSize
}

// CreatePaginationMeta creates pagination metadata
func CreatePaginationMeta(page, pageSize int, total int64) *dto.PaginationMeta {
	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))
	
	return &dto.PaginationMeta{
		Page:       page,
		PageSize:   pageSize,
		Total:      total,
		TotalPages: totalPages,
	}
}

// NormalizeSearchParams normalizes search parameters with defaults
func NormalizeSearchParams(params *dto.SearchParams) *dto.SearchParams {
	if params == nil {
		params = &dto.SearchParams{}
	}

	// Normalize pagination
	params.PaginationParams = *NormalizePaginationParams(&params.PaginationParams)

	// Set default sort order
	if params.SortOrder == "" {
		params.SortOrder = "asc"
	}

	// Set default sort field
	if params.SortBy == "" {
		params.SortBy = "name"
	}

	return params
}
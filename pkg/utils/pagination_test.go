package utils

import (
	"testing"

	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/dto"
)

func TestNormalizePaginationParams(t *testing.T) {
	tests := []struct {
		name     string
		input    *dto.PaginationParams
		expected *dto.PaginationParams
	}{
		{
			name:  "nil input",
			input: nil,
			expected: &dto.PaginationParams{
				Page:     1,
				PageSize: DefaultPageSize,
			},
		},
		{
			name: "zero values",
			input: &dto.PaginationParams{
				Page:     0,
				PageSize: 0,
			},
			expected: &dto.PaginationParams{
				Page:     1,
				PageSize: DefaultPageSize,
			},
		},
		{
			name: "valid values",
			input: &dto.PaginationParams{
				Page:     2,
				PageSize: 10,
			},
			expected: &dto.PaginationParams{
				Page:     2,
				PageSize: 10,
			},
		},
		{
			name: "page size too large",
			input: &dto.PaginationParams{
				Page:     1,
				PageSize: 200,
			},
			expected: &dto.PaginationParams{
				Page:     1,
				PageSize: MaxPageSize,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := NormalizePaginationParams(tt.input)
			if result.Page != tt.expected.Page {
				t.Errorf("Expected page %d, got %d", tt.expected.Page, result.Page)
			}
			if result.PageSize != tt.expected.PageSize {
				t.Errorf("Expected page size %d, got %d", tt.expected.PageSize, result.PageSize)
			}
		})
	}
}

func TestCalculateOffset(t *testing.T) {
	tests := []struct {
		name     string
		page     int
		pageSize int
		expected int
	}{
		{"first page", 1, 10, 0},
		{"second page", 2, 10, 10},
		{"third page", 3, 20, 40},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CalculateOffset(tt.page, tt.pageSize)
			if result != tt.expected {
				t.Errorf("Expected offset %d, got %d", tt.expected, result)
			}
		})
	}
}

func TestCreatePaginationMeta(t *testing.T) {
	meta := CreatePaginationMeta(2, 10, 25)
	
	if meta.Page != 2 {
		t.Errorf("Expected page 2, got %d", meta.Page)
	}
	if meta.PageSize != 10 {
		t.Errorf("Expected page size 10, got %d", meta.PageSize)
	}
	if meta.Total != 25 {
		t.Errorf("Expected total 25, got %d", meta.Total)
	}
	if meta.TotalPages != 3 {
		t.Errorf("Expected total pages 3, got %d", meta.TotalPages)
	}
}
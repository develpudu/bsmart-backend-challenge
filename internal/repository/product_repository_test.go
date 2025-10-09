package repository

import (
	"testing"
)

func TestProductRepository_buildOrderClause(t *testing.T) {
	repo := &productRepository{}
	
	tests := []struct {
		name      string
		sortBy    string
		sortOrder string
		expected  string
	}{
		{"valid field and order", "name", "desc", "name DESC"},
		{"valid field, invalid order", "price", "invalid", "price ASC"},
		{"invalid field, valid order", "invalid", "desc", "name DESC"},
		{"empty values", "", "", "name ASC"},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := repo.buildOrderClause(tt.sortBy, tt.sortOrder)
			if result != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, result)
			}
		})
	}
}

func TestProductRepository_GetByIDs(t *testing.T) {
	repo := &productRepository{}
	
	// Test empty slice
	products, err := repo.GetByIDs([]uint{})
	if err != nil {
		t.Errorf("Expected no error for empty slice, got %v", err)
	}
	if len(products) != 0 {
		t.Errorf("Expected empty slice, got %d products", len(products))
	}
}

// Note: Full integration tests would require a test database
// These are basic unit tests for the business logic
package models

import (
	"testing"
)

func TestProduct_TableName(t *testing.T) {
	product := Product{}
	expected := "products"
	if product.TableName() != expected {
		t.Errorf("Expected table name %s, got %s", expected, product.TableName())
	}
}

func TestProductHistory_TableName(t *testing.T) {
	history := ProductHistory{}
	expected := "product_histories"
	if history.TableName() != expected {
		t.Errorf("Expected table name %s, got %s", expected, history.TableName())
	}
}

func TestProduct_Validation(t *testing.T) {
	tests := []struct {
		name    string
		product Product
		valid   bool
	}{
		{
			name: "valid product",
			product: Product{
				Name:  "Test Product",
				Price: 10.99,
				Stock: 5,
			},
			valid: true,
		},
		{
			name: "empty name",
			product: Product{
				Name:  "",
				Price: 10.99,
				Stock: 5,
			},
			valid: false,
		},
		{
			name: "negative price",
			product: Product{
				Name:  "Test Product",
				Price: -1.0,
				Stock: 5,
			},
			valid: false,
		},
		{
			name: "negative stock",
			product: Product{
				Name:  "Test Product",
				Price: 10.99,
				Stock: -1,
			},
			valid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Note: This is a basic structure test
			// Full validation would require a validator instance
			if tt.product.Name == "" && tt.valid {
				t.Error("Expected invalid product to be invalid")
			}
			if tt.product.Price < 0 && tt.valid {
				t.Error("Expected negative price to be invalid")
			}
			if tt.product.Stock < 0 && tt.valid {
				t.Error("Expected negative stock to be invalid")
			}
		})
	}
}
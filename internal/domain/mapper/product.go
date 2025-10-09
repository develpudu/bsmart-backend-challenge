package mapper

import (
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/dto"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/models"
)

// ProductToResponse converts a Product model to ProductResponse DTO
func ProductToResponse(product *models.Product) *dto.ProductResponse {
	if product == nil {
		return nil
	}

	response := &dto.ProductResponse{
		ID:          product.ID,
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price,
		Stock:       product.Stock,
		CreatedAt:   product.CreatedAt,
		UpdatedAt:   product.UpdatedAt,
	}

	// Convert categories
	if len(product.Categories) > 0 {
		response.Categories = make([]dto.CategoryResponse, len(product.Categories))
		for i, category := range product.Categories {
			response.Categories[i] = *CategoryToResponse(&category)
		}
	}

	return response
}

// ProductsToResponse converts a slice of Product models to ProductResponse DTOs
func ProductsToResponse(products []models.Product) []dto.ProductResponse {
	if len(products) == 0 {
		return []dto.ProductResponse{}
	}

	responses := make([]dto.ProductResponse, len(products))
	for i, product := range products {
		responses[i] = *ProductToResponse(&product)
	}

	return responses
}

// CreateProductRequestToModel converts CreateProductRequest DTO to Product model
func CreateProductRequestToModel(req *dto.CreateProductRequest) *models.Product {
	if req == nil {
		return nil
	}

	return &models.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
	}
}

// UpdateProductRequestToModel applies UpdateProductRequest DTO to existing Product model
func UpdateProductRequestToModel(req *dto.UpdateProductRequest, product *models.Product) {
	if req == nil || product == nil {
		return
	}

	if req.Name != nil {
		product.Name = *req.Name
	}
	if req.Description != nil {
		product.Description = *req.Description
	}
	if req.Price != nil {
		product.Price = *req.Price
	}
	if req.Stock != nil {
		product.Stock = *req.Stock
	}
}

// ProductHistoryToResponse converts ProductHistory model to ProductHistoryResponse DTO
func ProductHistoryToResponse(history *models.ProductHistory) *dto.ProductHistoryResponse {
	if history == nil {
		return nil
	}

	return &dto.ProductHistoryResponse{
		ID:        history.ID,
		ProductID: history.ProductID,
		Price:     history.Price,
		Stock:     history.Stock,
		ChangedAt: history.ChangedAt,
	}
}

// ProductHistoriesToResponse converts a slice of ProductHistory models to ProductHistoryResponse DTOs
func ProductHistoriesToResponse(histories []models.ProductHistory) []dto.ProductHistoryResponse {
	if len(histories) == 0 {
		return []dto.ProductHistoryResponse{}
	}

	responses := make([]dto.ProductHistoryResponse, len(histories))
	for i, history := range histories {
		responses[i] = *ProductHistoryToResponse(&history)
	}

	return responses
}
package mapper

import (
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/dto"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/models"
)

// CategoryToResponse converts a Category model to CategoryResponse DTO
func CategoryToResponse(category *models.Category) *dto.CategoryResponse {
	if category == nil {
		return nil
	}

	return &dto.CategoryResponse{
		ID:          category.ID,
		Name:        category.Name,
		Description: category.Description,
		CreatedAt:   category.CreatedAt,
		UpdatedAt:   category.UpdatedAt,
	}
}

// CategoriesToResponse converts a slice of Category models to CategoryResponse DTOs
func CategoriesToResponse(categories []models.Category) []dto.CategoryResponse {
	if len(categories) == 0 {
		return []dto.CategoryResponse{}
	}

	responses := make([]dto.CategoryResponse, len(categories))
	for i, category := range categories {
		responses[i] = *CategoryToResponse(&category)
	}

	return responses
}

// CreateCategoryRequestToModel converts CreateCategoryRequest DTO to Category model
func CreateCategoryRequestToModel(req *dto.CreateCategoryRequest) *models.Category {
	if req == nil {
		return nil
	}

	return &models.Category{
		Name:        req.Name,
		Description: req.Description,
	}
}

// UpdateCategoryRequestToModel applies UpdateCategoryRequest DTO to existing Category model
func UpdateCategoryRequestToModel(req *dto.UpdateCategoryRequest, category *models.Category) {
	if req == nil || category == nil {
		return
	}

	if req.Name != nil {
		category.Name = *req.Name
	}
	if req.Description != nil {
		category.Description = *req.Description
	}
}
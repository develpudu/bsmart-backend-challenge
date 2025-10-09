package mapper

import (
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/dto"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/models"
)

// UserToResponse converts a User model to UserResponse DTO
func UserToResponse(user *models.User) *dto.UserResponse {
	if user == nil {
		return nil
	}

	return &dto.UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		Role:      user.Role,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}

// RegisterRequestToModel converts RegisterRequest DTO to User model
func RegisterRequestToModel(req *dto.RegisterRequest) *models.User {
	if req == nil {
		return nil
	}

	role := models.RoleClient // Default role
	if req.Role != "" {
		role = req.Role
	}

	return &models.User{
		Username: req.Username,
		Email:    req.Email,
		Password: req.Password,
		Role:     role,
	}
}
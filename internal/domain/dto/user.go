package dto

import (
	"time"

	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/models"
)

// RegisterRequest represents the request to register a new user
type RegisterRequest struct {
	Username string           `json:"username" binding:"required,min=3,max=50"`
	Email    string           `json:"email" binding:"required,email,max=100"`
	Password string           `json:"password" binding:"required,min=6"`
	Role     models.UserRole  `json:"role,omitempty" binding:"omitempty,oneof=admin client"`
}

// LoginRequest represents the request to login
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// UserResponse represents the response for user operations
type UserResponse struct {
	ID        uint             `json:"id"`
	Username  string           `json:"username"`
	Email     string           `json:"email"`
	Role      models.UserRole  `json:"role"`
	CreatedAt time.Time        `json:"created_at"`
	UpdatedAt time.Time        `json:"updated_at"`
}

// LoginResponse represents the response for login operations
type LoginResponse struct {
	Token string       `json:"token"`
	User  UserResponse `json:"user"`
}
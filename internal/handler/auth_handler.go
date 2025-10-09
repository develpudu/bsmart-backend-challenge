package handler

import (
	"net/http"

	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/dto"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/mapper"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/middleware"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/service"

	"github.com/gin-gonic/gin"
)

// AuthHandler handles authentication-related HTTP requests
type AuthHandler struct {
	authService service.AuthService
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(authService service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

// Register creates a new user account
// @Summary Register a new user
// @Description Create a new user account with the provided information
// @Tags auth
// @Accept json
// @Produce json
// @Param user body dto.RegisterRequest true "User registration information"
// @Success 201 {object} dto.UserResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 409 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "validation_error",
			Message: "Invalid request data",
			Details: map[string]string{"json": err.Error()},
		})
		return
	}

	user, err := h.authService.Register(&req)
	if err != nil {
		// Check for specific error types
		if err.Error() == "username already exists" || err.Error() == "email already exists" {
			c.JSON(http.StatusConflict, dto.ErrorResponse{
				Error:   "conflict",
				Message: err.Error(),
			})
		} else {
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{
				Error:   "registration_failed",
				Message: err.Error(),
			})
		}
		return
	}

	response := mapper.UserToResponse(user)
	c.JSON(http.StatusCreated, response)
}

// Login authenticates a user and returns a JWT token
// @Summary Login user
// @Description Authenticate user and return JWT token
// @Tags auth
// @Accept json
// @Produce json
// @Param credentials body dto.LoginRequest true "User login credentials"
// @Success 200 {object} dto.LoginResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "validation_error",
			Message: "Invalid request data",
			Details: map[string]string{"json": err.Error()},
		})
		return
	}

	token, user, err := h.authService.Login(&req)
	if err != nil {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error:   "authentication_failed",
			Message: err.Error(),
		})
		return
	}

	response := dto.LoginResponse{
		Token: token,
		User:  *mapper.UserToResponse(user),
	}
	c.JSON(http.StatusOK, response)
}

// RefreshToken generates a new JWT token
// @Summary Refresh JWT token
// @Description Generate a new JWT token using the current valid token
// @Tags auth
// @Produce json
// @Success 200 {object} map[string]string
// @Failure 401 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Security BearerAuth
// @Router /api/v1/auth/refresh [post]
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	// Get current token from Authorization header
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error:   "unauthorized",
			Message: "Authorization header is required",
		})
		return
	}

	// Extract token (remove "Bearer " prefix)
	token := authHeader[7:] // Skip "Bearer "
	if token == "" {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error:   "unauthorized",
			Message: "Token is required",
		})
		return
	}

	newToken, err := h.authService.RefreshToken(token)
	if err != nil {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error:   "refresh_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": newToken,
	})
}

// GetProfile returns the current user's profile
// @Summary Get user profile
// @Description Get the profile information of the currently authenticated user
// @Tags auth
// @Produce json
// @Success 200 {object} dto.UserResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Security BearerAuth
// @Router /api/v1/auth/profile [get]
func (h *AuthHandler) GetProfile(c *gin.Context) {
	user, exists := middleware.GetUserFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error:   "unauthorized",
			Message: "User not found in context",
		})
		return
	}

	response := mapper.UserToResponse(user)
	c.JSON(http.StatusOK, response)
}

// ValidateToken validates the current JWT token
// @Summary Validate JWT token
// @Description Validate the current JWT token and return user information
// @Tags auth
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} dto.ErrorResponse
// @Security BearerAuth
// @Router /api/v1/auth/validate [get]
func (h *AuthHandler) ValidateToken(c *gin.Context) {
	user, exists := middleware.GetUserFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error:   "unauthorized",
			Message: "Invalid token",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"valid": true,
		"user":  mapper.UserToResponse(user),
	})
}

// Logout logs out the current user (client-side token removal)
// @Summary Logout user
// @Description Logout the current user (note: JWT tokens are stateless, so this is mainly for client-side cleanup)
// @Tags auth
// @Produce json
// @Success 200 {object} map[string]string
// @Security BearerAuth
// @Router /api/v1/auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	// Since JWT tokens are stateless, we can't invalidate them server-side
	// This endpoint is mainly for consistency and client-side cleanup
	c.JSON(http.StatusOK, gin.H{
		"message": "Logged out successfully",
	})
}

// RegisterAuthRoutes registers all authentication routes
func (h *AuthHandler) RegisterRoutes(router *gin.RouterGroup, authService service.AuthService) {
	auth := router.Group("/auth")
	{
		// Public routes
		auth.POST("/register", h.Register)
		auth.POST("/login", h.Login)

		// Protected routes (require authentication)
		protected := auth.Group("")
		protected.Use(middleware.AuthMiddleware(authService))
		{
			protected.POST("/refresh", h.RefreshToken)
			protected.GET("/profile", h.GetProfile)
			protected.GET("/validate", h.ValidateToken)
			protected.POST("/logout", h.Logout)
		}
	}
}
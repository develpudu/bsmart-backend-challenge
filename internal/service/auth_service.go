package service

import (
	"fmt"
	"time"

	"github.com/develpudu/bsmart-backend-challenge/develop/internal/config"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/dto"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/mapper"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/models"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/validation"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/logger"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/repository"

	"github.com/golang-jwt/jwt/v5"
)

// Claims represents JWT claims
type Claims struct {
	UserID   uint             `json:"user_id"`
	Username string           `json:"username"`
	Role     models.UserRole  `json:"role"`
	jwt.RegisteredClaims
}

// authService implements AuthService interface
type authService struct {
	userRepo  repository.UserRepository
	jwtSecret string
	jwtExpiry time.Duration
}

// NewAuthService creates a new authentication service
func NewAuthService(userRepo repository.UserRepository, cfg *config.JWTConfig) AuthService {
	expiry, err := time.ParseDuration(cfg.Expiration)
	if err != nil {
		expiry = 24 * time.Hour // Default to 24 hours
	}

	return &authService{
		userRepo:  userRepo,
		jwtSecret: cfg.Secret,
		jwtExpiry: expiry,
	}
}

// Register creates a new user account
func (s *authService) Register(req *dto.RegisterRequest) (*models.User, error) {
	// Validate request
	if errors := validation.ValidateStruct(req); errors != nil {
		return nil, fmt.Errorf("validation failed: %v", errors)
	}

	// Check if username already exists
	exists, err := s.userRepo.ExistsByUsername(req.Username)
	if err != nil {
		return nil, fmt.Errorf("failed to check username: %w", err)
	}
	if exists {
		return nil, fmt.Errorf("username '%s' already exists", req.Username)
	}

	// Check if email already exists
	exists, err = s.userRepo.ExistsByEmail(req.Email)
	if err != nil {
		return nil, fmt.Errorf("failed to check email: %w", err)
	}
	if exists {
		return nil, fmt.Errorf("email '%s' already exists", req.Email)
	}

	// Convert DTO to model
	user := mapper.RegisterRequestToModel(req)

	// Create the user (password will be hashed by the model hook)
	if err := s.userRepo.Create(user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	logger.Infof("User registered: %s (%s)", user.Username, user.Role)
	return user, nil
}

// Login authenticates a user and returns a JWT token
func (s *authService) Login(req *dto.LoginRequest) (string, *models.User, error) {
	// Validate request
	if errors := validation.ValidateStruct(req); errors != nil {
		return "", nil, fmt.Errorf("validation failed: %v", errors)
	}

	// Get user by username
	user, err := s.userRepo.GetByUsername(req.Username)
	if err != nil {
		return "", nil, fmt.Errorf("invalid credentials")
	}

	// Check password
	if !user.CheckPassword(req.Password) {
		return "", nil, fmt.Errorf("invalid credentials")
	}

	// Generate JWT token
	token, err := s.generateToken(user)
	if err != nil {
		return "", nil, fmt.Errorf("failed to generate token: %w", err)
	}

	logger.Infof("User logged in: %s", user.Username)
	return token, user, nil
}

// ValidateToken validates a JWT token and returns the user
func (s *authService) ValidateToken(tokenString string) (*models.User, error) {
	// Parse the token
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		// Validate the signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.jwtSecret), nil
	})

	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	// Extract claims
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token claims")
	}

	// Get user from database to ensure it still exists
	user, err := s.userRepo.GetByID(claims.UserID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	return user, nil
}

// RefreshToken generates a new token for an existing valid token
func (s *authService) RefreshToken(tokenString string) (string, error) {
	// Validate the current token
	user, err := s.ValidateToken(tokenString)
	if err != nil {
		return "", fmt.Errorf("invalid token for refresh: %w", err)
	}

	// Generate new token
	newToken, err := s.generateToken(user)
	if err != nil {
		return "", fmt.Errorf("failed to generate new token: %w", err)
	}

	logger.Infof("Token refreshed for user: %s", user.Username)
	return newToken, nil
}

// generateToken creates a JWT token for a user
func (s *authService) generateToken(user *models.User) (string, error) {
	// Create claims
	claims := &Claims{
		UserID:   user.ID,
		Username: user.Username,
		Role:     user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.jwtExpiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "bsmart-backend-challenge",
			Subject:   fmt.Sprintf("user:%d", user.ID),
		},
	}

	// Create token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Sign token
	tokenString, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	return tokenString, nil
}
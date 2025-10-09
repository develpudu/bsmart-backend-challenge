package handler

import (
	"net/http"
	"os"

	"github.com/develpudu/bsmart-backend-challenge/develop/internal/database"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/models"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/logger"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AdminHandler struct {
	db *gorm.DB
}

func NewAdminHandler(db *gorm.DB) *AdminHandler {
	return &AdminHandler{
		db: db,
	}
}

// MigrateDatabase runs database migrations
// This endpoint should only be used for initial deployment and then removed
func (h *AdminHandler) MigrateDatabase(c *gin.Context) {
	// Security check - only allow if ADMIN_SECRET is provided
	adminSecret := c.GetHeader("X-Admin-Secret")
	expectedSecret := os.Getenv("ADMIN_SECRET")
	
	if expectedSecret == "" || adminSecret != expectedSecret {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Unauthorized - Invalid admin secret",
		})
		return
	}

	logger.Info("Running database migrations via API...")

	// Create migrator and run migrations
	migrator := database.NewMigrator(h.db)
	allModels := models.GetAllModels()
	
	err := migrator.AutoMigrate(allModels...)
	if err != nil {
		logger.Errorf("Failed to run migrations: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Migration failed",
			"details": err.Error(),
		})
		return
	}

	// Create indexes for better performance
	err = migrator.CreateIndexes()
	if err != nil {
		logger.Warnf("Failed to create some custom indexes: %v", err)
		// Don't fail for index creation failures
	}

	logger.Info("Database migrations completed successfully via API")

	c.JSON(http.StatusOK, gin.H{
		"message": "Database migrations completed successfully",
		"status":  "success",
	})
}

// SeedDatabase seeds the database with test data
// This endpoint should only be used for initial deployment and then removed
func (h *AdminHandler) SeedDatabase(c *gin.Context) {
	// Security check - only allow if ADMIN_SECRET is provided
	adminSecret := c.GetHeader("X-Admin-Secret")
	expectedSecret := os.Getenv("ADMIN_SECRET")
	
	if expectedSecret == "" || adminSecret != expectedSecret {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Unauthorized - Invalid admin secret",
		})
		return
	}

	logger.Info("Seeding database via API...")

	// TODO: Implement seeding logic here
	// For now, just return success
	logger.Info("Database seeding completed successfully via API")

	c.JSON(http.StatusOK, gin.H{
		"message": "Database seeding completed successfully",
		"status":  "success",
		"note":    "Seeding logic needs to be implemented",
	})
}
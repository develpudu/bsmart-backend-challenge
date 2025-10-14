package handler

import (
	"net/http"
	"os"

	"github.com/develpudu/bsmart-backend-challenge/internal/database"
	"github.com/develpudu/bsmart-backend-challenge/internal/database/seeders"
	"github.com/develpudu/bsmart-backend-challenge/internal/domain/models"
	"github.com/develpudu/bsmart-backend-challenge/internal/logger"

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

// getTableName gets the table name for a model
func (h *AdminHandler) getTableName(model interface{}) string {
	stmt := &gorm.Statement{DB: h.db}
	stmt.Parse(model)
	return stmt.Schema.Table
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
	
	// Check if database is already initialized
	var tableStatus []map[string]interface{}
	for _, model := range allModels {
		tableName := h.getTableName(model)
		exists := h.db.Migrator().HasTable(model)
		var count int64
		if exists {
			h.db.Model(model).Count(&count)
		}
		
		tableStatus = append(tableStatus, map[string]interface{}{
			"table":   tableName,
			"exists":  exists,
			"records": count,
		})
	}
	
	err := migrator.AutoMigrate(allModels...)
	if err != nil {
		logger.Errorf("Failed to run migrations: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":        "Migration failed",
			"details":      err.Error(),
			"table_status": tableStatus,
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
		"message":      "Database migrations completed successfully",
		"status":       "success",
		"table_status": tableStatus,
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

	// Create seeder manager and run all seeders
	seederManager := seeders.NewSeederManager(h.db)
	
	// Check if we should clear existing data first
	clearData := c.Query("clear") == "true"
	if clearData {
		logger.Info("Clearing existing data before seeding...")
		err := seederManager.ClearAll()
		if err != nil {
			logger.Errorf("Failed to clear database: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "Failed to clear database",
				"details": err.Error(),
			})
			return
		}
		logger.Info("Database cleared successfully")
	}

	// Run all seeders
	err := seederManager.SeedAll()
	if err != nil {
		logger.Errorf("Failed to seed database: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Database seeding failed",
			"details": err.Error(),
		})
		return
	}

	logger.Info("Database seeding completed successfully via API")

	c.JSON(http.StatusOK, gin.H{
		"message": "Database seeding completed successfully",
		"status":  "success",
		"seeders": []string{"users", "categories", "products"},
		"note":    "Use ?clear=true to clear existing data before seeding",
	})
}

// DatabaseStatus returns the current status of database tables
// This endpoint helps debug migration issues
func (h *AdminHandler) DatabaseStatus(c *gin.Context) {
	// Security check - only allow if ADMIN_SECRET is provided
	adminSecret := c.GetHeader("X-Admin-Secret")
	expectedSecret := os.Getenv("ADMIN_SECRET")
	
	if expectedSecret == "" || adminSecret != expectedSecret {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Unauthorized - Invalid admin secret",
		})
		return
	}

	logger.Info("Checking database status via API...")

	allModels := models.GetAllModels()
	var tableStatus []map[string]interface{}
	
	for _, model := range allModels {
		tableName := h.getTableName(model)
		exists := h.db.Migrator().HasTable(model)
		var count int64
		var hasData bool
		
		if exists {
			if err := h.db.Model(model).Count(&count).Error; err != nil {
				logger.Warnf("Failed to count records in table %s: %v", tableName, err)
				count = -1 // Indicate error
			} else {
				hasData = count > 0
			}
		}
		
		tableStatus = append(tableStatus, map[string]interface{}{
			"table":    tableName,
			"exists":   exists,
			"records":  count,
			"has_data": hasData,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      "Database status retrieved successfully",
		"status":       "success",
		"table_status": tableStatus,
	})
}
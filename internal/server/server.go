package server

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"bsmart-backend-challenge/internal/config"
	"bsmart-backend-challenge/internal/database"
	"bsmart-backend-challenge/internal/logger"
)

type Server struct {
	config *config.Config
	router *gin.Engine
	db     *database.Database
}

func New(cfg *config.Config) (*Server, error) {
	// Initialize logger
	logger.Init(&cfg.Logger)

	// Set Gin mode
	if cfg.Logger.Level == "debug" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize database
	db, err := database.Initialize(&cfg.Database)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	// Create router
	router := gin.New()
	
	// Add middleware
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	return &Server{
		config: cfg,
		router: router,
		db:     db,
	}, nil
}

func (s *Server) setupRoutes() {
	// Health check endpoint
	s.router.GET("/health", s.healthCheck)
	
	// API v1 routes
	v1 := s.router.Group("/api/v1")
	{
		v1.GET("/health", s.healthCheck)
	}
}

func (s *Server) healthCheck(c *gin.Context) {
	// Check database health
	dbHealth := s.db.CheckHealth()
	
	// Determine overall status
	status := "ok"
	httpStatus := http.StatusOK
	if dbHealth.Status != "healthy" {
		status = "degraded"
		httpStatus = http.StatusServiceUnavailable
	}

	response := gin.H{
		"status":    status,
		"timestamp": time.Now().UTC(),
		"service":   "bsmart-backend-challenge",
		"database":  dbHealth,
	}

	// Include connection stats if database is healthy
	if dbHealth.Status == "healthy" {
		response["database_stats"] = s.db.GetConnectionStats()
	}

	c.JSON(httpStatus, response)
}

func (s *Server) Start() error {
	// Setup routes
	s.setupRoutes()

	// Create HTTP server
	srv := &http.Server{
		Addr:    fmt.Sprintf("%s:%s", s.config.Server.Host, s.config.Server.Port),
		Handler: s.router,
	}

	// Start server in a goroutine
	go func() {
		logger.GetLogger().Infof("Starting server on %s:%s", s.config.Server.Host, s.config.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.GetLogger().Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.GetLogger().Info("Shutting down server...")

	// Give outstanding requests a deadline for completion
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.GetLogger().Fatalf("Server forced to shutdown: %v", err)
	}

	// Close database connection
	if err := s.db.Close(); err != nil {
		logger.GetLogger().Errorf("Failed to close database connection: %v", err)
	}

	logger.GetLogger().Info("Server exited")
	return nil
}
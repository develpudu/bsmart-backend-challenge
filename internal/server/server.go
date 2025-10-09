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
	"github.com/swaggo/files"
	"github.com/swaggo/gin-swagger"
	
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/config"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/database"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/models"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/handler"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/logger"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/middleware"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/repository"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/service"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/websocket"
	_ "github.com/develpudu/bsmart-backend-challenge/develop/docs"
)

type Server struct {
	config   *config.Config
	router   *gin.Engine
	db       *database.Database
	hub      *websocket.Hub
	handlers *handler.Handlers
	services *service.Services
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

	// Initialize database with migrations
	db, err := database.InitializeWithMigrations(&cfg.Database, models.GetAllModels()...)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	// Create WebSocket hub
	hub := websocket.NewHub()

	// Initialize repositories
	repos := repository.NewRepositories(db.GetDB())

	// Create event emitter
	eventEmitter := websocket.NewEventEmitter(hub)

	// Initialize services
	services := service.NewServices(repos, cfg, eventEmitter)

	// Initialize handlers
	handlers := handler.NewHandlers(services, hub, db.GetDB())

	// Create router
	router := gin.New()

	// Create server instance
	server := &Server{
		config:   cfg,
		router:   router,
		db:       db,
		hub:      hub,
		handlers: handlers,
	}

	// Store services for route setup
	server.services = services

	// Setup middleware and routes
	server.setupMiddleware()
	server.setupRoutes()

	return server, nil
}

func (s *Server) setupMiddleware() {
	// Recovery middleware (must be first)
	s.router.Use(middleware.PanicRecoveryHandler())

	// CORS middleware
	s.router.Use(middleware.CORSMiddleware())

	// Logging middleware
	s.router.Use(middleware.StructuredLoggingMiddleware())

	// Error handling middleware
	s.router.Use(middleware.GlobalErrorHandler())

	// Rate limiting middleware
	s.router.Use(middleware.RateLimitMiddleware(100, time.Minute)) // 100 requests per minute

	// Request size limit (10MB)
	s.router.Use(middleware.RequestSizeLimit(10 << 20))

	// 404 handler
	s.router.NoRoute(middleware.NotFoundHandler())

	// 405 handler
	s.router.NoMethod(middleware.MethodNotAllowedHandler())
}

func (s *Server) setupRoutes() {
	// Health check endpoint
	s.router.GET("/health", s.healthCheck)

	// Swagger documentation
	s.router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// WebSocket endpoint (register first with nil apiRouter)
	s.handlers.WebSocket.RegisterRoutes(s.router, nil)

	// API v1 routes
	v1 := s.router.Group("/api/v1")
	{
		// Health check
		v1.GET("/health", s.healthCheck)

		// Register all handler routes
		s.handlers.Auth.RegisterRoutes(v1, s.services.Auth)
		s.handlers.Product.RegisterRoutes(v1, s.services.Auth)
		s.handlers.Category.RegisterRoutes(v1, s.services.Auth)
		s.handlers.Search.RegisterRoutes(v1)
		s.handlers.WebSocket.RegisterRoutes(s.router, v1)

		// Admin routes (for deployment only - should be removed after initial setup)
		admin := v1.Group("/admin")
		{
			admin.POST("/migrate", s.handlers.Admin.MigrateDatabase)
			admin.POST("/seed", s.handlers.Admin.SeedDatabase)
		}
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
	// Start WebSocket hub
	go s.hub.Run()

	// Create HTTP server
	srv := &http.Server{
		Addr:    fmt.Sprintf("%s:%s", s.config.Server.Host, s.config.Server.Port),
		Handler: s.router,
	}

	// Start server in a goroutine
	go func() {
		logger.GetLogger().Infof("Starting server on %s:%s", s.config.Server.Host, s.config.Server.Port)
		logger.GetLogger().Infof("API Documentation available at: http://%s:%s/swagger/index.html", s.config.Server.Host, s.config.Server.Port)
		logger.GetLogger().Infof("WebSocket endpoint available at: ws://%s:%s/ws", s.config.Server.Host, s.config.Server.Port)
		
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

// GetRouter returns the configured Gin router for use in serverless environments
func (s *Server) GetRouter() *gin.Engine {
	return s.router
}
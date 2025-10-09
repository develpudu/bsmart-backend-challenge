// BSmart Backend Challenge API
//
// This is the API documentation for the BSmart Backend Challenge.
// It provides a comprehensive RESTful API for managing products and categories
// with real-time WebSocket notifications.
//
//	Title: BSmart Backend Challenge API
//	Description: RESTful API for product and category management with real-time WebSocket notifications
//	Version: 1.0.0
//	Host: bsmart-backend-challenge.vercel.app
//	BasePath: /api/v1
//	Schemes: https, http
//
//	Contact:
//	Name: BSmart Team
//	Email: team@bsmart.com
//
//	License:
//	Name: MIT
//	URL: http://opensource.org/licenses/MIT
//
//	SecurityDefinitions:
//	BearerAuth:
//	  type: apiKey
//	  name: Authorization
//	  in: header
//	  description: JWT token for authentication. Format: "Bearer {token}"
//
// @title BSmart Backend Challenge API
// @version 1.0.0
// @description RESTful API for product and category management with real-time WebSocket notifications
// @termsOfService http://swagger.io/terms/
// @contact.name BSmart Team
// @contact.email team@bsmart.com
// @license.name MIT
// @license.url http://opensource.org/licenses/MIT
// @host bsmart-backend-challenge.vercel.app
// @BasePath /api/v1
// @schemes https http
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description JWT token for authentication. Format: "Bearer {token}"
package main

import (
	"log"
	"net/http"
	"os"
	"sync"

	"bsmart-backend-challenge/internal/config"
	"bsmart-backend-challenge/internal/server"
)

var (
	app  *server.Server
	once sync.Once
)

// initializeApp initializes the application once
func initializeApp() error {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// Initialize server
	srv, err := server.New(cfg)
	if err != nil {
		return err
	}

	app = srv
	return nil
}

// Handler is the main entry point for Vercel (serverless)
func Handler(w http.ResponseWriter, r *http.Request) {
	var initErr error
	
	// Initialize the app once
	once.Do(func() {
		initErr = initializeApp()
	})

	if initErr != nil {
		http.Error(w, "Failed to initialize application: "+initErr.Error(), http.StatusInternalServerError)
		return
	}

	if app == nil {
		http.Error(w, "Application not initialized", http.StatusInternalServerError)
		return
	}

	// Get the router and serve the request
	router := app.GetRouter()
	router.ServeHTTP(w, r)
}

func main() {
	// Check if running in Vercel (serverless) environment
	if os.Getenv("VERCEL") == "1" {
		// In Vercel, the Handler function will be called
		return
	}

	// Traditional server mode for local development
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize and start server
	srv, err := server.New(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize server: %v", err)
	}

	if err := srv.Start(); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
package handler

import (
	"net/http"
	"sync"

	"github.com/develpudu/bsmart-backend-challenge/develop/internal/config"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/server"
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

// Handler is the main entry point for Vercel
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
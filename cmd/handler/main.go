package handler

import (
	"encoding/json"
	"net/http"
	"os"
	"time"
)

// Handler is the main entry point for Vercel
func Handler(w http.ResponseWriter, r *http.Request) {
	// Set CORS headers
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, PATCH, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
	
	// Handle preflight requests
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Simple routing based on path
	switch r.URL.Path {
	case "/health":
		handleHealth(w, r)
	case "/api/v1/health":
		handleHealth(w, r)
	default:
		// For now, return a message indicating the API is being migrated
		handleMigrationMessage(w, r)
	}
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	response := map[string]interface{}{
		"status":      "ok",
		"service":     "bsmart-backend-challenge",
		"version":     "1.0.0",
		"timestamp":   time.Now().UTC(),
		"environment": "vercel-serverless",
		"database":    map[string]string{"status": "checking"},
	}
	
	json.NewEncoder(w).Encode(response)
}

func handleMigrationMessage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	response := map[string]interface{}{
		"message":     "BSmart Backend Challenge API",
		"status":      "migrating",
		"path":        r.URL.Path,
		"method":      r.Method,
		"note":        "Full API functionality is being migrated to serverless environment",
		"health":      "/health",
		"docs":        "https://bsmart-backend-challenge.vercel.app/swagger/index.html",
		"repository":  "https://github.com/develpudu/bsmart-backend-challenge",
	}
	
	json.NewEncoder(w).Encode(response)
}
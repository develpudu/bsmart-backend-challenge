package database

import (
	"testing"

	"github.com/develpudu/bsmart-backend-challenge/develop/internal/config"
)

func TestNew(t *testing.T) {
	// Test with invalid configuration (should fail gracefully)
	cfg := &config.DatabaseConfig{
		Host:     "invalid-host",
		Port:     "5432",
		User:     "test",
		Password: "test",
		DBName:   "test",
		SSLMode:  "disable",
	}

	_, err := New(cfg)
	if err == nil {
		t.Error("Expected error with invalid database configuration, got nil")
	}
}

func TestHealthStatus(t *testing.T) {
	// Test HealthStatus struct
	status := &HealthStatus{
		Status:  "healthy",
		Message: "test",
	}

	if status.Status != "healthy" {
		t.Errorf("Expected status 'healthy', got '%s'", status.Status)
	}
}
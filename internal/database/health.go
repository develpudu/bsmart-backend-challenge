package database

import (
	"context"
	"time"

	"github.com/develpudu/bsmart-backend-challenge/develop/internal/logger"
)

// HealthStatus represents the health status of the database
type HealthStatus struct {
	Status    string        `json:"status"`
	Message   string        `json:"message,omitempty"`
	Latency   time.Duration `json:"latency_ms"`
	Timestamp time.Time     `json:"timestamp"`
}

// CheckHealth performs a comprehensive health check on the database
func (d *Database) CheckHealth() *HealthStatus {
	start := time.Now()
	status := &HealthStatus{
		Timestamp: start,
	}

	// Test basic connectivity
	if err := d.HealthCheck(); err != nil {
		status.Status = "unhealthy"
		status.Message = err.Error()
		status.Latency = time.Since(start)
		logger.Errorf("Database health check failed: %v", err)
		return status
	}

	// Test a simple query
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var result int
	if err := d.DB.WithContext(ctx).Raw("SELECT 1").Scan(&result).Error; err != nil {
		status.Status = "unhealthy"
		status.Message = "Query test failed: " + err.Error()
		status.Latency = time.Since(start)
		logger.Errorf("Database query test failed: %v", err)
		return status
	}

	status.Status = "healthy"
	status.Latency = time.Since(start)
	return status
}

// GetConnectionStats returns database connection pool statistics
func (d *Database) GetConnectionStats() map[string]interface{} {
	sqlDB, err := d.DB.DB()
	if err != nil {
		logger.Errorf("Failed to get underlying sql.DB: %v", err)
		return map[string]interface{}{
			"error": "Failed to get connection stats",
		}
	}

	stats := sqlDB.Stats()
	return map[string]interface{}{
		"max_open_connections":     stats.MaxOpenConnections,
		"open_connections":         stats.OpenConnections,
		"in_use":                  stats.InUse,
		"idle":                    stats.Idle,
		"wait_count":              stats.WaitCount,
		"wait_duration":           stats.WaitDuration,
		"max_idle_closed":         stats.MaxIdleClosed,
		"max_idle_time_closed":    stats.MaxIdleTimeClosed,
		"max_lifetime_closed":     stats.MaxLifetimeClosed,
	}
}
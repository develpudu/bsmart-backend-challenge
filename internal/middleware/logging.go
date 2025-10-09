package middleware

import (
	"time"

	"github.com/develpudu/bsmart-backend-challenge/develop/internal/logger"

	"github.com/gin-gonic/gin"
)

// LoggingMiddleware creates request logging middleware
func LoggingMiddleware() gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		// Custom log format
		logger.Infof("%s - [%s] \"%s %s %s %d %s \"%s\" %s\"",
			param.ClientIP,
			param.TimeStamp.Format(time.RFC1123),
			param.Method,
			param.Path,
			param.Request.Proto,
			param.StatusCode,
			param.Latency,
			param.Request.UserAgent(),
			param.ErrorMessage,
		)
		return ""
	})
}

// StructuredLoggingMiddleware creates structured request logging middleware
func StructuredLoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		// Process request
		c.Next()

		// Calculate latency
		latency := time.Since(start)

		// Get user info if available
		var userID uint
		var username string
		if user, exists := GetUserFromContext(c); exists {
			userID = user.ID
			username = user.Username
		}

		// Log structured data
		fields := map[string]interface{}{
			"method":     c.Request.Method,
			"path":       path,
			"query":      raw,
			"status":     c.Writer.Status(),
			"latency":    latency.String(),
			"client_ip":  c.ClientIP(),
			"user_agent": c.Request.UserAgent(),
		}

		if userID > 0 {
			fields["user_id"] = userID
			fields["username"] = username
		}

		if len(c.Errors) > 0 {
			fields["errors"] = c.Errors.String()
		}

		// Log based on status code
		status := c.Writer.Status()
		if status >= 500 {
			logger.GetLogger().WithFields(fields).Error("Server error")
		} else if status >= 400 {
			logger.GetLogger().WithFields(fields).Warn("Client error")
		} else {
			logger.GetLogger().WithFields(fields).Info("Request completed")
		}
	}
}
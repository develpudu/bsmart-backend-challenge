package middleware

import (
	"net/http"

	"github.com/develpudu/bsmart-backend-challenge/develop/internal/logger"

	"github.com/gin-gonic/gin"
)

// ErrorHandlerMiddleware creates error handling middleware
func ErrorHandlerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// Handle any errors that occurred during request processing
		if len(c.Errors) > 0 {
			err := c.Errors.Last()
			
			// Log the error
			logger.Errorf("Request error: %v", err.Err)

			// Don't write response if it's already been written
			if c.Writer.Written() {
				return
			}

			// Determine error type and respond accordingly
			switch err.Type {
			case gin.ErrorTypeBind:
				c.JSON(http.StatusBadRequest, gin.H{
					"error":   "validation_error",
					"message": "Invalid request data",
					"details": err.Error(),
				})
			case gin.ErrorTypePublic:
				c.JSON(http.StatusBadRequest, gin.H{
					"error":   "bad_request",
					"message": err.Error(),
				})
			default:
				c.JSON(http.StatusInternalServerError, gin.H{
					"error":   "internal_error",
					"message": "An internal error occurred",
				})
			}
		}
	}
}

// RecoveryMiddleware creates panic recovery middleware
func RecoveryMiddleware() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		// Log the panic
		logger.Errorf("Panic recovered: %v", recovered)

		// Return 500 error
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "internal_error",
			"message": "An unexpected error occurred",
		})
	})
}
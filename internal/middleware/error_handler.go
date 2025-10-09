package middleware

import (
	"net/http"
	"runtime/debug"
	"time"

	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/dto"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/logger"
	appErrors "github.com/develpudu/bsmart-backend-challenge/develop/pkg/errors"

	"github.com/gin-gonic/gin"
)

// GlobalErrorHandler creates a comprehensive error handling middleware
func GlobalErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// Handle any errors that occurred during request processing
		if len(c.Errors) > 0 {
			handleErrors(c)
		}
	}
}

// handleErrors processes and responds to errors
func handleErrors(c *gin.Context) {
	// Don't write response if it's already been written
	if c.Writer.Written() {
		return
	}

	// Get the last error (most recent)
	err := c.Errors.Last().Err

	// Log the error with context
	logError(c, err)

	// Handle different error types
	if appErr, ok := appErrors.IsAppError(err); ok {
		handleAppError(c, appErr)
		return
	}

	// Handle Gin binding errors
	if c.Errors.Last().Type == gin.ErrorTypeBind {
		handleBindingError(c, err)
		return
	}

	// Handle generic errors
	handleGenericError(c, err)
}

// handleAppError handles custom application errors
func handleAppError(c *gin.Context, appErr *appErrors.AppError) {
	response := dto.ErrorResponse{
		Error:   appErr.Code,
		Message: appErr.Message,
		Details: appErr.Details,
	}

	c.JSON(appErr.Status, response)
}

// handleBindingError handles request binding/validation errors
func handleBindingError(c *gin.Context, err error) {
	response := dto.ErrorResponse{
		Error:   "validation_error",
		Message: "Invalid request data",
		Details: map[string]string{
			"binding": err.Error(),
		},
	}

	c.JSON(http.StatusBadRequest, response)
}

// handleGenericError handles unexpected errors
func handleGenericError(c *gin.Context, err error) {
	response := dto.ErrorResponse{
		Error:   "internal_error",
		Message: "An unexpected error occurred",
	}

	c.JSON(http.StatusInternalServerError, response)
}

// logError logs error details with request context
func logError(c *gin.Context, err error) {
	// Get user info if available
	var userID uint
	var username string
	if user, exists := GetUserFromContext(c); exists {
		userID = user.ID
		username = user.Username
	}

	// Create log fields
	fields := map[string]interface{}{
		"error":      err.Error(),
		"method":     c.Request.Method,
		"path":       c.Request.URL.Path,
		"query":      c.Request.URL.RawQuery,
		"client_ip":  c.ClientIP(),
		"user_agent": c.Request.UserAgent(),
		"timestamp":  time.Now().UTC(),
	}

	if userID > 0 {
		fields["user_id"] = userID
		fields["username"] = username
	}

	// Add error-specific fields
	if appErr, ok := appErrors.IsAppError(err); ok {
		fields["error_code"] = appErr.Code
		fields["status_code"] = appErr.Status
		if appErr.Details != nil {
			fields["error_details"] = appErr.Details
		}
	}

	// Log based on error severity
	statusCode := appErrors.GetStatusCode(err)
	if statusCode >= 500 {
		logger.GetLogger().WithFields(fields).Error("Server error occurred")
	} else if statusCode >= 400 {
		logger.GetLogger().WithFields(fields).Warn("Client error occurred")
	} else {
		logger.GetLogger().WithFields(fields).Info("Request completed with error")
	}
}

// PanicRecoveryHandler creates a panic recovery middleware with detailed logging
func PanicRecoveryHandler() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		// Log the panic with stack trace
		stack := debug.Stack()
		
		// Get user info if available
		var userID uint
		var username string
		if user, exists := GetUserFromContext(c); exists {
			userID = user.ID
			username = user.Username
		}

		fields := map[string]interface{}{
			"panic":      recovered,
			"stack":      string(stack),
			"method":     c.Request.Method,
			"path":       c.Request.URL.Path,
			"query":      c.Request.URL.RawQuery,
			"client_ip":  c.ClientIP(),
			"user_agent": c.Request.UserAgent(),
			"timestamp":  time.Now().UTC(),
		}

		if userID > 0 {
			fields["user_id"] = userID
			fields["username"] = username
		}

		logger.GetLogger().WithFields(fields).Error("Panic recovered")

		// Return 500 error
		if !c.Writer.Written() {
			c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
				Error:   "internal_error",
				Message: "An unexpected error occurred",
			})
		}
	})
}

// NotFoundHandler handles 404 errors
func NotFoundHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Error:   "not_found",
			Message: "The requested resource was not found",
		})
	}
}

// MethodNotAllowedHandler handles 405 errors
func MethodNotAllowedHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusMethodNotAllowed, dto.ErrorResponse{
			Error:   "method_not_allowed",
			Message: "The requested method is not allowed for this resource",
		})
	}
}
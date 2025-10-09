package middleware

import (
	"net/http"
	"reflect"
	"strings"

	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/dto"
	appErrors "github.com/develpudu/bsmart-backend-challenge/develop/pkg/errors"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

var validate *validator.Validate

func init() {
	validate = validator.New()
	
	// Register custom tag name function to use json tags
	validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})

	// Register custom validators
	registerCustomValidators()
}

// registerCustomValidators registers custom validation rules
func registerCustomValidators() {
	// Custom validator for user roles
	validate.RegisterValidation("user_role", func(fl validator.FieldLevel) bool {
		role := fl.Field().String()
		return role == "admin" || role == "client"
	})

	// Custom validator for sort fields
	validate.RegisterValidation("sort_field", func(fl validator.FieldLevel) bool {
		field := fl.Field().String()
		validFields := []string{"name", "price", "stock", "created_at", "updated_at"}
		for _, validField := range validFields {
			if field == validField {
				return true
			}
		}
		return false
	})

	// Custom validator for sort order
	validate.RegisterValidation("sort_order", func(fl validator.FieldLevel) bool {
		order := fl.Field().String()
		return order == "asc" || order == "desc"
	})
}

// ValidateJSON validates JSON request body
func ValidateJSON(obj interface{}) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := c.ShouldBindJSON(obj); err != nil {
			c.Error(appErrors.NewValidationError("Invalid JSON data", map[string]string{
				"json": err.Error(),
			}))
			c.Abort()
			return
		}

		// Perform struct validation
		if err := validate.Struct(obj); err != nil {
			validationErrors := formatValidationErrors(err)
			c.Error(appErrors.NewValidationError("Validation failed", validationErrors))
			c.Abort()
			return
		}

		// Store validated object in context
		c.Set("validated_body", obj)
		c.Next()
	}
}

// ValidateQuery validates query parameters
func ValidateQuery(obj interface{}) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := c.ShouldBindQuery(obj); err != nil {
			c.Error(appErrors.NewValidationError("Invalid query parameters", map[string]string{
				"query": err.Error(),
			}))
			c.Abort()
			return
		}

		// Perform struct validation
		if err := validate.Struct(obj); err != nil {
			validationErrors := formatValidationErrors(err)
			c.Error(appErrors.NewValidationError("Query validation failed", validationErrors))
			c.Abort()
			return
		}

		// Store validated object in context
		c.Set("validated_query", obj)
		c.Next()
	}
}

// ValidateParams validates URL parameters
func ValidateParams(paramValidators map[string]func(string) error) gin.HandlerFunc {
	return func(c *gin.Context) {
		errors := make(map[string]string)

		for paramName, validator := range paramValidators {
			paramValue := c.Param(paramName)
			if err := validator(paramValue); err != nil {
				errors[paramName] = err.Error()
			}
		}

		if len(errors) > 0 {
			c.Error(appErrors.NewValidationError("Parameter validation failed", errors))
			c.Abort()
			return
		}

		c.Next()
	}
}

// formatValidationErrors formats validator errors into a map
func formatValidationErrors(err error) map[string]string {
	errors := make(map[string]string)
	
	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		for _, validationError := range validationErrors {
			field := validationError.Field()
			tag := validationError.Tag()
			
			switch tag {
			case "required":
				errors[field] = field + " is required"
			case "min":
				errors[field] = field + " must be at least " + validationError.Param() + " characters/value"
			case "max":
				errors[field] = field + " must be at most " + validationError.Param() + " characters/value"
			case "email":
				errors[field] = field + " must be a valid email address"
			case "oneof":
				errors[field] = field + " must be one of: " + validationError.Param()
			case "user_role":
				errors[field] = field + " must be either 'admin' or 'client'"
			case "sort_field":
				errors[field] = field + " must be a valid sort field"
			case "sort_order":
				errors[field] = field + " must be either 'asc' or 'desc'"
			case "gte":
				errors[field] = field + " must be greater than or equal to " + validationError.Param()
			case "lte":
				errors[field] = field + " must be less than or equal to " + validationError.Param()
			case "gt":
				errors[field] = field + " must be greater than " + validationError.Param()
			case "lt":
				errors[field] = field + " must be less than " + validationError.Param()
			default:
				errors[field] = field + " is invalid"
			}
		}
	}
	
	return errors
}

// GetValidatedBody retrieves validated body from context
func GetValidatedBody(c *gin.Context) (interface{}, bool) {
	return c.Get("validated_body")
}

// GetValidatedQuery retrieves validated query from context
func GetValidatedQuery(c *gin.Context) (interface{}, bool) {
	return c.Get("validated_query")
}

// BusinessValidationMiddleware creates middleware for business logic validation
func BusinessValidationMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// Check for business validation errors
		if len(c.Errors) > 0 {
			lastError := c.Errors.Last().Err
			
			// Convert business logic errors to proper HTTP responses
			if strings.Contains(lastError.Error(), "already exists") {
				c.Error(appErrors.NewConflictError(lastError.Error()))
				return
			}
			
			if strings.Contains(lastError.Error(), "not found") {
				c.Error(appErrors.NewNotFoundError("Resource"))
				return
			}
			
			if strings.Contains(lastError.Error(), "cannot delete") {
				c.Error(appErrors.NewConflictError(lastError.Error()))
				return
			}
		}
	}
}

// RequestSizeLimit creates middleware to limit request body size
func RequestSizeLimit(maxSize int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.ContentLength > maxSize {
			c.JSON(http.StatusRequestEntityTooLarge, dto.ErrorResponse{
				Error:   "request_too_large",
				Message: "Request body too large",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}
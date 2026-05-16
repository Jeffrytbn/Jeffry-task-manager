package utils

import (
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// APIResponse is the standard response envelope for all endpoints.
// Every response from this API always includes: success, message.
// On success: data is populated.
// On error: errors is populated.
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Errors  interface{} `json:"errors,omitempty"`
}

// RespondSuccess sends a 2xx JSON response.
func RespondSuccess(c *gin.Context, statusCode int, message string, data interface{}) {
	c.JSON(statusCode, APIResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// RespondError sends an error JSON response with a single error string.
func RespondError(c *gin.Context, statusCode int, message string, err interface{}) {
	c.JSON(statusCode, APIResponse{
		Success: false,
		Message: message,
		Errors:  err,
	})
}

// ValidationError represents a single field validation failure.
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// RespondValidationError parses Gin binding/validator errors and returns
// a structured per-field error list so the frontend can show precise messages.
func RespondValidationError(c *gin.Context, statusCode int, err error) {
	var fieldErrors []ValidationError

	if ve, ok := err.(validator.ValidationErrors); ok {
		for _, fe := range ve {
			fieldErrors = append(fieldErrors, ValidationError{
				Field:   toSnakeCase(fe.Field()),
				Message: formatValidationMessage(fe),
			})
		}
	} else {
		// Non-validator error (e.g. malformed JSON)
		fieldErrors = append(fieldErrors, ValidationError{
			Field:   "body",
			Message: err.Error(),
		})
	}

	c.JSON(statusCode, APIResponse{
		Success: false,
		Message: "Validation failed",
		Errors:  fieldErrors,
	})
}

// formatValidationMessage produces a human-readable message for a validator error.
func formatValidationMessage(fe validator.FieldError) string {
	field := toSnakeCase(fe.Field())

	switch fe.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", field)
	case "min":
		return fmt.Sprintf("%s must be at least %s characters", field, fe.Param())
	case "max":
		return fmt.Sprintf("%s must be at most %s characters", field, fe.Param())
	case "oneof":
		return fmt.Sprintf("%s must be one of: %s", field, fe.Param())
	default:
		return fmt.Sprintf("%s is invalid", field)
	}
}

// toSnakeCase converts PascalCase to snake_case (simple version).
func toSnakeCase(s string) string {
	var result strings.Builder
	for i, r := range s {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result.WriteByte('_')
		}
		result.WriteRune(r)
	}
	return strings.ToLower(result.String())
}

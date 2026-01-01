package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

var validate *validator.Validate

func init() {
	validate = validator.New()
}

// ValidateStruct validates a struct using validator tags
func ValidateStruct(data interface{}) error {
	return validate.Struct(data)
}

// ValidationErrorResponse formats validation errors
func ValidationErrorResponse(err error) gin.H {
	var errors []gin.H

	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		for _, e := range validationErrors {
			errors = append(errors, gin.H{
				"field":   e.Field(),
				"message": getValidationErrorMessage(e),
			})
		}
	}

	return gin.H{
		"error":   "Validation failed",
		"message": "Request validation failed",
		"details": errors,
	}
}

// BindAndValidate binds JSON and validates in one step
func BindAndValidate(c *gin.Context, obj interface{}) bool {
	if err := c.ShouldBindJSON(obj); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request",
			"message": err.Error(),
		})
		return false
	}

	if err := ValidateStruct(obj); err != nil {
		c.JSON(http.StatusBadRequest, ValidationErrorResponse(err))
		return false
	}

	return true
}

func getValidationErrorMessage(e validator.FieldError) string {
	switch e.Tag() {
	case "required":
		return "This field is required"
	case "email":
		return "Invalid email format"
	case "min":
		return "Value is too short"
	case "max":
		return "Value is too long"
	case "gte":
		return "Value must be greater than or equal to " + e.Param()
	case "lte":
		return "Value must be less than or equal to " + e.Param()
	default:
		return "Invalid value"
	}
}

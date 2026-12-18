package middleware

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"github.com/amirhosein/weather-fusion/pkg/response"
)

// validate is a shared validator instance (thread-safe).
var validate = validator.New()

// Validatable is implemented by request structs that normalise and validate
// themselves after query binding.
type Validatable interface {
	Normalize()
	Validate() map[string]string
}

// BindQueryAndValidate binds query parameters into dst, normalises/validates
// self-validating request types, and writes a JSON error response on failure.
func BindQueryAndValidate(c *gin.Context, dst interface{}) bool {
	if err := c.ShouldBindQuery(dst); err != nil {
		details := formatValidationErrors(err)
		response.ErrorWithDetails(c, http.StatusBadRequest, "VALIDATION_ERROR", "query validation failed", details)
		c.Abort()
		return false
	}
	if v, ok := dst.(Validatable); ok {
		v.Normalize()
		if errs := v.Validate(); len(errs) > 0 {
			response.ErrorWithDetails(c, http.StatusBadRequest, "VALIDATION_ERROR", "query validation failed", errs)
			c.Abort()
			return false
		}
	}
	return true
}

// formatValidationErrors converts binding errors to a human-friendly map.
func formatValidationErrors(err error) map[string]string {
	details := map[string]string{}
	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		for _, fe := range ve {
			details[fe.Field()] = validationMessage(fe)
		}
	} else {
		details["_"] = "invalid query parameter value"
	}
	return details
}

func validationMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required", "required_without", "required_with":
		return "this field is required"
	case "email":
		return "must be a valid email address"
	case "min":
		return "value is too short (min " + fe.Param() + ")"
	case "max":
		return "value is too long (max " + fe.Param() + ")"
	case "oneof":
		return "must be one of: " + fe.Param()
	default:
		return "invalid value"
	}
}

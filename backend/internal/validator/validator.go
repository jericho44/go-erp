package validator

import (
	"errors"
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

var Validate *validator.Validate

// Initialize initializes custom validator instance and registers custom tags
func Initialize() {
	Validate = validator.New()

	// Register custom validator for UUID format checking
	_ = Validate.RegisterValidation("uuid_custom", func(fl validator.FieldLevel) bool {
		val := fl.Field().String()
		if val == "" {
			return true // Let 'required' tag catch it if required
		}
		_, err := uuid.Parse(val)
		return err == nil
	})
}

// FormatValidationError formats validation errors into human-readable details
func FormatValidationError(err error) map[string]interface{} {
	var valErrors validator.ValidationErrors
	if errors.As(err, &valErrors) {
		result := make(map[string]interface{})
		for _, fieldErr := range valErrors {
			fieldName := strings.ToLower(fieldErr.Field())
			switch fieldErr.Tag() {
			case "required":
				result[fieldName] = fmt.Sprintf("The %s field is required.", fieldErr.Field())
			case "email":
				result[fieldName] = fmt.Sprintf("The %s field must be a valid email address.", fieldErr.Field())
			case "min":
				result[fieldName] = fmt.Sprintf("The %s field must be at least %s characters long.", fieldErr.Field(), fieldErr.Param())
			case "max":
				result[fieldName] = fmt.Sprintf("The %s field cannot exceed %s characters.", fieldErr.Field(), fieldErr.Param())
			case "uuid_custom":
				result[fieldName] = fmt.Sprintf("The %s field must be a valid UUID.", fieldErr.Field())
			default:
				result[fieldName] = fmt.Sprintf("The %s field failed validation on '%s'.", fieldErr.Field(), fieldErr.Tag())
			}
		}
		return result
	}
	return map[string]interface{}{"validation": err.Error()}
}

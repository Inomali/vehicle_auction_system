package validator

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

var (
	phoneRegex = regexp.MustCompile(`^\+998[0-9]{9}$`)
	pinflRegex = regexp.MustCompile(`^[0-9]{14}$`)
)

func ValidateRequest(c *gin.Context, req interface{}) error {
	if err := c.ShouldBindJSON(req); err != nil {
		return fmt.Errorf("invalid request body: %w", err)
	}

	validate := validator.New()

	// Register custom validators
	_ = validate.RegisterValidation("uz_phone", validateUzPhone)
	_ = validate.RegisterValidation("pinfl", validatePINFL)

	if err := validate.Struct(req); err != nil {
		var errMessages []string
		for _, e := range err.(validator.ValidationErrors) {
			errMessages = append(errMessages, formatValidationError(e))
		}
		return fmt.Errorf(strings.Join(errMessages, "; "))
	}

	return nil
}

func validateUzPhone(fl validator.FieldLevel) bool {
	return phoneRegex.MatchString(fl.Field().String())
}

func validatePINFL(fl validator.FieldLevel) bool {
	return pinflRegex.MatchString(fl.Field().String())
}

func formatValidationError(e validator.FieldError) string {
	field := strings.ToLower(e.Field())
	switch e.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", field)
	case "email":
		return fmt.Sprintf("%s must be a valid email", field)
	case "min":
		return fmt.Sprintf("%s must be at least %s characters", field, e.Param())
	case "max":
		return fmt.Sprintf("%s must be at most %s characters", field, e.Param())
	case "uz_phone":
		return fmt.Sprintf("%s must be a valid Uzbekistan phone number (+998XXXXXXXXX)", field)
	case "pinfl":
		return fmt.Sprintf("%s must be a valid 14-digit PINFL", field)
	default:
		return fmt.Sprintf("%s is invalid", field)
	}
}

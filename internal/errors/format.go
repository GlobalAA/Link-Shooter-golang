package errors

import (
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
)

func FormatValidationError(err error) fiber.Map {
	if errs, ok := err.(validator.ValidationErrors); ok {
		err_buffer := make(map[string]string)

		for _, err := range errs {
			err_buffer[err.Field()] = fmt.Sprintf(
				"[%s]: '%s' | Needs to implement '%s'",
				err.Field(),
				err.Value(),
				err.Tag(),
			)
		}
		return fiber.Map{"errors": err_buffer}
	}
	return nil
}

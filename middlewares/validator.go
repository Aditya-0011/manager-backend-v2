package middlewares

import "github.com/gofiber/fiber/v3"

func Validate[T any](c fiber.Ctx) error {
	var payload T

	if err := c.Bind().Body(&payload); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error":   "Validation failed",
			"details": err.Error(),
		})
	}

	c.Locals("payload", payload)

	return c.Next()
}

package middlewares

import (
	"github.com/gofiber/fiber/v3"
)

type Trimmable interface {
	Trim()
}

func Validate[T any](c fiber.Ctx) error {
	payload := new(T)

	if err := c.Bind().Body(payload); err != nil {
		return c.Status(400).SendString(err.Error())
	}

	if t, ok := any(payload).(Trimmable); ok {
		t.Trim()
	}

	if err := c.App().Config().StructValidator.Validate(payload); err != nil {
		return c.Status(400).SendString(err.Error())
	}

	c.Locals("payload", *payload)
	return c.Next()
}

package middlewares

import (
	"fmt"
	"log"
	"manager-backend/db"
	"os"

	"github.com/gofiber/fiber/v3"
)

func Authenticate(redis *db.RedisParams) fiber.Handler {
	return func(c fiber.Ctx) error {
		sessionKey := c.Cookies("session")

		development := os.Getenv("DEVELOPMENT")

		if sessionKey == "" {
			return fiber.ErrUnauthorized
		}

		if development == "" {
			development = "false"
		}

		userData, err := redis.GetSession(c.Context(), sessionKey)
		if err != nil {
			if err.Error() != "invalid session" {
				log.Printf("Redis Error: %v", err)
				c.ClearCookie("session")
				return fiber.NewError(fiber.ErrInternalServerError.Code, "Logged out due to security reasons")
			}
			c.ClearCookie("session")
			return fiber.NewError(fiber.ErrUnauthorized.Code, "Invalid Session")
		}

		go func() {
			mappingKey := fmt.Sprintf("active:%s", userData.Email)

			if err := redis.ExtendSession(sessionKey, mappingKey); err != nil {
				log.Printf("Redis Error: %v", err)
			}
		}()

		c.Cookie(&fiber.Cookie{
			Name:     "session",
			Value:    sessionKey,
			HTTPOnly: true,
			Secure:   development != "true",
			SameSite: "Strict",
			MaxAge:   int(redis.SessionDuration.Seconds()),
		})

		c.Locals("userId", userData.Id)
		c.Locals("userEmail", userData.Email)

		return c.Next()
	}
}

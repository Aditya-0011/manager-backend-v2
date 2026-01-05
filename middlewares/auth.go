package middlewares

import (
	"context"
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
			return c.Status(401).JSON(fiber.Map{
				"error": "Unauthorized",
			})
		}

		if development == "" {
			development = "false"
		}

		userData, err := redis.GetSession(context.TODO(), sessionKey)
		if err != nil {
			log.Printf("Redis Error: %v", err)
			c.ClearCookie("session")
			return c.Status(401).JSON(fiber.Map{
				"error": "Invalid Session",
			})
		}

		go func() {
			mappingKey := fmt.Sprintf("active:%s", userData.Email)

			if err := redis.ExtendSession(context.TODO(), sessionKey, mappingKey); err != nil {
				log.Printf("Redis Error: %v", err)
			}
		}()

		c.Cookie(&fiber.Cookie{
			Name:     "session",
			Value:    sessionKey,
			HTTPOnly: true,
			Secure:   development != "true",
			SameSite: "Strict",
			MaxAge:   900,
		})

		c.Locals("userId", userData.Id)
		c.Locals("userEmail", userData.Email)

		return c.Next()
	}
}

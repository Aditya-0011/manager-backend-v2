package services

import (
	"manager-backend/controllers"
	"manager-backend/db"
	"manager-backend/middlewares"

	"github.com/gofiber/fiber/v3"
)

func AuthService(app *fiber.App, mongo *db.MongoDBParams, redis *db.RedisParams) {
	authController := controllers.AuthController(mongo, redis)

	api := app.Group("/")
	{
		api.Get("/auth/health", authController.Health)
		api.Post("/login", authController.Login)
		api.Post("/logout", middlewares.Authenticate(redis), authController.Logout)
	}
}

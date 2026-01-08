package services

import (
	"manager-backend/controllers"
	"manager-backend/db"
	"manager-backend/middlewares"
	"manager-backend/models"

	"github.com/gofiber/fiber/v3"
)

func UserService(app *fiber.App, mongo *db.MongoDBParams, redis *db.RedisParams) {
	userController := controllers.UserController(mongo)

	api := app.Group("/users")
	{
		api.Get("/health", userController.Health)
		authenticated := api.Group("/", middlewares.Authenticate(redis))
		{
			authenticated.Post("/get", userController.GetUserData)
			authenticated.Post("/edit", middlewares.Validate[models.UserEditRequest], userController.EditUserData)
		}

	}
}

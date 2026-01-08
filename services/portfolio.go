package services

import (
	"manager-backend/controllers"
	"manager-backend/db"
	"manager-backend/middlewares"
	"manager-backend/models"

	"github.com/gofiber/fiber/v3"
)

func PortfolioService(app *fiber.App, mongo *db.MongoDBParams, redis *db.RedisParams) {
	portfolioController := controllers.PortfolioController(mongo)

	api := app.Group("/portfolio")
	{
		api.Get("/health", portfolioController.Health)
		authenticated := api.Group("/", middlewares.Authenticate(redis))
		{
			authenticated.Post("/get", portfolioController.GetAllMessages)
			authenticated.Post("/delete", middlewares.Validate[models.MessagesDeleteRequest], portfolioController.DeleteMessage)
		}

	}
}

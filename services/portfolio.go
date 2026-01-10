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
			message := authenticated.Group("/message")
			{
				message.Post("/getAll", portfolioController.GetAllMessages)
				message.Post("/delete", middlewares.Validate[models.DeleteRequest], portfolioController.DeleteMessage)
			}

			technology := authenticated.Group("/technology")
			{
				technology.Post("/getAll", portfolioController.GetAllTechnologies)
				technology.Post("/create", middlewares.Validate[models.TechnologyCreateRequest], portfolioController.CreateTechnology)
				technology.Post("/update", middlewares.Validate[models.TechnologyUpdateRequest], portfolioController.UpdateTechnology)
				technology.Post("/delete", middlewares.Validate[models.DeleteRequest], portfolioController.DeleteTechnology)
			}

		}

	}
}

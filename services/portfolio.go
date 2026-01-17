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
				message.Post("/get", portfolioController.GetMessages)
				message.Post("/delete", middlewares.Validate[models.DeleteRequest], portfolioController.DeleteMessage)
			}

			technology := authenticated.Group("/technology")
			{
				technology.Post("/get", portfolioController.GetTechnologies)
				technology.Post("/create", middlewares.Validate[models.TechnologyCreateRequest], portfolioController.CreateTechnology)
				technology.Post("/update", middlewares.Validate[models.TechnologyUpdateRequest], portfolioController.UpdateTechnology)
				technology.Post("/delete", middlewares.Validate[models.DeleteRequest], portfolioController.DeleteTechnology)
			}

			project := authenticated.Group("/project")
			{
				project.Post("/get", portfolioController.GetProjects)
				project.Post("/create", middlewares.Validate[models.ProjectCreateRequest], portfolioController.CreateProject)
				project.Post("/update", middlewares.Validate[models.ProjectUpdateRequest], portfolioController.UpdateProject)
				project.Post("/delete", middlewares.Validate[models.DeleteRequest], portfolioController.DeleteProject)
			}

			experience := authenticated.Group("/experience")
			{
				experience.Post("/get", portfolioController.GetExperiences)
				experience.Post("/create", middlewares.Validate[models.ExperienceCreateRequest], portfolioController.CreateExperience)
				experience.Post("/update", middlewares.Validate[models.ExperienceUpdateRequest], portfolioController.UpdateExperience)
				experience.Post("/delete", middlewares.Validate[models.DeleteRequest], portfolioController.DeleteExperience)
			}

		}

	}
}

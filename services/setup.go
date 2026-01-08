package services

import (
	"manager-backend/db"

	"github.com/gofiber/fiber/v3"
)

func Setup(app *fiber.App, mongo *db.MongoDBParams, redis *db.RedisParams) {
	UserService(app, mongo, redis)
	AuthService(app, mongo, redis)
	PortfolioService(app, mongo, redis)
}

package controllers

import (
	"context"
	"log"
	"manager-backend/db"
	"manager-backend/models"
	"time"

	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type PortfolioControllerParams struct {
	mongo *db.MongoDBParams
}

func PortfolioController(mongo *db.MongoDBParams) *PortfolioControllerParams {
	return &PortfolioControllerParams{
		mongo: mongo,
	}
}

func (cp *PortfolioControllerParams) Health(c fiber.Ctx) error {
	return c.SendString("Portfolio Service is healthy")
}

func (cp *PortfolioControllerParams) GetAllMessages(c fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	messages := cp.mongo.Collection(cp.mongo.MessagesCollection)

	var result []models.Message

	cursor, err := messages.Find(ctx, bson.M{})
	if err != nil {
		log.Printf("MongoDB Error: %v", err)
		return fiber.ErrInternalServerError
	}
	defer cursor.Close(ctx)

	err = cursor.All(ctx, &result)
	if err != nil {
		log.Printf("MongoDB Error: %v", err)
		return fiber.ErrInternalServerError
	}

	if len(result) == 0 {
		return c.JSON([]models.Message{})
	}

	return c.JSON(result)

}

func (cp *PortfolioControllerParams) DeleteMessage(c fiber.Ctx) error {
	req := c.Locals("payload").(models.MessagesDeleteRequest)

	_id, err := bson.ObjectIDFromHex(req.Id)
	if err != nil {
		log.Printf("Error: %v", err)
		return fiber.ErrInternalServerError
	}

	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	messages := cp.mongo.Collection(cp.mongo.MessagesCollection)
	filter := bson.M{"_id": _id}

	result, err := messages.DeleteOne(ctx, filter)
	if err != nil {
		log.Printf("MongoDB Error: %v", err)
		return fiber.ErrInternalServerError
	}

	if result.DeletedCount == 0 {
		return fiber.NewError(fiber.ErrNotFound.Code, "Message not found")
	}

	return c.JSON(models.SimpleResponse{
		Message: "Message deleted successfully",
	})
}

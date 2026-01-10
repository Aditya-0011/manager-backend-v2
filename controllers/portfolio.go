package controllers

import (
	"context"
	"log"
	"manager-backend/db"
	"manager-backend/models"
	"time"

	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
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

	collection := cp.mongo.Collection(cp.mongo.MessageCollection)

	var result []models.Message

	cursor, err := collection.Find(ctx, bson.M{})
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
	req := c.Locals("payload").(models.DeleteRequest)

	_id, err := bson.ObjectIDFromHex(req.Id)
	if err != nil {
		log.Printf("Error: %v", err)
		return fiber.ErrInternalServerError
	}

	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	collection := cp.mongo.Collection(cp.mongo.MessageCollection)
	filter := bson.M{"_id": _id}

	result, err := collection.DeleteOne(ctx, filter)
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

func (cp *PortfolioControllerParams) GetAllTechnologies(c fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	collection := cp.mongo.Collection(cp.mongo.TechnologyCollection)

	var result []models.Technology

	cursor, err := collection.Find(ctx, bson.M{})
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
		return c.JSON([]models.Technology{})
	}

	return c.JSON(result)
}

func (cp *PortfolioControllerParams) CreateTechnology(c fiber.Ctx) error {
	req := c.Locals("payload").(models.TechnologyCreateRequest)

	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	collection := cp.mongo.Collection(cp.mongo.TechnologyCollection)

	_, err := collection.InsertOne(ctx, req)
	if err != nil {
		log.Printf("MongoDB Error: %v", err)
		return fiber.ErrInternalServerError
	}

	return c.JSON(models.SimpleResponse{
		Message: "Technology created successfully",
	})
}

func (cp *PortfolioControllerParams) UpdateTechnology(c fiber.Ctx) error {
	req := c.Locals("payload").(models.TechnologyUpdateRequest)

	_id, err := bson.ObjectIDFromHex(req.Id)
	if err != nil {
		log.Printf("Error: %v", err)
		return fiber.ErrInternalServerError
	}

	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	collection := cp.mongo.Collection(cp.mongo.TechnologyCollection)

	filter := bson.M{"_id": _id}

	result, err := collection.ReplaceOne(ctx, filter, req)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return fiber.NewError(fiber.ErrNotFound.Code, "Technology not found")
		}
		log.Printf("MongoDB Error: %v", err)
		return fiber.ErrInternalServerError
	}

	if result.MatchedCount == 0 {
		return fiber.NewError(fiber.ErrNotFound.Code, "Technology not updated")
	}

	return c.JSON(models.SimpleResponse{
		Message: "Technology updated successfully",
	})
}

func (cp *PortfolioControllerParams) DeleteTechnology(c fiber.Ctx) error {
	req := c.Locals("payload").(models.DeleteRequest)

	_id, err := bson.ObjectIDFromHex(req.Id)
	if err != nil {
		log.Printf("Error: %v", err)
		return fiber.ErrInternalServerError
	}
	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	collection := cp.mongo.Collection(cp.mongo.TechnologyCollection)

	filter := bson.M{"_id": _id}

	result, err := collection.DeleteOne(ctx, filter)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return fiber.NewError(fiber.ErrNotFound.Code, "Technology not found")
		}
		log.Printf("MongoDB Error: %v", err)
		return fiber.ErrInternalServerError
	}

	if result.DeletedCount == 0 {
		return fiber.NewError(fiber.ErrNotFound.Code, "Technology not deleted")
	}

	return c.JSON(models.SimpleResponse{
		Message: "Technology deleted successfully",
	})
}

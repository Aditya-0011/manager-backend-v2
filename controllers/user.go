package controllers

import (
	"context"
	"log"
	"time"

	"manager-backend/db"
	"manager-backend/models"

	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type UserControllerParams struct {
	mongo *db.MongoDBParams
}

func UserController(mongo *db.MongoDBParams) *UserControllerParams {
	return &UserControllerParams{
		mongo: mongo,
	}
}

func (cp *UserControllerParams) Health(c fiber.Ctx) error {
	return c.SendString("User Service is healthy")
}

func (cp *UserControllerParams) GetUserData(c fiber.Ctx) error {
	id, ok := c.Locals("userId").(string)
	if !ok || id == "" {
		return fiber.ErrUnauthorized
	}

	_id, err := bson.ObjectIDFromHex(id)
	if err != nil {
		log.Printf("Error: %v", err)
		return fiber.ErrInternalServerError
	}

	ctx, cancel := context.WithTimeout(c.Context(), timeoutDuration)
	defer cancel()

	collection := cp.mongo.Collection(cp.mongo.UserCollection)

	filter := bson.M{"_id": _id}
	projection := bson.M{
		"about":      1,
		"coverImage": 1,
		"updatedAt":  1,
		"_id":        0,
	}
	opts := options.FindOne().SetProjection(projection)

	var result models.UserBioFromDB
	err = collection.FindOne(ctx, filter, opts).Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return fiber.NewError(fiber.ErrNotFound.Code, "User not found")
		}
		log.Printf("MongoDB Error: %v", err)
		return fiber.ErrInternalServerError
	}

	return c.JSON(models.UserDetailsResponse{
		About:      result.About,
		CoverImage: result.CoverImage,
		UpdatedAt:  result.UpdatedAt.Time().Unix(),
	})
}

func (cp *UserControllerParams) EditUserData(c fiber.Ctx) error {
	req := c.Locals("payload").(models.UserEditRequest)

	id, ok := c.Locals("userId").(string)
	if !ok || id == "" {
		return fiber.ErrUnauthorized
	}

	_id, err := bson.ObjectIDFromHex(id)
	if err != nil {
		log.Printf("Error: %v", err)
		return fiber.ErrInternalServerError
	}

	ctx, cancel := context.WithTimeout(c.Context(), timeoutDuration)
	defer cancel()

	collection := cp.mongo.Collection(cp.mongo.UserCollection)

	filter := bson.M{"_id": _id}
	update := bson.M{
		"$set": bson.M{
			"about":      req.About,
			"coverImage": req.CoverImage,
			"updatedAt":  bson.DateTime(time.Now().UnixMilli()),
		},
	}

	result, err := collection.UpdateOne(ctx, filter, update)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return fiber.NewError(fiber.ErrNotFound.Code, "User not found")
		}
		log.Printf("MongoDB Error: %v", err)
		return fiber.ErrInternalServerError
	}

	if result.MatchedCount == 0 {
		return fiber.NewError(fiber.ErrNotFound.Code, "User not updated")
	}

	return c.JSON(models.SimpleResponse{
		Message: "User updated successfully",
	})
}

package controllers

import (
	"context"
	"log"

	"manager-backend/db"
	"manager-backend/models"

	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/v2/bson"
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
	id := c.Get("X-User-Id")

	_id, err := bson.ObjectIDFromHex(id)
	if err != nil {
		log.Printf("Error: %v", err)
		return c.Status(500).JSON(fiber.Map{
			"error": "Internal server error",
		})
	}

	users := cp.mongo.Collection("users")

	filter := bson.M{"_id": _id}

	projection := bson.M{
		"about":      1,
		"coverImage": 1,
		"_id":        0,
	}
	opts := options.FindOne().SetProjection(projection)

	var result models.UserBioFromDB
	err = users.FindOne(context.TODO(), filter, opts).Decode(&result)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"error": "User not found",
		})
	}

	return c.JSON(models.UserDetailsResponse{
		About:      result.About,
		CoverImage: result.CoverImage,
	})
}

func (cp *UserControllerParams) EditUserData(c fiber.Ctx) error {
	var req models.UserEditRequest
	c.Bind().Body(&req)

	id := c.Get("X-User-Id")

	_id, err := bson.ObjectIDFromHex(id)
	if err != nil {
		log.Printf("Error: %v", err)
		return c.Status(500).JSON(fiber.Map{
			"error": "Internal server error",
		})
	}

	users := cp.mongo.Collection("users")

	filter := bson.M{"_id": _id}
	update := bson.M{
		"$set": bson.M{
			"about":      req.About,
			"coverImage": req.CoverImage,
		},
	}

	result, err := users.UpdateOne(context.TODO(), filter, update)
	if err != nil {
		log.Printf("MongoDB Error: %v", err)
		return c.Status(500).JSON(fiber.Map{
			"error": "Internal Server error",
		})
	}

	if result.MatchedCount == 0 {
		return c.Status(404).JSON(fiber.Map{
			"error": "User not found",
		})
	}

	return c.JSON(models.UserEditResponse{
		Message: "User updated successfully",
	})
}

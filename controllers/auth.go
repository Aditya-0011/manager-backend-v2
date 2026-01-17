package controllers

import (
	"context"
	"fmt"
	"log"
	"manager-backend/db"
	"manager-backend/models"
	"manager-backend/utils"
	"os"
	"time"

	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type AuthControllerParams struct {
	mongo *db.MongoDBParams
	redis *db.RedisParams
}

func AuthController(mongo *db.MongoDBParams, redis *db.RedisParams) *AuthControllerParams {
	return &AuthControllerParams{
		mongo: mongo,
		redis: redis,
	}
}

func (cp *AuthControllerParams) Health(c fiber.Ctx) error {
	return c.SendString("Authentication Service is healthy")
}

func (cp *AuthControllerParams) Login(c fiber.Ctx) error {
	req := c.Locals("payload").(models.LoginRequest)

	if req.Email != "adityapunmiya@gmail.com" {
		return fiber.NewError(fiber.ErrForbidden.Code, "User not allowed")
	}

	var userFromDB models.UserCreadentialsFromDB

	ctx, cancel := context.WithTimeout(c.Context(), timeoutDuration)
	defer cancel()

	collection := cp.mongo.Collection(cp.mongo.UserCollection)

	err := collection.FindOne(ctx, bson.M{"email": req.Email}).Decode(&userFromDB)

	if err == mongo.ErrNoDocuments {
		hashedPassword, err := utils.GenerateHash(req.Password)
		if err != nil {
			return fiber.ErrInternalServerError
		}

		newUser := models.UserCreate{
			Email:      req.Email,
			Password:   hashedPassword,
			About:      "",
			CoverImage: "",
			UpdatedAt:  bson.DateTime(time.Now().UnixMilli()),
		}

		result, err := collection.InsertOne(ctx, newUser)
		if err != nil {
			return fiber.ErrInternalServerError
		}

		userFromDB.Id = result.InsertedID.(bson.ObjectID)

		log.Println("Signin Successful")

	} else if err != nil {
		log.Printf("MongoDB Error: %v", err)
		return fiber.ErrInternalServerError
	} else {
		match, err := utils.ComparePassword(req.Password, userFromDB.Password)
		if err != nil {
			log.Printf("Error: %v", err)
			return fiber.ErrInternalServerError
		}
		if !match {
			return fiber.NewError(fiber.ErrUnauthorized.Code, "Invalid credentials")
		}
	}

	sessionKey, err := cp.redis.CreateSession(c.Context(), userFromDB.Id.Hex(), req.Email)
	if err != nil {
		log.Printf("Redis Error: %v", err)
		return fiber.ErrInternalServerError
	}

	development := os.Getenv("DEVELOPMENT")
	c.Cookie(&fiber.Cookie{
		Name:     "session",
		Value:    sessionKey,
		HTTPOnly: true,
		Secure:   development != "true",
		SameSite: "Strict",
		MaxAge:   int(cp.redis.SessionDuration.Seconds()),
	})

	return c.JSON(models.SimpleResponse{
		Message: "Login successful",
	})
}

func (cp *AuthControllerParams) Logout(c fiber.Ctx) error {
	cookie := c.Cookies("session")
	email, ok := c.Locals("userEmail").(string)
	if !ok || email == "" {
		c.ClearCookie("session")
		return c.JSON(models.SimpleResponse{Message: "Logout successful"})
	}

	go func() {
		mappingKey := fmt.Sprintf("active:%s", email)
		cp.redis.DeleteSession(cookie, mappingKey)
	}()

	c.ClearCookie("session")

	return c.JSON(models.SimpleResponse{
		Message: "Logout successful",
	})
}

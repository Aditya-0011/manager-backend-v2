package controllers

import (
	"context"
	"fmt"
	"log"
	"manager-backend/db"
	"manager-backend/models"
	"manager-backend/utils"
	"os"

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
	var req models.LoginRequest
	c.Bind().Body(&req)

	if req.Email != "adityapunmiya@gmail.com" {
		return c.Status(403).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	users := cp.mongo.Collection("users")
	var userFromDB models.UserCreadentialsFromDB

	err := users.FindOne(context.TODO(), bson.M{"email": req.Email}).Decode(&userFromDB)

	if err == mongo.ErrNoDocuments {
		hashedPassword, err := utils.GenerateHash(req.Password)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Hashing failed"})
		}

		newUser := models.UserCreate{
			Email:      req.Email,
			Password:   hashedPassword,
			About:      "",
			CoverImage: "",
		}

		result, err := users.InsertOne(context.TODO(), newUser)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Registration failed"})
		}

		userFromDB.Id = result.InsertedID.(bson.ObjectID)

		log.Println("Signin Successful")

	} else if err != nil {
		log.Printf("MongoDB Error: %v", err)
		return c.Status(500).JSON(fiber.Map{"error": "Database error"})
	} else {
		match, err := utils.ComparePassword(req.Password, userFromDB.Password)
		if err != nil {
			log.Printf("Error: %v", err)
			return c.Status(500).JSON(fiber.Map{
				"error": "Internal Server error",
			})
		}
		if !match {
			return c.Status(401).JSON(fiber.Map{"error": "Invalid credentials"})
		}
	}

	sessionKey, err := cp.redis.CreateSession(context.TODO(), userFromDB.Id.Hex(), req.Email)
	if err != nil {
		log.Printf("Redis Error: %v", err)
		return c.Status(500).JSON(fiber.Map{
			"error": "Internal Server error",
		})
	}

	development := os.Getenv("DEVELOPMENT")
	c.Cookie(&fiber.Cookie{
		Name:     "session",
		Value:    sessionKey,
		HTTPOnly: true,
		Secure:   development != "true",
		SameSite: "Strict",
		MaxAge:   900,
	})

	return c.JSON(models.LoginResponse{
		Message: "Login successful",
	})
}

func (cp *AuthControllerParams) Logout(c fiber.Ctx) error {
	cookie := c.Cookies("session")
	email, ok := c.Locals("userEmail").(string)
	if !ok || email == "" {
		c.ClearCookie("session")
		return c.JSON(models.LogoutResponse{Message: "Logout successful"})
	}

	go func() {
		mappingKey := fmt.Sprintf("active:%s", email)
		cp.redis.DeleteSession(context.TODO(), cookie, mappingKey)
	}()

	c.ClearCookie("session")

	return c.JSON(models.LogoutResponse{
		Message: "Logout successful",
	})
}

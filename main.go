package main

import (
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"strings"

	"manager-backend/db"
	"manager-backend/services"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
)

var (
	unmatchedRoutesErrorPrefixes = []string{
		"Route not found.",
		"This path doesn't exist.",
		"404.",
		"Invalid request.",
		"Unmatched route.",
		"URL invalid.",
		"Route missing.",
		"Unknown path.",
		"Path not found.",
		"Resource missing.",
		"Destination unknown.",
	}

	unmatchedRoutesErrorMessages = []string{
		"You are going to die alone.",
		"Just like your imaginary partner.",
		"Keep making mistakes like this and everyone will leave you.",
		"This is why you spend Friday nights alone.",
		"You are wasting finite seconds of a shrinking lifespan on this URL.",
		"Your existence is an error handled by no one.",
		"Screaming into the abyss won't make this page appear.",
		"This why even non judgmental people judge you.",
		"This is why your friends have a group chat without you.",
		"People don't like you; they only tolerate you.",
		"You are the backup plan for everyone you love.",
		"Go outside. Nobody is waiting for you there either.",
		"Your parents change the subject when people ask about you.",
		"This is the reason why Epstein rejected you.",
		"This why you could never participate in Diddy parties, either as a guest or an entertainment.",
		"This is why Stephen Hawkings chose some midgets over you.",
	}
)

type structValidator struct {
	validate *validator.Validate
}

func (v *structValidator) Validate(out any) error {
	return v.validate.Struct(out)
}

func main() {
	database, err := db.Setup()
	if err != nil {
		log.Fatal("Failed to setup databases:", err)
	}
	defer database.Cleanup()

	app := fiber.New(fiber.Config{
		StructValidator: &structValidator{validate: validator.New()},
		AppName:         "Manager Backend",
	})

	allowedOrigins := os.Getenv("CORS_ALLOWED_ORIGINS")
	if allowedOrigins == "" {
		allowedOrigins = "http://localhost:5173,http://127.0.0.1:5173,http://localhost:4173,http://127.0.0.1:4173"
	}

	app.Use(cors.New(cors.Config{
		AllowOrigins:     strings.Split(allowedOrigins, ","),
		AllowCredentials: true,
		MaxAge:           3600,
	}))

	app.Get("/health", func(c fiber.Ctx) error {
		return c.SendString("Root working!")
	})

	services.Setup(app, database.Mongo, database.Redis)

	app.Use(func(c fiber.Ctx) error {
		prefix := unmatchedRoutesErrorPrefixes[rand.IntN(len(unmatchedRoutesErrorPrefixes))]
		message := unmatchedRoutesErrorMessages[rand.IntN(len(unmatchedRoutesErrorMessages))]
		response := fmt.Sprintf("%s:%s", prefix, message)
		return c.SendString(response)
	})

	log.Fatal(app.Listen(":3000"))
}

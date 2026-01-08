package main

import (
	"log"

	"manager-backend/db"
	"manager-backend/services"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
)

type structValidator struct {
	validate *validator.Validate
}

func (v *structValidator) Validate(out any) error {
	return v.validate.Struct(out)
}

func main() {
	databases, err := db.Setup()
	if err != nil {
		log.Fatal("Failed to setup databases:", err)
	}
	defer databases.Cleanup()

	app := fiber.New(fiber.Config{
		StructValidator: &structValidator{validate: validator.New()},
	})

	app.Get("/health", func(c fiber.Ctx) error {
		return c.SendString("Root working!")
	})

	services.Setup(app, databases.Mongo, databases.Redis)

	log.Fatal(app.Listen(":3000"))
}

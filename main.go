package main

import (
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"manager-backend/db"
	"manager-backend/services"

	"github.com/bytedance/sonic"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/compress"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/helmet"
	"github.com/gofiber/fiber/v3/middleware/limiter"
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

func isHealthPath(path string) bool {
	return path == "/health" || strings.HasSuffix(path, "/health")
}

func isServicePath(path string) bool {
	return strings.HasPrefix(path, "/portfolio") ||
		strings.HasPrefix(path, "/auth") ||
		strings.HasPrefix(path, "/user") ||
		strings.HasPrefix(path, "/login")
}

func main() {
	database, err := db.Setup()
	if err != nil {
		log.Fatal("Failed to setup databases:", err)
	}
	defer database.Cleanup()

	configs := fiber.Config{
		JSONEncoder: sonic.Marshal,
		JSONDecoder: sonic.Unmarshal,

		StructValidator: &structValidator{validate: validator.New()},

		AppName: "Manager Backend",
	}

	if os.Getenv("DEVELOPMENT") == "" {
		configs.ProxyHeader = fiber.HeaderXForwardedFor
		configs.TrustProxy = true
		configs.TrustProxyConfig = fiber.TrustProxyConfig{
			Proxies: []string{"127.0.0.1"},
		}
	}

	app := fiber.New(configs)

	app.Use(helmet.New())

	app.Use(compress.New(compress.Config{
		Level: compress.LevelBestSpeed,
	}))

	allowedOrigins := os.Getenv("CORS_ALLOWED_ORIGINS")
	if allowedOrigins == "" {
		allowedOrigins = "http://localhost:5173,http://127.0.0.1:5173,http://localhost:4173,http://127.0.0.1:4173"
	}

	app.Use(cors.New(cors.Config{
		AllowOrigins:     strings.Split(allowedOrigins, ","),
		AllowCredentials: true,
		MaxAge:           3600,
	}))

	app.Use(limiter.New(limiter.Config{
		Max:               10,
		Expiration:        1 * time.Minute,
		LimiterMiddleware: limiter.SlidingWindow{},
		Storage:           database.Redis.Store,
		KeyGenerator: func(c fiber.Ctx) string {
			return "ratelimit:health:" + c.IP()
		},
		LimitReached: func(c fiber.Ctx) error {
			return fiber.NewError(fiber.ErrTooManyRequests.Code, "Chill you are on timeout")
		},
		Next: func(c fiber.Ctx) bool {
			return !isHealthPath(c.Path())
		},
	}))

	app.Use(limiter.New(limiter.Config{
		Max:               60,
		Expiration:        1 * time.Minute,
		LimiterMiddleware: limiter.SlidingWindow{},
		Storage:           database.Redis.Store,
		KeyGenerator: func(c fiber.Ctx) string {
			return "ratelimit:service:" + c.IP()
		},
		LimitReached: func(c fiber.Ctx) error {
			return fiber.NewError(fiber.ErrTooManyRequests.Code, "Chill you are on timeout")
		},
		Next: func(c fiber.Ctx) bool {
			return isHealthPath(c.Path()) || !isServicePath(c.Path())
		},
	}))

	app.Use(limiter.New(limiter.Config{
		Max:               10,
		Expiration:        1 * time.Minute,
		LimiterMiddleware: limiter.SlidingWindow{},
		Storage:           database.Redis.Store,
		KeyGenerator: func(c fiber.Ctx) string {
			return "ratelimit:unmatched:" + c.IP()
		},
		LimitReached: func(c fiber.Ctx) error {
			return c.SendString("Too many requests:Screaming into the abyss won't make this page appear.")
		},
		Next: func(c fiber.Ctx) bool {
			return isHealthPath(c.Path()) || isServicePath(c.Path())
		},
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

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	quit := make(chan os.Signal, 1)

	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	go func() {
		if err := app.Listen(fmt.Sprintf(":%s", port)); err != nil {
			log.Printf("Server error: %v", err)
		}
	}()

	<-quit

	log.Println("Interrupt received. Starting shutdown...")

	if err := app.ShutdownWithTimeout(5 * time.Second); err != nil {
		log.Printf("Error shutting down Fiber: %v", err)
	}

	log.Println("Server was successfully shut down.")
}

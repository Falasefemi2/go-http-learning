package main

import (
	"log/slog"

	"github.com/gofiber/fiber/v3"
)

func handler(c fiber.Ctx) error {
	return c.SendString("Hello, World 👋!")
}

func main() {
	app := fiber.New()
	app.Get("/", handler)
	if err := app.Listen(":8080"); err != nil {
		slog.Error("failed to start server", "error", err)
	}
}

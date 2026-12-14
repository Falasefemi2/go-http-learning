package main

import "github.com/gofiber/fiber/v3"

func newApp() *fiber.App {
	app := fiber.New()
	app.Get("/", func(c fiber.Ctx) error {
		return c.SendString("Hello, World 👋!")
	})
	return app
}

func main() {
	app := newApp()
	app.Listen(":8080")
}

package main

import (
	"log/slog"

	"github.com/go-mizu/mizu"
)

func handler(m *mizu.Ctx) error {
	return m.Text(200, "hello world")
}

func main() {
	app := mizu.New()
	app.Get("/", handler)
	if err := app.Listen(":8080"); err != nil {
		slog.Error("failed to start server", "error", err)
	}
}

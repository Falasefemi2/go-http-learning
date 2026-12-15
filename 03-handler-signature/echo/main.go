package main

import (
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v5"
)

func handler(c *echo.Context) error {
	return c.String(http.StatusOK, "hello,world!")
}

func main() {
	e := echo.New()
	e.GET("/", handler)
	if err := e.Start(":8080"); err != nil {
		slog.Error("failed to start server", "error", err)
	}
}

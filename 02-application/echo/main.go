package main

import (
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func newApp() *echo.Echo {
	e := echo.New()
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())
	e.GET("/", func(c *echo.Context) error {
		return c.String(http.StatusOK, "hello, world!")
	})
	return e
}

func main() {
	e := newApp()
	e.Start(":8080")
}

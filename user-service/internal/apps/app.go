package apps

import (
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func RunServer() {
	// Implementation for running the server goes here
	e := echo.New()
	e.Use(middleware.CORS())

	customValidator := NewCustomValidator()
}

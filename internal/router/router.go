package router

import (
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"otp/internal/handler"
)

// Register attaches the HTTP routes to the Echo instance.
func Register(e *echo.Echo, handlers *handler.Handler) {
	e.Use(middleware.Logger())

	mountPingRoutes(e, handlers.Ping)

	e.POST("/otp/request", handlers.OTP.Request())
	e.POST("/otp/validate", handlers.OTP.Validate())
}

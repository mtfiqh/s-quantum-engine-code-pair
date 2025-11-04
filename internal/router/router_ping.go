package router

import (
	"github.com/labstack/echo/v4"

	"otp/internal/handler/ping"
)

func mountPingRoutes(e *echo.Echo, pingHandler ping.Handler) {
	e.GET("/ping", pingHandler.Ping())
}

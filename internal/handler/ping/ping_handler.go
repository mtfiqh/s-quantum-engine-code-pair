package ping

import (
	"net/http"

	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"
)

// Handler exposes health-related HTTP handlers.
type Handler interface {
	Ping() echo.HandlerFunc
}

type handler struct {
	db *sqlx.DB
}

// NewHandler constructs a ping handler backed by the provided DB.
func NewHandler(db *sqlx.DB) Handler {
	return &handler{db: db}
}

func (h *handler) Ping() echo.HandlerFunc {
	return func(c echo.Context) error {
		if err := h.db.PingContext(c.Request().Context()); err != nil {
			return c.JSON(http.StatusServiceUnavailable, map[string]string{
				"message": "error",
			})
		}

		return c.JSON(http.StatusOK, map[string]string{
			"message": "ok",
		})
	}
}

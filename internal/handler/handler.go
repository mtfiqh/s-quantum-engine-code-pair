package handler

import (
	"github.com/jmoiron/sqlx"
	"otp/internal/handler/otp"
	"otp/internal/handler/ping"
	otpservice "otp/internal/service/otp"
)

// Handler aggregates all HTTP handlers for dependency injection.
type Handler struct {
	Ping ping.Handler
	OTP  otp.Handler
}

// New constructs the handler collection.
func New(db *sqlx.DB, otpService otpservice.Service) *Handler {
	return &Handler{
		Ping: ping.NewHandler(db),
		OTP:  otp.NewHandler(otpService),
	}
}

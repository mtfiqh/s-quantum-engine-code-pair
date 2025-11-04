package otp

import (
	"github.com/pkg/errors"
	"net/http"
	"otp/internal/consts"

	"github.com/labstack/echo/v4"

	"otp/internal/presentation"
	otpservice "otp/internal/service/otp"
)

// Handler exposes OTP-related HTTP handlers.
type Handler interface {
	Request() echo.HandlerFunc
	Validate() echo.HandlerFunc
}

// handler implements the Handler interface.
type handler struct {
	otpService otpservice.Service
}

// NewHandler constructs the OTP handler.
func NewHandler(otpService otpservice.Service) Handler {
	return &handler{otpService: otpService}
}

func (h *handler) Request() echo.HandlerFunc {
	return func(c echo.Context) error {
		ctx := c.Request().Context()

		var req presentation.OTPRequest
		if err := c.Bind(&req); err != nil {
			c.Logger().Warnf("failed to bind OTP request: %v", err)
			return c.JSON(http.StatusUnprocessableEntity, presentation.Response{
				Message: "Invalid Payload",
			})
		}

		resp, err := h.otpService.RequestOTP(ctx, req)
		if err != nil {
			switch errors.Cause(err) {
			case consts.ErrUserNotFound:
				return c.JSON(http.StatusNotFound, presentation.Response{
					Message: "User not found",
				})

			case consts.ErrOTPInCooldown:
				return c.JSON(http.StatusTooManyRequests, presentation.Response{
					Message: errors.Cause(err).Error(),
				})
			}

			return err
		}

		return c.JSON(http.StatusOK, resp)
	}
}

func (h *handler) Validate() echo.HandlerFunc {
	return func(c echo.Context) error {
		ctx := c.Request().Context()

		var req presentation.OTPValidateRequest
		if err := c.Bind(&req); err != nil {
			c.Logger().Warnf("failed to bind OTP request: %v", err)
			return c.JSON(http.StatusUnprocessableEntity, presentation.Response{
				Message: "Invalid Payload",
			})
		}

		valid, err := h.otpService.ValidateOTP(ctx, req)
		if err != nil {
			switch errors.Cause(err) {
			case consts.ErrOTPNotFound:
				return c.JSON(http.StatusNotFound, presentation.Response{
					Message: err.Error(),
					Error:   consts.ErrResponseOTPNotFound,
				})

			case consts.ErrUserNotFound:
				return c.JSON(http.StatusNotFound, presentation.Response{
					Message: "user not found",
				})

			case consts.ErrOTPExpired:
				return c.JSON(http.StatusPreconditionFailed, presentation.Response{
					Message: err.Error(),
				})
			}
			
			return err
		}

		if !valid {
			return c.JSON(http.StatusNotFound, presentation.Response{Message: "OTP Not Found", Error: consts.ErrResponseOTPNotFound})
		}

		return c.JSON(http.StatusOK, presentation.OTPValidateResponse{
			UserID:  req.UserID,
			Message: "OTP validate successfully",
		})
	}
}

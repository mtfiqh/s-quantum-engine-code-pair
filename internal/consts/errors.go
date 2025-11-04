package consts

import "errors"

var (
	ErrOTPNotFound   = errors.New("OTP not found")
	ErrUserNotFound  = errors.New("User not found")
	ErrOTPInCooldown = errors.New("OTP in cooldown")
	ErrOTPExpired    = errors.New("OTP expired")
)

const (
	ErrResponseOTPNotFound = "otp_not_found"
)

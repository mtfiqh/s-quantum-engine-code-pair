package presentation

import validation "github.com/go-ozzo/ozzo-validation"

type (
	OTPRequest struct {
		UserID string `json:"user_id"`
	}

	OTPResponse struct {
		UserID string `json:"user_id"`
		OTP    string `json:"otp"`
	}
)

func (r OTPRequest) Validate() error {
	return validation.ValidateStruct(&r,
		validation.Field(&r.UserID, validation.Required))
}

type (
	OTPValidateRequest struct {
		UserID string `json:"user_id"`
		OTP    string `json:"otp"`
	}

	OTPValidateResponse struct {
		UserID  string `json:"user_id"`
		Message string `json:"message"`
	}
)

func (r OTPValidateRequest) Validate() error {
	return validation.ValidateStruct(&r,
		validation.Field(&r.UserID, validation.Required),
		validation.Field(&r.OTP, validation.Required))
}

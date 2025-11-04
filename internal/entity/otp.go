package entity

import "time"

// OTP represents a one-time-password record persisted in storage.
type OTP struct {
	ID        string    `db:"id"`
	Code      string    `db:"code"`
	UserID    string    `db:"user_id"`
	CreatedAt time.Time `db:"created_at"`
	ExpiredAt time.Time `db:"expired_at"`
	IsActive  bool      `db:"is_active"`
}

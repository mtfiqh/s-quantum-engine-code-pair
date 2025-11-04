package consts

import "time"

const (
	OTPRedisTemplate        = "otp:%s"
	OTPRedisCooldownRequest = "otp:%s:cooldown_request"
	OTPRequestCooldownTTL   = 5 * time.Second
)

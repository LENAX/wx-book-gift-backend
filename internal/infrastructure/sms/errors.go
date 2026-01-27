package sms

import "errors"

var (
	ErrCodeNotFound  = errors.New("验证码不存在")
	ErrCodeExpired   = errors.New("验证码已过期")
	ErrCodeInvalid   = errors.New("验证码错误")
	ErrRateLimit     = errors.New("请求过于频繁，请稍后再试")
	ErrMobileInvalid = errors.New("手机号格式错误")
)

package sms

import (
	"context"
	"fmt"
	"time"
)

// RateLimiter 频率限制器
type RateLimiter struct {
	storage CodeStorage
	config  *RateLimitConfig
}

// RateLimitConfig 频率限制配置
// 注意：当前仅使用 PerMinute，限制一分钟请求一次
// PerHour 和 PerDay 保留用于兼容配置，但不会被使用
type RateLimitConfig struct {
	PerMinute int // 每分钟最多发送次数（当前仅支持1次）
	PerHour   int // 每小时最多发送次数（已废弃，保留用于兼容）
	PerDay    int // 每天最多发送次数（已废弃，保留用于兼容）
}

// NewRateLimiter 创建频率限制器
func NewRateLimiter(storage CodeStorage, config *RateLimitConfig) *RateLimiter {
	return &RateLimiter{
		storage: storage,
		config:  config,
	}
}

// CheckRateLimit 检查频率限制（仅检查1分钟限制）
func (r *RateLimiter) CheckRateLimit(ctx context.Context, mobile, clientIP string) error {
	// 只检查手机号的1分钟限制
	key1min := fmt.Sprintf("mobile:%s:1min", mobile)
	exists, err := r.storage.GetRateLimit(ctx, key1min)
	if err != nil {
		return err
	}
	if exists {
		return ErrRateLimit
	}

	return nil
}

// RecordSend 记录发送（在发送成功后调用，仅记录1分钟限制）
func (r *RateLimiter) RecordSend(ctx context.Context, mobile, clientIP string) error {
	// 只记录手机号的1分钟限制
	key1min := fmt.Sprintf("mobile:%s:1min", mobile)
	_, err := r.storage.IncrRateLimit(ctx, key1min, 1*time.Minute)
	if err != nil {
		return err
	}

	return nil
}

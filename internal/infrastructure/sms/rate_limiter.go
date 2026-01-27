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
type RateLimitConfig struct {
	PerMinute int           // 每分钟最多发送次数
	PerHour   int           // 每小时最多发送次数
	PerDay    int           // 每天最多发送次数
}

// NewRateLimiter 创建频率限制器
func NewRateLimiter(storage CodeStorage, config *RateLimitConfig) *RateLimiter {
	return &RateLimiter{
		storage: storage,
		config:  config,
	}
}

// CheckRateLimit 检查频率限制
func (r *RateLimiter) CheckRateLimit(ctx context.Context, mobile, clientIP string) error {
	now := time.Now()

	// 检查手机号限制
	if err := r.checkMobileLimit(ctx, mobile, now); err != nil {
		return err
	}

	// 检查IP限制
	if err := r.checkIPLimit(ctx, clientIP, now); err != nil {
		return err
	}

	return nil
}

// checkMobileLimit 检查手机号频率限制
func (r *RateLimiter) checkMobileLimit(ctx context.Context, mobile string, now time.Time) error {
	// 1分钟限制
	key1min := fmt.Sprintf("mobile:%s:1min", mobile)
	exists, err := r.storage.GetRateLimit(ctx, key1min)
	if err != nil {
		return err
	}
	if exists {
		return ErrRateLimit
	}

	// 1小时限制：检查当前小时窗口内的计数
	hourWindow := now.Unix() / 3600
	key1hour := fmt.Sprintf("mobile:%s:1hour:%d", mobile, hourWindow)
	exists, err = r.storage.GetRateLimit(ctx, key1hour)
	if err != nil {
		return err
	}
	// 如果标记存在，表示已达到限制
	if exists {
		return ErrRateLimit
	}

	// 24小时限制：检查当前天窗口内的计数
	dayWindow := now.Unix() / 86400
	key24hour := fmt.Sprintf("mobile:%s:24hour:%d", mobile, dayWindow)
	exists, err = r.storage.GetRateLimit(ctx, key24hour)
	if err != nil {
		return err
	}
	// 如果标记存在，表示已达到限制
	if exists {
		return ErrRateLimit
	}

	return nil
}

// checkIPLimit 检查IP频率限制
func (r *RateLimiter) checkIPLimit(ctx context.Context, clientIP string, now time.Time) error {
	// IP限制：1小时内最多10次
	hourWindow := now.Unix() / 3600
	keyIP := fmt.Sprintf("ip:%s:1hour:%d", clientIP, hourWindow)
	count, err := r.storage.GetRateLimitCount(ctx, keyIP)
	if err != nil {
		return err
	}
	if count >= 10 { // IP限制固定为10次/小时
		return ErrRateLimit
	}

	return nil
}

// RecordSend 记录发送（在发送成功后调用）
func (r *RateLimiter) RecordSend(ctx context.Context, mobile, clientIP string) error {
	now := time.Now()

	// 记录手机号发送
	// 1分钟限制计数
	key1min := fmt.Sprintf("mobile:%s:1min", mobile)
	_, err := r.storage.IncrRateLimit(ctx, key1min, 1*time.Minute)
	if err != nil {
		return err
	}

	// 1小时限制计数
	hourWindow := now.Unix() / 3600
	key1hour := fmt.Sprintf("mobile:%s:1hour:%d", mobile, hourWindow)
	_, err = r.storage.IncrRateLimit(ctx, key1hour, 2*time.Hour)
	if err != nil {
		return err
	}

	// 24小时限制计数
	dayWindow := now.Unix() / 86400
	key24hour := fmt.Sprintf("mobile:%s:24hour:%d", mobile, dayWindow)
	_, err = r.storage.IncrRateLimit(ctx, key24hour, 48*time.Hour)
	if err != nil {
		return err
	}

	// 记录IP发送
	keyIP := fmt.Sprintf("ip:%s:1hour:%d", clientIP, hourWindow)
	_, err = r.storage.IncrRateLimit(ctx, keyIP, 2*time.Hour)
	if err != nil {
		return err
	}

	return nil
}

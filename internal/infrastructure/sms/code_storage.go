package sms

import (
	"context"
	"time"
)

// CodeStorage 验证码存储接口
type CodeStorage interface {
	// Set 存储验证码
	Set(ctx context.Context, mobile, code string, expire time.Duration) error
	// Get 获取验证码
	Get(ctx context.Context, mobile string) (string, error)
	// Delete 删除验证码
	Delete(ctx context.Context, mobile string) error
	// SetRateLimit 设置频率限制标记（已废弃，使用IncrRateLimit）
	SetRateLimit(ctx context.Context, key string, expire time.Duration) error
	// GetRateLimit 获取频率限制标记（已废弃，使用GetRateLimitCount）
	GetRateLimit(ctx context.Context, key string) (bool, error)
	// IncrRateLimit 增加频率限制计数，返回增加后的值
	IncrRateLimit(ctx context.Context, key string, expire time.Duration) (int64, error)
	// GetRateLimitCount 获取频率限制计数
	GetRateLimitCount(ctx context.Context, key string) (int64, error)
}

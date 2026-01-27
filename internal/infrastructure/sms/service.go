package sms

import (
	"context"
	"fmt"
	"regexp"
	"time"

	"wx-book-gift/pkg/config"
)

// SMSService 短信服务
type SMSService struct {
	smsProvider SMSProvider
	storage     CodeStorage
	rateLimiter *RateLimiter
	codeExpire  time.Duration
}

// NewSMSService 创建短信服务
func NewSMSService(cfg *config.Config, storage CodeStorage) (*SMSService, error) {
	var smsProvider SMSProvider
	var err error

	switch cfg.SMS.Provider {
	case "aliyun":
		smsProvider, err = NewAliyunSMS(&cfg.SMS.Aliyun)
		if err != nil {
			return nil, fmt.Errorf("创建阿里云短信服务失败: %w", err)
		}
	case "tencent":
		smsProvider, err = NewTencentSMS(&cfg.SMS)
		if err != nil {
			return nil, fmt.Errorf("创建腾讯云短信服务失败: %w", err)
		}
	default:
		return nil, fmt.Errorf("不支持的短信服务提供商: %s，支持: aliyun, tencent", cfg.SMS.Provider)
	}

	rateLimitConfig := &RateLimitConfig{
		PerMinute: cfg.SMS.Code.RateLimit.PerMinute,
		PerHour:   cfg.SMS.Code.RateLimit.PerHour,
		PerDay:    cfg.SMS.Code.RateLimit.PerDay,
	}

	rateLimiter := NewRateLimiter(storage, rateLimitConfig)

	codeExpire := time.Duration(cfg.SMS.Code.ExpireMinutes) * time.Minute

	return &SMSService{
		smsProvider: smsProvider,
		storage:     storage,
		rateLimiter: rateLimiter,
		codeExpire:  codeExpire,
	}, nil
}

// SendCode 发送验证码
func (s *SMSService) SendCode(ctx context.Context, mobile, clientIP string) error {
	// 验证手机号格式
	if !isValidMobile(mobile) {
		return ErrMobileInvalid
	}

	// 检查频率限制
	if err := s.rateLimiter.CheckRateLimit(ctx, mobile, clientIP); err != nil {
		return err
	}

	// 发送短信
	code, err := s.smsProvider.SendCode(mobile)
	if err != nil {
		return err
	}

	// 号码认证服务（如阿里云 dypnsapi）返回空字符串，不需要存储验证码
	// 验证码由服务提供商生成和管理，验证时直接调用服务提供商的验证接口
	if code != "" {
		// 存储验证码（传统短信服务）
		if err := s.storage.Set(ctx, mobile, code, s.codeExpire); err != nil {
			return fmt.Errorf("存储验证码失败: %w", err)
		}
	} else {
		// 号码认证服务：存储一个标记，表示已发送验证码（用于频率限制）
		// 不存储实际验证码，因为验证码由服务提供商管理
		if err := s.storage.Set(ctx, mobile, "SENT", s.codeExpire); err != nil {
			return fmt.Errorf("记录发送状态失败: %w", err)
		}
	}

	// 记录发送（用于频率限制）
	if err := s.rateLimiter.RecordSend(ctx, mobile, clientIP); err != nil {
		// 记录失败不影响发送结果，只记录日志
		// 这里可以添加日志记录
		return fmt.Errorf("记录发送失败: %v", err)
	}

	return nil
}

// VerifyCode 验证验证码
func (s *SMSService) VerifyCode(ctx context.Context, mobile, code string) error {
	// 验证手机号格式
	if !isValidMobile(mobile) {
		return ErrMobileInvalid
	}

	// 检查是否已发送验证码
	storedValue, err := s.storage.Get(ctx, mobile)
	if err == ErrCodeNotFound {
		return ErrCodeNotFound
	}
	if err != nil {
		return fmt.Errorf("获取验证码状态失败: %v", err)
	}

	// 如果是号码认证服务（存储的是 "SENT" 标记）
	if storedValue == "SENT" {
		// 使用服务提供商的验证接口（如阿里云号码认证服务）
		if aliyunSMS, ok := s.smsProvider.(*AliyunSMS); ok {
			if err := aliyunSMS.VerifyCode(mobile, code); err != nil {
				return ErrCodeInvalid
			}
			// 验证成功后删除标记
			if err := s.storage.Delete(ctx, mobile); err != nil {
				// 删除失败不影响验证结果
			}
			return nil
		}
		// 如果不是阿里云号码认证服务，但存储的是 SENT，说明配置有问题
		return fmt.Errorf("验证码服务配置错误")
	}

	// 传统短信服务：比较存储的验证码
	if storedValue != code {
		return ErrCodeInvalid
	}

	// 验证成功后删除验证码（防止重复使用）
	if err := s.storage.Delete(ctx, mobile); err != nil {
		// 删除失败不影响验证结果
	}

	return nil
}

// isValidMobile 验证手机号格式（中国大陆手机号）
func isValidMobile(mobile string) bool {
	// 移除所有非数字字符
	cleaned := ""
	for _, r := range mobile {
		if r >= '0' && r <= '9' {
			cleaned += string(r)
		}
	}

	// 验证是否为11位数字，且以1开头
	matched, _ := regexp.MatchString(`^1[3-9]\d{9}$`, cleaned)
	return matched
}

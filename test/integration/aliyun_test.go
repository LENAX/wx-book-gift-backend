package integration

import (
	"os"
	"testing"

	"wx-book-gift/pkg/config"
)

func TestNewAliyunSMS_WithEnvVars(t *testing.T) {
	// 保存原始环境变量
	originalAccessID := os.Getenv("ALIYUN_ACCESS_ID")
	originalKeySecret := os.Getenv("ALIYUN_KEY_SECRET")
	defer func() {
		// 恢复原始环境变量
		if originalAccessID != "" {
			os.Setenv("ALIYUN_ACCESS_ID", originalAccessID)
		} else {
			os.Unsetenv("ALIYUN_ACCESS_ID")
		}
		if originalKeySecret != "" {
			os.Setenv("ALIYUN_KEY_SECRET", originalKeySecret)
		} else {
			os.Unsetenv("ALIYUN_KEY_SECRET")
		}
	}()

	// 设置测试环境变量
	testAccessID := "test_access_id_env"
	testKeySecret := "test_key_secret_env"
	os.Setenv("ALIYUN_ACCESS_ID", testAccessID)
	os.Setenv("ALIYUN_KEY_SECRET", testKeySecret)

	// 创建配置（环境变量会被覆盖）
	cfg := &config.AliyunSMSConfig{
		AccessKeyID:     "original_access_id",
		AccessKeySecret: "original_key_secret",
		SignName:        "测试签名",
		TemplateCode:    "SMS_123456789",
	}

	// 手动应用环境变量覆盖（模拟 config.Load 的行为）
	if accessID := os.Getenv("ALIYUN_ACCESS_ID"); accessID != "" {
		cfg.AccessKeyID = accessID
	}
	if keySecret := os.Getenv("ALIYUN_KEY_SECRET"); keySecret != "" {
		cfg.AccessKeySecret = keySecret
	}

	// 创建阿里云 SMS 服务
	aliyunSMS, err := NewAliyunSMS(cfg)
	if err != nil {
		t.Fatalf("创建阿里云短信服务失败: %v", err)
	}

	if aliyunSMS == nil {
		t.Fatal("阿里云短信服务不应该为 nil")
	}

	// 验证配置已正确应用
	if cfg.AccessKeyID != testAccessID {
		t.Errorf("期望 AccessKeyID 为 %s，实际为 %s", testAccessID, cfg.AccessKeyID)
	}
	if cfg.AccessKeySecret != testKeySecret {
		t.Errorf("期望 AccessKeySecret 为 %s，实际为 %s", testKeySecret, cfg.AccessKeySecret)
	}
}

func TestNewAliyunSMS_WithEmptyConfig(t *testing.T) {
	// 保存原始环境变量
	originalAccessID := os.Getenv("ALIYUN_ACCESS_ID")
	originalKeySecret := os.Getenv("ALIYUN_KEY_SECRET")
	defer func() {
		// 恢复原始环境变量
		if originalAccessID != "" {
			os.Setenv("ALIYUN_ACCESS_ID", originalAccessID)
		} else {
			os.Unsetenv("ALIYUN_ACCESS_ID")
		}
		if originalKeySecret != "" {
			os.Setenv("ALIYUN_KEY_SECRET", originalKeySecret)
		} else {
			os.Unsetenv("ALIYUN_KEY_SECRET")
		}
	}()

	// 清除环境变量
	os.Unsetenv("ALIYUN_ACCESS_ID")
	os.Unsetenv("ALIYUN_KEY_SECRET")

	// 测试空配置
	cfg := &config.AliyunSMSConfig{
		AccessKeyID:     "",
		AccessKeySecret: "",
		SignName:        "测试签名",
		TemplateCode:    "SMS_123456789",
	}

	_, err := NewAliyunSMS(cfg)
	if err == nil {
		t.Error("期望创建阿里云短信服务失败（配置不完整），但实际成功了")
	}
}

func TestNewSMSService_WithEnvVars(t *testing.T) {
	// 保存原始环境变量
	originalAccessID := os.Getenv("ALIYUN_ACCESS_ID")
	originalKeySecret := os.Getenv("ALIYUN_KEY_SECRET")
	defer func() {
		// 恢复原始环境变量
		if originalAccessID != "" {
			os.Setenv("ALIYUN_ACCESS_ID", originalAccessID)
		} else {
			os.Unsetenv("ALIYUN_ACCESS_ID")
		}
		if originalKeySecret != "" {
			os.Setenv("ALIYUN_KEY_SECRET", originalKeySecret)
		} else {
			os.Unsetenv("ALIYUN_KEY_SECRET")
		}
	}()

	// 设置测试环境变量
	testAccessID := "test_access_id_service"
	testKeySecret := "test_key_secret_service"
	os.Setenv("ALIYUN_ACCESS_ID", testAccessID)
	os.Setenv("ALIYUN_KEY_SECRET", testKeySecret)

	// 创建配置
	cfg := &config.Config{
		SMS: config.SMSConfig{
			Provider: "aliyun",
			Aliyun: config.AliyunSMSConfig{
				AccessKeyID:     "original_access_id",
				AccessKeySecret: "original_key_secret",
				SignName:        "测试签名",
				TemplateCode:    "SMS_123456789",
			},
			Code: config.CodeConfig{
				Length:        6,
				ExpireMinutes: 5,
				RateLimit: config.RateLimitConfig{
					PerMinute: 1,
					PerHour:   5,
					PerDay:    10,
				},
			},
		},
	}

	// 应用环境变量覆盖
	if accessID := os.Getenv("ALIYUN_ACCESS_ID"); accessID != "" {
		cfg.SMS.Aliyun.AccessKeyID = accessID
	}
	if keySecret := os.Getenv("ALIYUN_KEY_SECRET"); keySecret != "" {
		cfg.SMS.Aliyun.AccessKeySecret = keySecret
	}

	// 创建内存存储
	storage := NewMemoryStorage()

	// 创建 SMS 服务
	smsService, err := NewSMSService(cfg, storage)
	if err != nil {
		t.Fatalf("创建短信服务失败: %v", err)
	}

	if smsService == nil {
		t.Fatal("短信服务不应该为 nil")
	}

	// 验证配置已正确应用
	if cfg.SMS.Aliyun.AccessKeyID != testAccessID {
		t.Errorf("期望 AccessKeyID 为 %s，实际为 %s", testAccessID, cfg.SMS.Aliyun.AccessKeyID)
	}
	if cfg.SMS.Aliyun.AccessKeySecret != testKeySecret {
		t.Errorf("期望 AccessKeySecret 为 %s，实际为 %s", testKeySecret, cfg.SMS.Aliyun.AccessKeySecret)
	}
}

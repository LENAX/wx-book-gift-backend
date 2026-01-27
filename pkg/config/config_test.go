package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad_WithEnvOverrides(t *testing.T) {
	// 创建临时配置文件目录
	tmpDir := t.TempDir()
	configDir := filepath.Join(tmpDir, "config")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		t.Fatalf("创建配置目录失败: %v", err)
	}

	// 创建临时配置文件
	configFile := filepath.Join(configDir, "test.yaml")
	configContent := `
server:
  port: 8080
  mode: debug
database:
  type: sqlite
  sqlite:
    path: ./data/test.db
sms:
  provider: aliyun
  aliyun:
    access_key_id: "original_access_id"
    access_key_secret: "original_key_secret"
    sign_name: "测试签名"
    template_code: "SMS_123456789"
  code:
    length: 6
    expire_minutes: 5
    rate_limit:
      per_minute: 1
      per_hour: 5
      per_day: 10
`
	if err := os.WriteFile(configFile, []byte(configContent), 0644); err != nil {
		t.Fatalf("创建配置文件失败: %v", err)
	}

	// 保存原始工作目录
	originalWd, _ := os.Getwd()
	defer os.Chdir(originalWd)

	// 切换到临时目录
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("切换工作目录失败: %v", err)
	}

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
	testAccessID := "test_access_id_from_env"
	testKeySecret := "test_key_secret_from_env"
	os.Setenv("ALIYUN_ACCESS_ID", testAccessID)
	os.Setenv("ALIYUN_KEY_SECRET", testKeySecret)

	// 加载配置
	cfg, err := Load("test")
	if err != nil {
		t.Fatalf("加载配置失败: %v", err)
	}

	// 验证环境变量覆盖了 YAML 配置
	if cfg.SMS.Aliyun.AccessKeyID != testAccessID {
		t.Errorf("期望 AccessKeyID 为 %s，实际为 %s", testAccessID, cfg.SMS.Aliyun.AccessKeyID)
	}
	if cfg.SMS.Aliyun.AccessKeySecret != testKeySecret {
		t.Errorf("期望 AccessKeySecret 为 %s，实际为 %s", testKeySecret, cfg.SMS.Aliyun.AccessKeySecret)
	}
	// 验证其他配置项没有被影响
	if cfg.SMS.Aliyun.SignName != "测试签名" {
		t.Errorf("期望 SignName 为 测试签名，实际为 %s", cfg.SMS.Aliyun.SignName)
	}
}

func TestLoad_WithoutEnvOverrides(t *testing.T) {
	// 创建临时配置文件目录
	tmpDir := t.TempDir()
	configDir := filepath.Join(tmpDir, "config")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		t.Fatalf("创建配置目录失败: %v", err)
	}

	// 创建临时配置文件
	configFile := filepath.Join(configDir, "test.yaml")
	configContent := `
server:
  port: 8080
  mode: debug
database:
  type: sqlite
  sqlite:
    path: ./data/test.db
sms:
  provider: aliyun
  aliyun:
    access_key_id: "original_access_id"
    access_key_secret: "original_key_secret"
    sign_name: "测试签名"
    template_code: "SMS_123456789"
  code:
    length: 6
    expire_minutes: 5
    rate_limit:
      per_minute: 1
      per_hour: 5
      per_day: 10
`
	if err := os.WriteFile(configFile, []byte(configContent), 0644); err != nil {
		t.Fatalf("创建配置文件失败: %v", err)
	}

	// 保存原始工作目录
	originalWd, _ := os.Getwd()
	defer os.Chdir(originalWd)

	// 切换到临时目录
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("切换工作目录失败: %v", err)
	}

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

	// 加载配置
	cfg, err := Load("test")
	if err != nil {
		t.Fatalf("加载配置失败: %v", err)
	}

	// 验证使用 YAML 配置
	if cfg == nil {
		t.Fatal("配置不应该为 nil")
	}
	if cfg.SMS.Aliyun.AccessKeyID != "original_access_id" {
		t.Errorf("期望 AccessKeyID 为 original_access_id，实际为 %s", cfg.SMS.Aliyun.AccessKeyID)
	}
	if cfg.SMS.Aliyun.AccessKeySecret != "original_key_secret" {
		t.Errorf("期望 AccessKeySecret 为 original_key_secret，实际为 %s", cfg.SMS.Aliyun.AccessKeySecret)
	}
}

func TestApplyEnvOverrides_PartialOverride(t *testing.T) {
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

	// 只设置 AccessID，不设置 KeySecret
	testAccessID := "test_access_id_partial"
	os.Setenv("ALIYUN_ACCESS_ID", testAccessID)
	os.Unsetenv("ALIYUN_KEY_SECRET")

	cfg := &Config{
		SMS: SMSConfig{
			Aliyun: AliyunSMSConfig{
				AccessKeyID:     "original_access_id",
				AccessKeySecret: "original_key_secret",
			},
		},
	}

	applyEnvOverrides(cfg)

	// 验证只有 AccessID 被覆盖
	if cfg.SMS.Aliyun.AccessKeyID != testAccessID {
		t.Errorf("期望 AccessKeyID 为 %s，实际为 %s", testAccessID, cfg.SMS.Aliyun.AccessKeyID)
	}
	// KeySecret 应该保持原值
	if cfg.SMS.Aliyun.AccessKeySecret != "original_key_secret" {
		t.Errorf("期望 AccessKeySecret 保持原值 original_key_secret，实际为 %s", cfg.SMS.Aliyun.AccessKeySecret)
	}
}

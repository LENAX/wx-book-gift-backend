//go:build integration
// +build integration

package sms

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	"testing"

	"wx-book-gift/pkg/config"
)

// TestAliyunSMS_RealSend 真实短信发送测试
// 使用方法：
//
//  1. 设置环境变量：
//     export ALIYUN_ACCESS_ID="your_access_id"
//     export ALIYUN_KEY_SECRET="your_key_secret"
//     export ALIYUN_SMS_SIGN_NAME="your_sign_name"
//     export ALIYUN_SMS_TEMPLATE_CODE="your_template_code"
//     export TEST_MOBILE="13800138000"  # 测试手机号（可选，默认使用环境变量）
//
//  2. 运行测试：
//     go test -tags=integration -v ./internal/infrastructure/sms -run TestAliyunSMS_RealSend
//
//     注意：此测试会真实发送短信，请谨慎使用，避免频繁发送造成费用
func TestAliyunSMS_RealSend(t *testing.T) {
	// 检查是否设置了必要的环境变量
	accessID := os.Getenv("ALIYUN_ACCESS_ID")
	keySecret := os.Getenv("ALIYUN_KEY_SECRET")
	signName := os.Getenv("ALIYUN_SMS_SIGN_NAME")
	templateCode := os.Getenv("ALIYUN_SMS_TEMPLATE_CODE")
	testMobile := os.Getenv("TEST_MOBILE")

	// 如果环境变量未设置，跳过测试
	if accessID == "" || keySecret == "" {
		t.Skip("跳过真实短信发送测试：未设置 ALIYUN_ACCESS_ID 或 ALIYUN_KEY_SECRET 环境变量")
	}

	if templateCode == "" {
		t.Skip("跳过真实短信发送测试：未设置 ALIYUN_SMS_TEMPLATE_CODE 环境变量")
	}

	if testMobile == "" {
		t.Skip("跳过真实短信发送测试：未设置 TEST_MOBILE 环境变量（测试手机号）")
	}

	// signName 可以为空，但会尝试使用空值（可能会失败，但可以看到具体错误）
	if signName == "" {
		t.Logf("警告：ALIYUN_SMS_SIGN_NAME 未设置，将使用空值（可能会失败）")
	}

	// 创建配置
	cfg := &config.AliyunSMSConfig{
		AccessKeyID:     accessID,
		AccessKeySecret: keySecret,
		SignName:        signName,
		TemplateCode:    templateCode,
	}

	// 创建阿里云 SMS 服务
	aliyunSMS, err := NewAliyunSMS(cfg)
	if err != nil {
		t.Fatalf("创建阿里云短信服务失败: %v", err)
	}

	// 发送验证码
	t.Logf("正在向手机号 %s 发送验证码...", testMobile)
	code, err := aliyunSMS.SendCode(testMobile)
	if err != nil {
		t.Fatalf("发送短信失败: %v", err)
	}

	t.Logf("短信发送成功！验证码: %s", code)
	t.Logf("请检查手机 %s 是否收到验证码短信", testMobile)
}

// TestAliyunSMS_RealSendFromConfig 从配置文件加载配置并发送真实短信测试
// 使用方法：
//  1. 确保 config/dev.yaml 中已配置正确的阿里云短信参数
//  2. 设置环境变量（可选，会覆盖配置文件）：
//     export ALIYUN_ACCESS_ID="your_access_id"  # 可选
//     export ALIYUN_KEY_SECRET="your_key_secret"  # 可选
//     export TEST_MOBILE="13800138000"  # 测试手机号（必需）
//  3. 运行测试（需要在项目根目录运行）：
//     cd /path/to/wx-book-gift-backend
//     go test -tags=integration -v ./internal/infrastructure/sms -run TestAliyunSMS_RealSendFromConfig
func TestAliyunSMS_RealSendFromConfig(t *testing.T) {
	// 检查测试手机号
	testMobile := os.Getenv("TEST_MOBILE")
	if testMobile == "" {
		t.Skip("跳过测试：未设置 TEST_MOBILE 环境变量（测试手机号）")
	}

	// 切换到项目根目录（从 internal/infrastructure/sms 向上4级）
	originalWd, _ := os.Getwd()
	defer os.Chdir(originalWd)

	// 尝试找到项目根目录（包含 config 目录的目录）
	wd := originalWd
	for i := 0; i < 5; i++ {
		if _, err := os.Stat(wd + "/config"); err == nil {
			os.Chdir(wd)
			break
		}
		wd = wd + "/.."
	}

	// 加载配置文件
	cfg, err := config.Load("dev")
	if err != nil {
		t.Fatalf("加载配置文件失败: %v (当前工作目录: %s)", err, wd)
	}

	// 检查配置是否完整
	if cfg.SMS.Aliyun.AccessKeyID == "" || cfg.SMS.Aliyun.AccessKeySecret == "" {
		t.Skip("跳过测试：配置文件中未设置 ALIYUN_ACCESS_ID 或 ALIYUN_KEY_SECRET")
	}

	if cfg.SMS.Aliyun.SignName == "" || cfg.SMS.Aliyun.TemplateCode == "" {
		t.Skip("跳过测试：配置文件中未设置 sign_name 或 template_code")
	}

	t.Logf("使用配置文件中的配置：")
	t.Logf("  AccessKeyID: %s", cfg.SMS.Aliyun.AccessKeyID)
	t.Logf("  SignName: %s", cfg.SMS.Aliyun.SignName)
	t.Logf("  TemplateCode: %s", cfg.SMS.Aliyun.TemplateCode)
	t.Logf("  测试手机号: %s", testMobile)

	// 创建阿里云 SMS 服务
	aliyunSMS, err := NewAliyunSMS(&cfg.SMS.Aliyun)
	if err != nil {
		t.Fatalf("创建阿里云短信服务失败: %v", err)
	}

	// 发送验证码
	t.Logf("正在向手机号 %s 发送验证码...", testMobile)
	code, err := aliyunSMS.SendCode(testMobile)
	if err != nil {
		t.Fatalf("发送短信失败: %v", err)
	}

	t.Logf("短信发送成功！验证码: %s", code)
	t.Logf("请检查手机 %s 是否收到验证码短信", testMobile)
}

// TestSMSService_RealSend 使用完整的 SMS 服务进行真实发送测试
// 使用方法：
//  1. 设置环境变量（同上）
//  2. 运行测试：
//     go test -tags=integration -v ./internal/infrastructure/sms -run TestSMSService_RealSend
func TestSMSService_RealSend(t *testing.T) {
	// 检查是否设置了必要的环境变量
	accessID := os.Getenv("ALIYUN_ACCESS_ID")
	keySecret := os.Getenv("ALIYUN_KEY_SECRET")
	signName := os.Getenv("ALIYUN_SMS_SIGN_NAME")
	templateCode := os.Getenv("ALIYUN_SMS_TEMPLATE_CODE")
	testMobile := os.Getenv("TEST_MOBILE")

	// 如果环境变量未设置，跳过测试
	if accessID == "" || keySecret == "" {
		t.Skip("跳过真实短信发送测试：未设置 ALIYUN_ACCESS_ID 或 ALIYUN_KEY_SECRET 环境变量")
	}

	if templateCode == "" {
		t.Skip("跳过真实短信发送测试：未设置 ALIYUN_SMS_TEMPLATE_CODE 环境变量")
	}

	if testMobile == "" {
		t.Skip("跳过真实短信发送测试：未设置 TEST_MOBILE 环境变量（测试手机号）")
	}

	// signName 可以为空，但会尝试使用空值（可能会失败，但可以看到具体错误）
	if signName == "" {
		t.Logf("警告：ALIYUN_SMS_SIGN_NAME 未设置，将使用空值（可能会失败）")
	}

	// 创建完整配置
	cfg := &config.Config{
		SMS: config.SMSConfig{
			Provider: "aliyun",
			Aliyun: config.AliyunSMSConfig{
				AccessKeyID:     accessID,
				AccessKeySecret: keySecret,
				SignName:        signName,
				TemplateCode:    templateCode,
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

	// 创建内存存储
	storage := NewMemoryStorage()

	// 创建 SMS 服务
	smsService, err := NewSMSService(cfg, storage)
	if err != nil {
		t.Fatalf("创建短信服务失败: %v", err)
	}

	// 发送验证码（包含频率限制和存储）
	ctx := context.Background()
	testIP := "127.0.0.1"

	t.Logf("正在向手机号 %s 发送验证码（使用完整 SMS 服务）...", testMobile)
	err = smsService.SendCode(ctx, testMobile, testIP)
	if err != nil {
		t.Fatalf("发送短信失败: %v", err)
	}

	// 验证验证码是否已存储
	// 号码认证服务不存储实际验证码，只存储 "SENT" 标记
	storedValue, err := storage.Get(ctx, testMobile)
	if err != nil {
		t.Fatalf("获取存储状态失败: %v", err)
	}

	if storedValue == "SENT" {
		t.Logf("短信发送成功！验证码已由阿里云生成并发送")
		t.Logf("请检查手机 %s 是否收到验证码短信", testMobile)
		t.Logf("注意：号码认证服务的验证码由阿里云生成，需要使用阿里云验证接口验证")
	} else {
		t.Logf("短信发送成功！验证码已存储: %s", storedValue)
		t.Logf("请检查手机 %s 是否收到验证码短信", testMobile)

		// 测试验证码验证功能（传统短信服务）
		err = smsService.VerifyCode(ctx, testMobile, storedValue)
		if err != nil {
			t.Errorf("验证验证码失败: %v", err)
		} else {
			t.Logf("验证码验证成功！")
		}

		// 验证验证码是否已被删除（防止重复使用）
		_, err = storage.Get(ctx, testMobile)
		if err != ErrCodeNotFound {
			t.Errorf("期望验证码已被删除，但实际仍存在")
		} else {
			t.Logf("验证码已正确删除（防止重复使用）")
		}
	}
}

// TestAliyunSMS_VerifyCode 测试验证码验证功能
// 使用方法：
//  1. 先运行 TestAliyunSMS_RealSendFromConfig 发送验证码
//  2. 获取手机收到的验证码
//  3. 设置环境变量：
//     export TEST_MOBILE="19925190993"
//     export TEST_VERIFY_CODE="7973"  # 从手机短信中获取的验证码
//  4. 运行测试：
//     go test -tags=integration -v ./internal/infrastructure/sms -run TestAliyunSMS_VerifyCode
func TestAliyunSMS_VerifyCode(t *testing.T) {
	testMobile := os.Getenv("TEST_MOBILE")
	testCode := os.Getenv("TEST_VERIFY_CODE")

	if testMobile == "" {
		t.Skip("跳过测试：未设置 TEST_MOBILE 环境变量")
	}
	if testCode == "" {
		t.Skip("跳过测试：未设置 TEST_VERIFY_CODE 环境变量（请从手机短信中获取验证码）")
	}

	// 切换到项目根目录
	originalWd, _ := os.Getwd()
	defer os.Chdir(originalWd)

	wd := originalWd
	for i := 0; i < 5; i++ {
		if _, err := os.Stat(wd + "/config"); err == nil {
			os.Chdir(wd)
			break
		}
		wd = wd + "/.."
	}

	// 加载配置文件
	cfg, err := config.Load("dev")
	if err != nil {
		t.Fatalf("加载配置文件失败: %v", err)
	}

	// 创建阿里云 SMS 服务
	aliyunSMS, err := NewAliyunSMS(&cfg.SMS.Aliyun)
	if err != nil {
		t.Fatalf("创建阿里云短信服务失败: %v", err)
	}

	// 验证验证码
	t.Logf("正在验证手机号 %s 的验证码 %s...", testMobile, testCode)
	err = aliyunSMS.VerifyCode(testMobile, testCode)
	if err != nil {
		t.Fatalf("验证验证码失败: %v", err)
	}

	t.Logf("验证码验证成功！")
}

// TestAliyunSMS_SendAndVerify 交互式号码认证流程测试（发送+等待输入+验证）
// 使用方法：
//  1. 设置环境变量：
//     export TEST_MOBILE="19925190993"
//  2. 运行测试：
//     go test -tags=integration -v ./internal/infrastructure/sms -run TestAliyunSMS_SendAndVerify
//  3. 测试会发送验证码，然后在终端等待你输入收到的验证码
func TestAliyunSMS_SendAndVerify(t *testing.T) {
	testMobile := os.Getenv("TEST_MOBILE")
	if testMobile == "" {
		t.Skip("跳过测试：未设置 TEST_MOBILE 环境变量")
	}

	// 切换到项目根目录
	originalWd, _ := os.Getwd()
	defer os.Chdir(originalWd)

	wd := originalWd
	for i := 0; i < 5; i++ {
		if _, err := os.Stat(wd + "/config"); err == nil {
			os.Chdir(wd)
			break
		}
		wd = wd + "/.."
	}

	// 加载配置文件
	cfg, err := config.Load("dev")
	if err != nil {
		t.Fatalf("加载配置文件失败: %v", err)
	}

	// 创建阿里云 SMS 服务
	aliyunSMS, err := NewAliyunSMS(&cfg.SMS.Aliyun)
	if err != nil {
		t.Fatalf("创建阿里云短信服务失败: %v", err)
	}

	// 步骤1：发送验证码
	t.Logf("========== 步骤1：发送验证码 ==========")
	t.Logf("正在向手机号 %s 发送验证码...", testMobile)
	code, err := aliyunSMS.SendCode(testMobile)
	if err != nil {
		t.Fatalf("发送验证码失败: %v", err)
	}

	if code != "" {
		t.Logf("短信发送成功！验证码: %s", code)
	} else {
		t.Logf("短信发送成功！验证码已由阿里云生成并发送")
	}
	t.Logf("请检查手机 %s 是否收到验证码短信", testMobile)
	t.Logf("")

	// 步骤2：等待用户输入验证码
	t.Logf("========== 步骤2：等待输入验证码 ==========")
	t.Logf("请在终端中输入手机收到的验证码，然后按回车键...")
	fmt.Print("\n>>> 请输入验证码: ")
	
	// 使用 bufio.Reader 从标准输入读取
	reader := bufio.NewReader(os.Stdin)
	verifyCode, err := reader.ReadString('\n')
	if err != nil {
		// 如果读取失败，尝试从环境变量获取（用于自动化测试）
		verifyCode = os.Getenv("TEST_VERIFY_CODE")
		if verifyCode == "" {
			t.Fatalf("读取验证码失败: %v (提示：可以设置 TEST_VERIFY_CODE 环境变量)", err)
		}
		t.Logf("从环境变量 TEST_VERIFY_CODE 获取验证码")
	} else {
		// 清理输入（移除换行符和空格）
		verifyCode = strings.TrimSpace(verifyCode)
	}
	
	if verifyCode == "" {
		t.Fatal("验证码不能为空")
	}

	t.Logf("收到验证码: %s", verifyCode)
	t.Logf("")

	// 步骤3：验证验证码
	t.Logf("========== 步骤3：验证验证码 ==========")
	t.Logf("正在验证手机号 %s 的验证码 %s...", testMobile, verifyCode)
	err = aliyunSMS.VerifyCode(testMobile, verifyCode)
	if err != nil {
		t.Fatalf("❌ 验证验证码失败: %v", err)
	}

	t.Logf("✅ 验证码验证成功！")
	t.Logf("")
	t.Logf("========== 测试完成 ==========")
	t.Logf("结论：号码认证服务工作正常，已成功发送并验证验证码")
}

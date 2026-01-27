package sms

import (
	"encoding/json"
	"fmt"

	"wx-book-gift/pkg/config"

	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	dypnsapi "github.com/alibabacloud-go/dypnsapi-20170525/v3/client"
	"github.com/alibabacloud-go/tea/tea"
)

// AliyunSMS 阿里云号码认证服务
type AliyunSMS struct {
	client       *dypnsapi.Client
	signName     string
	templateCode string
}

// NewAliyunSMS 创建阿里云号码认证服务
func NewAliyunSMS(cfg *config.AliyunSMSConfig) (*AliyunSMS, error) {
	if cfg.AccessKeyID == "" || cfg.AccessKeySecret == "" {
		return nil, fmt.Errorf("阿里云号码认证配置不完整")
	}

	openapiConfig := &openapi.Config{
		AccessKeyId:     tea.String(cfg.AccessKeyID),
		AccessKeySecret: tea.String(cfg.AccessKeySecret),
		Endpoint:        tea.String("dypnsapi.aliyuncs.com"),
	}

	client, err := dypnsapi.NewClient(openapiConfig)
	if err != nil {
		return nil, fmt.Errorf("创建阿里云号码认证客户端失败: %w", err)
	}

	return &AliyunSMS{
		client:       client,
		signName:     cfg.SignName,
		templateCode: cfg.TemplateCode,
	}, nil
}

// SendCode 发送验证码
// 注意：号码认证服务由阿里云自动生成验证码，此方法返回空字符串
// 验证码需要通过 VerifyCode 方法调用阿里云接口进行验证
func (a *AliyunSMS) SendCode(mobile string) (string, error) {
	// 格式化手机号（阿里云只需要11位数字）
	formattedMobile := formatMobileForAliyun(mobile)

	// 构建模板参数（号码认证服务的格式：{"code":"##code##","min":"5"}）
	// 注意：号码认证服务使用 ##code## 作为占位符，系统会自动替换为实际验证码
	templateParam := map[string]string{
		"code": "##code##", // 号码认证服务会自动替换为实际验证码
		"min":  "5",        // 验证码有效期（分钟）
	}
	paramBytes, err := json.Marshal(templateParam)
	if err != nil {
		return "", fmt.Errorf("构建模板参数失败: %w", err)
	}

	// 创建请求（使用号码认证服务的 SendSmsVerifyCode 方法）
	request := &dypnsapi.SendSmsVerifyCodeRequest{
		PhoneNumber:   tea.String(formattedMobile),
		SignName:      tea.String(a.signName),
		TemplateCode:  tea.String(a.templateCode),
		TemplateParam: tea.String(string(paramBytes)),
	}

	// 发送验证码
	response, err := a.client.SendSmsVerifyCode(request)
	if err != nil {
		return "", fmt.Errorf("发送验证码失败: %w", err)
	}

	// 检查响应
	if response.Body == nil {
		return "", fmt.Errorf("验证码发送响应异常")
	}

	if response.Body.Code == nil || *response.Body.Code != "OK" {
		message := ""
		if response.Body.Message != nil {
			message = *response.Body.Message
		}
		return "", fmt.Errorf("验证码发送失败: %s - %s", tea.StringValue(response.Body.Code), message)
	}

	// 号码认证服务由阿里云生成验证码，不返回我们生成的验证码
	// 返回空字符串表示成功发送，验证需要通过 VerifyCode 方法
	return "", nil
}

// VerifyCode 验证验证码（号码认证服务专用）
// 调用阿里云的 CheckSmsVerifyCode 接口验证用户输入的验证码
func (a *AliyunSMS) VerifyCode(mobile, code string) error {
	// 格式化手机号
	formattedMobile := formatMobileForAliyun(mobile)

	// 创建验证请求
	request := &dypnsapi.CheckSmsVerifyCodeRequest{
		PhoneNumber: tea.String(formattedMobile),
		VerifyCode:  tea.String(code),
		CountryCode: tea.String("86"), // 中国区号
	}

	// 调用验证接口
	response, err := a.client.CheckSmsVerifyCode(request)
	if err != nil {
		return fmt.Errorf("验证验证码失败: %w", err)
	}

	// 检查响应
	if response.Body == nil {
		return fmt.Errorf("验证码验证响应异常")
	}

	// 检查验证结果
	// 如果 Code 为 "OK" 表示验证成功
	if response.Body.Code == nil || *response.Body.Code != "OK" {
		message := ""
		if response.Body.Message != nil {
			message = *response.Body.Message
		}
		return fmt.Errorf("验证码错误: %s - %s", tea.StringValue(response.Body.Code), message)
	}

	return nil
}

// formatMobileForAliyun 格式化手机号（阿里云只需要11位数字）
func formatMobileForAliyun(mobile string) string {
	// 移除所有非数字字符
	cleaned := ""
	for _, r := range mobile {
		if r >= '0' && r <= '9' {
			cleaned += string(r)
		}
	}

	// 如果是11位数字，直接返回
	if len(cleaned) == 11 {
		return cleaned
	}

	// 如果超过11位，可能是包含国家码，提取后11位
	if len(cleaned) > 11 {
		return cleaned[len(cleaned)-11:]
	}

	return cleaned
}

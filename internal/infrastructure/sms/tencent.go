package sms

import (
	"fmt"

	"wx-book-gift/pkg/config"

	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/profile"
	tencentsms "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/sms/v20210111"
)

// TencentSMS 腾讯云短信服务
type TencentSMS struct {
	client     *tencentsms.Client
	signName   string
	templateID string
	sdkAppID   string
}

// NewTencentSMS 创建腾讯云短信服务
func NewTencentSMS(cfg *config.SMSConfig) (*TencentSMS, error) {
	if cfg.Tencent.SecretID == "" || cfg.Tencent.SecretKey == "" {
		return nil, fmt.Errorf("腾讯云短信配置不完整")
	}

	credential := common.NewCredential(cfg.Tencent.SecretID, cfg.Tencent.SecretKey)
	cpf := profile.NewClientProfile()
	cpf.HttpProfile.Endpoint = "sms.tencentcloudapi.com"

	// 默认使用广州地域，可根据需要修改
	region := "ap-guangzhou"
	if cfg.Tencent.Region != "" {
		region = cfg.Tencent.Region
	}

	client, err := tencentsms.NewClient(credential, region, cpf)
	if err != nil {
		return nil, fmt.Errorf("创建腾讯云短信客户端失败: %w", err)
	}

	return &TencentSMS{
		client:     client,
		signName:   cfg.Tencent.SignName,
		templateID: cfg.Tencent.TemplateID,
		sdkAppID:   cfg.Tencent.SdkAppID,
	}, nil
}

// SendCode 发送验证码
func (t *TencentSMS) SendCode(mobile string) (string, error) {
	// 生成6位数字验证码
	code := generateCode(6)

	// 格式化手机号（E.164格式）
	formattedMobile := formatMobile(mobile)

	// 创建请求
	request := tencentsms.NewSendSmsRequest()
	request.PhoneNumberSet = common.StringPtrs([]string{formattedMobile})
	request.SignName = common.StringPtr(t.signName)
	request.TemplateId = common.StringPtr(t.templateID)
	request.TemplateParamSet = common.StringPtrs([]string{code})
	request.SmsSdkAppId = common.StringPtr(t.sdkAppID)

	// 发送短信
	response, err := t.client.SendSms(request)
	if err != nil {
		return "", fmt.Errorf("发送短信失败: %w", err)
	}

	// 检查响应
	if response.Response == nil || len(response.Response.SendStatusSet) == 0 {
		return "", fmt.Errorf("短信发送响应异常")
	}

	status := response.Response.SendStatusSet[0]
	if *status.Code != "Ok" {
		return "", fmt.Errorf("短信发送失败: %s", *status.Message)
	}

	return code, nil
}

// formatMobile 格式化手机号为E.164格式
func formatMobile(mobile string) string {
	// 移除所有非数字字符
	cleaned := ""
	for _, r := range mobile {
		if r >= '0' && r <= '9' {
			cleaned += string(r)
		}
	}

	// 如果是11位数字，添加+86前缀
	if len(cleaned) == 11 {
		return "+86" + cleaned
	}

	// 如果已经包含国家码，直接返回
	if len(cleaned) > 11 {
		return "+" + cleaned
	}

	// 默认添加+86
	return "+86" + cleaned
}

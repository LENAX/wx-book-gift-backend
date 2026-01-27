package sms

// SMSProvider 短信服务提供商接口
type SMSProvider interface {
	// SendCode 发送验证码，返回生成的验证码和错误
	SendCode(mobile string) (string, error)
}

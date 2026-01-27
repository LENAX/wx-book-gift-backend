# 短信服务集成测试说明

## 真实短信发送测试

本目录包含真实短信发送的集成测试，用于验证阿里云短信服务的配置和功能。

## 前置要求

1. 已配置阿里云短信服务
2. 已获取以下信息：
   - AccessKey ID
   - AccessKey Secret
   - 短信签名（SignName）
   - 短信模板 CODE（TemplateCode）
   - 测试手机号（用于接收验证码）

## 使用方法

### 1. 设置环境变量

```bash
export ALIYUN_ACCESS_ID="your_access_id"
export ALIYUN_KEY_SECRET="your_key_secret"
export ALIYUN_SMS_SIGN_NAME="your_sign_name"
export ALIYUN_SMS_TEMPLATE_CODE="your_template_code"
export TEST_MOBILE="13800138000"  # 测试手机号
```

### 2. 运行测试

#### 测试1：仅测试阿里云 SMS Provider（直接发送）

```bash
go test -tags=integration -v ./internal/infrastructure/sms -run TestAliyunSMS_RealSend
```

此测试会：
- 创建阿里云 SMS 客户端
- 直接调用 `SendCode` 方法发送验证码
- 返回生成的验证码

#### 测试2：测试完整的 SMS Service（包含频率限制和存储）

```bash
go test -tags=integration -v ./internal/infrastructure/sms -run TestSMSService_RealSend
```

此测试会：
- 创建完整的 SMS 服务（包含频率限制和验证码存储）
- 调用 `SendCode` 方法发送验证码
- 验证验证码是否正确存储
- 测试验证码验证功能
- 验证验证码是否在使用后被删除

## 注意事项

⚠️ **重要提示**：

1. **费用警告**：此测试会真实发送短信，每次运行都会产生费用，请谨慎使用
2. **频率限制**：请勿频繁运行测试，避免触发阿里云频率限制
3. **测试手机号**：请使用您自己的手机号进行测试，不要使用他人手机号
4. **环境变量安全**：测试完成后，建议清除环境变量中的敏感信息

## 测试结果

测试成功时会输出：
- 发送成功的日志
- 生成的验证码（用于验证）
- 存储的验证码（用于验证存储功能）

请检查测试手机号是否收到验证码短信，以确认短信发送功能正常。

## 跳过测试

如果没有设置必要的环境变量，测试会自动跳过，不会失败。这是正常行为，因为集成测试需要真实凭证。

## 清理环境变量（可选）

测试完成后，可以清除环境变量：

```bash
unset ALIYUN_ACCESS_ID
unset ALIYUN_KEY_SECRET
unset ALIYUN_SMS_SIGN_NAME
unset ALIYUN_SMS_TEMPLATE_CODE
unset TEST_MOBILE
```

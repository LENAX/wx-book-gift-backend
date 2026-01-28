package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config 应用配置
type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	Wechat   WechatConfig   `yaml:"wechat"`
	SMS      SMSConfig      `yaml:"sms"`
	Redis    RedisConfig    `yaml:"redis"`
	Log      LogConfig      `yaml:"log"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Port int        `yaml:"port"`
	Mode string     `yaml:"mode"`
	CORS CORSConfig `yaml:"cors"`
}

// CORSConfig CORS跨域配置
type CORSConfig struct {
	AllowOrigins     []string `yaml:"allow_origins"`     // 允许的源地址列表
	AllowMethods     []string `yaml:"allow_methods"`     // 允许的HTTP方法
	AllowHeaders     []string `yaml:"allow_headers"`     // 允许的请求头
	ExposeHeaders    []string `yaml:"expose_headers"`    // 暴露的响应头
	AllowCredentials bool     `yaml:"allow_credentials"` // 是否允许携带凭证
	MaxAge           int      `yaml:"max_age"`           // 预检请求缓存时间（秒）
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Type   string       `yaml:"type"`
	SQLite SQLiteConfig `yaml:"sqlite"`
	MySQL  MySQLConfig  `yaml:"mysql"`
}

// SQLiteConfig SQLite配置
type SQLiteConfig struct {
	Path string `yaml:"path"`
}

// MySQLConfig MySQL配置
type MySQLConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	Database string `yaml:"database"`
	Charset  string `yaml:"charset"`
}

// WechatConfig 微信配置（方案B：同时支持公众号 H5 + 小程序）
type WechatConfig struct {
	// 公众号（H5 网页授权）：获取授权 URL、oauth2/access_token 换 openid
	OfficialAccount WechatAppConfig `yaml:"official_account"`
	// 小程序：jscode2session 换 openid
	Miniprogram WechatAppConfig `yaml:"miniprogram"`
	RedirectURI string          `yaml:"redirect_uri"`
}

// WechatAppConfig 单个微信应用的 appid/secret
type WechatAppConfig struct {
	AppID     string `yaml:"app_id"`
	AppSecret string `yaml:"app_secret"`
}

// SMSConfig 短信配置
type SMSConfig struct {
	Provider string           `yaml:"provider"` // aliyun 或 tencent
	Aliyun   AliyunSMSConfig  `yaml:"aliyun"`
	Tencent  TencentSMSConfig `yaml:"tencent"`
	Code     CodeConfig       `yaml:"code"`
}

// AliyunSMSConfig 阿里云短信配置
type AliyunSMSConfig struct {
	AccessKeyID     string `yaml:"access_key_id"`
	AccessKeySecret string `yaml:"access_key_secret"`
	SignName        string `yaml:"sign_name"`     // 短信签名
	TemplateCode    string `yaml:"template_code"` // 短信模板CODE
}

// TencentSMSConfig 腾讯云短信配置
type TencentSMSConfig struct {
	SecretID   string `yaml:"secret_id"`
	SecretKey  string `yaml:"secret_key"`
	Region     string `yaml:"region"` // 默认 ap-guangzhou
	SignName   string `yaml:"sign_name"`
	TemplateID string `yaml:"template_id"`
	SdkAppID   string `yaml:"sdk_app_id"`
}

// CodeConfig 验证码配置
type CodeConfig struct {
	Length        int             `yaml:"length"`         // 验证码长度，默认6
	ExpireMinutes int             `yaml:"expire_minutes"` // 过期时间（分钟），默认5
	RateLimit     RateLimitConfig `yaml:"rate_limit"`
}

// RateLimitConfig 频率限制配置
type RateLimitConfig struct {
	PerMinute int `yaml:"per_minute"` // 每分钟最多发送次数，默认1
	PerHour   int `yaml:"per_hour"`   // 每小时最多发送次数，默认5
	PerDay    int `yaml:"per_day"`    // 每天最多发送次数，默认10
}

// RedisConfig Redis配置
type RedisConfig struct {
	Enabled  bool   `yaml:"enabled"`  // 是否启用Redis（生产环境启用，开发环境禁用）
	Addr     string `yaml:"addr"`     // 地址，如 localhost:6379
	Password string `yaml:"password"` // 密码
	DB       int    `yaml:"db"`       // 数据库编号，默认0
}

// LogConfig 日志配置
type LogConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
}

var globalConfig *Config

// Load 加载配置文件
func Load(env string) (*Config, error) {
	configPath := fmt.Sprintf("config/%s.yaml", env)

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file %s: %w", configPath, err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// 应用环境变量覆盖
	applyEnvOverrides(&config)

	globalConfig = &config
	return &config, nil
}

// applyEnvOverrides 应用环境变量覆盖配置
func applyEnvOverrides(cfg *Config) {
	// 阿里云短信配置环境变量覆盖
	if accessID := os.Getenv("ALIYUN_ACCESS_ID"); accessID != "" {
		cfg.SMS.Aliyun.AccessKeyID = accessID
	}
	if keySecret := os.Getenv("ALIYUN_KEY_SECRET"); keySecret != "" {
		cfg.SMS.Aliyun.AccessKeySecret = keySecret
	}
}

// Get 获取全局配置
func Get() *Config {
	return globalConfig
}

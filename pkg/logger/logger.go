package logger

import (
	"github.com/sirupsen/logrus"
	"wx-book-gift/pkg/config"
)

var log *logrus.Logger

// Init 初始化日志
func Init(cfg *config.Config) {
	log = logrus.New()
	
	// 设置日志级别
	level, err := logrus.ParseLevel(cfg.Log.Level)
	if err != nil {
		level = logrus.InfoLevel
	}
	log.SetLevel(level)

	// 设置日志格式
	if cfg.Log.Format == "json" {
		log.SetFormatter(&logrus.JSONFormatter{})
	} else {
		log.SetFormatter(&logrus.TextFormatter{})
	}
}

// Get 获取日志实例
func Get() *logrus.Logger {
	if log == nil {
		log = logrus.New()
	}
	return log
}

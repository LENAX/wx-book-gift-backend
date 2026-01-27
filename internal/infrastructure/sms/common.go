package sms

import (
	"fmt"
	"math/rand"
	"time"
)

// generateCode 生成指定位数的数字验证码
func generateCode(length int) string {
	rand.Seed(time.Now().UnixNano())
	code := ""
	for i := 0; i < length; i++ {
		code += fmt.Sprintf("%d", rand.Intn(10))
	}
	return code
}

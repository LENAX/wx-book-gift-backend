package model

import "time"

// User 用户领域模型
type User struct {
	ID              int64
	OpenID          string
	Nickname        string
	Avatar          string
	Mobile          string
	ReceiverName    string
	ReceiverMobile  string
	ReceiverProvince string
	ReceiverCity    string
	ReceiverArea    string
	ReceiverDetail  string
	CreateTime      time.Time
	UpdateTime      time.Time
}

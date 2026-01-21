package model

import "time"

// Gift 礼品领域模型
type Gift struct {
	ID          int64
	ActivityID  int64
	UserID      int64
	BookName    string
	BookDesc    string
	UserMessage string
	CreateTime  time.Time
	UpdateTime  time.Time
}

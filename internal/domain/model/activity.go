package model

import "time"

// Activity 活动领域模型
type Activity struct {
	ID            int64
	Name          string
	Status        int // 0-报名中 1-已截止 2-已开奖
	SignStartTime time.Time
	SignEndTime   time.Time
	DrawTime      time.Time
	CreateTime    time.Time
	UpdateTime    time.Time
}

// ActivityStatus 活动状态常量
const (
	ActivityStatusSigning = 0 // 报名中
	ActivityStatusClosed  = 1 // 已截止
	ActivityStatusDrawn   = 2 // 已开奖
)

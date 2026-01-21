package model

import "time"

// Activity 活动领域模型
type Activity struct {
	ID            int64     `db:"id"`
	Name          string    `db:"name"`
	Status        int       `db:"status"` // 0-报名中 1-已截止 2-已开奖
	SignStartTime time.Time `db:"sign_start_time"`
	SignEndTime   time.Time `db:"sign_end_time"`
	DrawTime      time.Time `db:"draw_time"`
	CreateTime    time.Time `db:"create_time"`
	UpdateTime    time.Time `db:"update_time"`
}

// ActivityStatus 活动状态常量
const (
	ActivityStatusSigning = 0 // 报名中
	ActivityStatusClosed  = 1 // 已截止
	ActivityStatusDrawn   = 2 // 已开奖
)

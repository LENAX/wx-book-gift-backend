package model

import "time"

// DrawResult 抽奖结果领域模型
type DrawResult struct {
	ID           int64
	ActivityID   int64
	UserID       int64
	PairedUserID int64
	CreateTime   time.Time
}

package model

import "time"

// DrawResult 抽奖结果领域模型
type DrawResult struct {
	ID           int64     `db:"id"`
	ActivityID   int64     `db:"activity_id"`
	UserID       int64     `db:"user_id"`
	PairedUserID int64     `db:"paired_user_id"`
	CreateTime   time.Time `db:"create_time"`
}

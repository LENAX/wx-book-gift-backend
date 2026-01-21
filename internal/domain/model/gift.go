package model

import "time"

// Gift 礼品领域模型
type Gift struct {
	ID          int64     `db:"id"`
	ActivityID  int64     `db:"activity_id"`
	UserID      int64     `db:"user_id"`
	BookName    string    `db:"book_name"`
	BookDesc    string    `db:"book_desc"`
	UserMessage string    `db:"user_message"`
	CreateTime  time.Time `db:"create_time"`
	UpdateTime  time.Time `db:"update_time"`
}

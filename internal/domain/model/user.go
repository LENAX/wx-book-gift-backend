package model

import "time"

// User 用户领域模型
type User struct {
	ID              int64     `db:"id"`
	OpenID          string    `db:"openid"`
	Nickname        string    `db:"nickname"`
	Avatar          string    `db:"avatar"`
	Mobile          string    `db:"mobile"`
	ReceiverName    string    `db:"receiver_name"`
	ReceiverMobile  string    `db:"receiver_mobile"`
	ReceiverProvince string   `db:"receiver_province"`
	ReceiverCity    string    `db:"receiver_city"`
	ReceiverArea    string    `db:"receiver_area"`
	ReceiverDetail  string    `db:"receiver_detail"`
	CreateTime      time.Time `db:"create_time"`
	UpdateTime      time.Time `db:"update_time"`
}

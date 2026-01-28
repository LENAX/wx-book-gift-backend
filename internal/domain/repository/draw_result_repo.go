package repository

import "wx-book-gift/internal/domain/model"

// DrawResultRepo 抽奖结果仓库接口
type DrawResultRepo interface {
	// Save 保存抽奖结果
	Save(result *model.DrawResult) error
	// GetByActivityAndUserID 根据活动ID和用户ID查询抽奖结果
	GetByActivityAndUserID(activityID, userID int64) (*model.DrawResult, error)
	// ListByActivityID 查询指定活动下的所有抽奖结果
	ListByActivityID(activityID int64) ([]*model.DrawResult, error)
	// DeleteByActivityID 根据活动ID删除所有抽奖结果
	DeleteByActivityID(activityID int64) error
}

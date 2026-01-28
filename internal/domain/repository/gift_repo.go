package repository

import "wx-book-gift/internal/domain/model"

// GiftRepo 礼品仓库接口
type GiftRepo interface {
	// Save 保存礼品信息
	Save(gift *model.Gift) error
	// GetByActivityAndUserID 根据活动ID和用户ID查询礼品
	GetByActivityAndUserID(activityID, userID int64) (*model.Gift, error)
	// ListByActivityID 查询指定活动下的所有礼品
	ListByActivityID(activityID int64) ([]*model.Gift, error)
	// ListUserIDsByActivityID 查询指定活动下的所有用户ID
	ListUserIDsByActivityID(activityID int64) ([]int64, error)
	// Exists 检查指定活动和用户是否已存在礼品记录
	Exists(activityID, userID int64) (bool, error)
	// Update 更新礼品信息
	Update(gift *model.Gift) error
	// DeleteByActivityID 根据活动ID删除所有礼品
	DeleteByActivityID(activityID int64) error
}

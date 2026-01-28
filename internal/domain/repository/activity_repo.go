package repository

import "wx-book-gift/internal/domain/model"

// ActivityRepo 活动仓库接口
type ActivityRepo interface {
	// Save 保存活动
	Save(activity *model.Activity) error
	// GetByID 根据ID查询活动
	GetByID(id int64) (*model.Activity, error)
	// List 查询活动列表（支持按状态筛选）
	List(status *int) ([]*model.Activity, error)
	// ListUndrawnAndReachDrawTime 查询未开奖且已到开奖时间的活动列表
	ListUndrawnAndReachDrawTime() ([]*model.Activity, error)
	// Update 更新活动信息
	Update(activity *model.Activity) error
	// Delete 删除活动
	Delete(id int64) error
}

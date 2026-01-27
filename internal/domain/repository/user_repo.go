package repository

import "wx-book-gift/internal/domain/model"

// UserRepo 用户仓库接口
type UserRepo interface {
	// Save 保存用户（不存在则创建，存在则更新）
	Save(user *model.User) error
	// GetByOpenID 根据openid查询用户（保留用于未来扩展）
	GetByOpenID(openid string) (*model.User, error)
	// GetByMobile 根据手机号查询用户
	GetByMobile(mobile string) (*model.User, error)
	// GetByID 根据ID查询用户
	GetByID(id int64) (*model.User, error)
	// Update 更新用户信息
	Update(user *model.User) error
}

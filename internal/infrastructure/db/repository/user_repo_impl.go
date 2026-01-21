package repository

import (
	"time"

	"github.com/jmoiron/sqlx"
	"wx-book-gift/internal/domain/model"
	"wx-book-gift/internal/domain/repository"
)

type userRepoImpl struct {
	db *sqlx.DB
}

// NewUserRepo 创建用户仓库实现
func NewUserRepo(db *sqlx.DB) repository.UserRepo {
	return &userRepoImpl{db: db}
}

// Save 保存用户（不存在则创建，存在则更新）
func (r *userRepoImpl) Save(user *model.User) error {
	// 先查询是否存在
	existing, err := r.GetByOpenID(user.OpenID)
	if err == nil && existing != nil {
		// 存在则更新
		user.ID = existing.ID
		user.UpdateTime = time.Now()
		return r.Update(user)
	}

	// 不存在则创建
	now := time.Now()
	user.CreateTime = now
	user.UpdateTime = now

	sql := `
		INSERT INTO t_user (openid, nickname, avatar, mobile, receiver_name, receiver_mobile, 
			receiver_province, receiver_city, receiver_area, receiver_detail, create_time, update_time)
		VALUES (:openid, :nickname, :avatar, :mobile, :receiver_name, :receiver_mobile,
			:receiver_province, :receiver_city, :receiver_area, :receiver_detail, :create_time, :update_time)
	`

	result, err := r.db.NamedExec(sql, user)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	user.ID = id

	return nil
}

// GetByOpenID 根据openid查询用户
func (r *userRepoImpl) GetByOpenID(openid string) (*model.User, error) {
	var user model.User
	sql := `SELECT * FROM t_user WHERE openid = ? LIMIT 1`
	err := r.db.Get(&user, sql, openid)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetByID 根据ID查询用户
func (r *userRepoImpl) GetByID(id int64) (*model.User, error) {
	var user model.User
	sql := `SELECT * FROM t_user WHERE id = ? LIMIT 1`
	err := r.db.Get(&user, sql, id)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// Update 更新用户信息
func (r *userRepoImpl) Update(user *model.User) error {
	user.UpdateTime = time.Now()
	sql := `
		UPDATE t_user SET 
			nickname = :nickname,
			avatar = :avatar,
			mobile = :mobile,
			receiver_name = :receiver_name,
			receiver_mobile = :receiver_mobile,
			receiver_province = :receiver_province,
			receiver_city = :receiver_city,
			receiver_area = :receiver_area,
			receiver_detail = :receiver_detail,
			update_time = :update_time
		WHERE id = :id
	`
	_, err := r.db.NamedExec(sql, user)
	return err
}

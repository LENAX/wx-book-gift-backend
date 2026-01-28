package repository

import (
	"time"

	"github.com/jmoiron/sqlx"
	"wx-book-gift/internal/domain/model"
	"wx-book-gift/internal/domain/repository"
)

type giftRepoImpl struct {
	db *sqlx.DB
}

// NewGiftRepo 创建礼品仓库实现
func NewGiftRepo(db *sqlx.DB) repository.GiftRepo {
	return &giftRepoImpl{db: db}
}

// Save 保存礼品信息
func (r *giftRepoImpl) Save(gift *model.Gift) error {
	now := time.Now()
	gift.CreateTime = now
	gift.UpdateTime = now

	sql := `
		INSERT INTO t_gift (activity_id, user_id, book_name, book_desc, user_message, create_time, update_time)
		VALUES (:activity_id, :user_id, :book_name, :book_desc, :user_message, :create_time, :update_time)
	`

	result, err := r.db.NamedExec(sql, gift)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	gift.ID = id

	return nil
}

// GetByActivityAndUserID 根据活动ID和用户ID查询礼品
func (r *giftRepoImpl) GetByActivityAndUserID(activityID, userID int64) (*model.Gift, error) {
	var gift model.Gift
	sql := `SELECT * FROM t_gift WHERE activity_id = ? AND user_id = ? LIMIT 1`
	err := r.db.Get(&gift, sql, activityID, userID)
	if err != nil {
		return nil, err
	}
	return &gift, nil
}

// ListByActivityID 查询指定活动下的所有礼品
func (r *giftRepoImpl) ListByActivityID(activityID int64) ([]*model.Gift, error) {
	var gifts []*model.Gift
	sql := `SELECT * FROM t_gift WHERE activity_id = ? ORDER BY create_time ASC`
	err := r.db.Select(&gifts, sql, activityID)
	if err != nil {
		return nil, err
	}
	return gifts, nil
}

// ListUserIDsByActivityID 查询指定活动下的所有用户ID
func (r *giftRepoImpl) ListUserIDsByActivityID(activityID int64) ([]int64, error) {
	var userIDs []int64
	sql := `SELECT user_id FROM t_gift WHERE activity_id = ? ORDER BY create_time ASC`
	err := r.db.Select(&userIDs, sql, activityID)
	if err != nil {
		return nil, err
	}
	return userIDs, nil
}

// Exists 检查指定活动和用户是否已存在礼品记录
func (r *giftRepoImpl) Exists(activityID, userID int64) (bool, error) {
	var count int
	sql := `SELECT COUNT(*) FROM t_gift WHERE activity_id = ? AND user_id = ?`
	err := r.db.Get(&count, sql, activityID, userID)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// Update 更新礼品信息
func (r *giftRepoImpl) Update(gift *model.Gift) error {
	gift.UpdateTime = time.Now()
	sql := `
		UPDATE t_gift SET 
			book_name = :book_name,
			book_desc = :book_desc,
			user_message = :user_message,
			update_time = :update_time
		WHERE id = :id
	`
	_, err := r.db.NamedExec(sql, gift)
	return err
}

// DeleteByActivityID 根据活动ID删除所有礼品
func (r *giftRepoImpl) DeleteByActivityID(activityID int64) error {
	sql := `DELETE FROM t_gift WHERE activity_id = ?`
	_, err := r.db.Exec(sql, activityID)
	return err
}

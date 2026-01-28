package repository

import (
	"time"

	"github.com/jmoiron/sqlx"
	"wx-book-gift/internal/domain/model"
	"wx-book-gift/internal/domain/repository"
)

type drawResultRepoImpl struct {
	db *sqlx.DB
}

// NewDrawResultRepo 创建抽奖结果仓库实现
func NewDrawResultRepo(db *sqlx.DB) repository.DrawResultRepo {
	return &drawResultRepoImpl{db: db}
}

// Save 保存抽奖结果
func (r *drawResultRepoImpl) Save(result *model.DrawResult) error {
	result.CreateTime = time.Now()

	sql := `
		INSERT INTO t_draw_result (activity_id, user_id, paired_user_id, create_time)
		VALUES (:activity_id, :user_id, :paired_user_id, :create_time)
	`

	_, err := r.db.NamedExec(sql, result)
	return err
}

// GetByActivityAndUserID 根据活动ID和用户ID查询抽奖结果
func (r *drawResultRepoImpl) GetByActivityAndUserID(activityID, userID int64) (*model.DrawResult, error) {
	var result model.DrawResult
	sql := `SELECT * FROM t_draw_result WHERE activity_id = ? AND user_id = ? LIMIT 1`
	err := r.db.Get(&result, sql, activityID, userID)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// ListByActivityID 查询指定活动下的所有抽奖结果
func (r *drawResultRepoImpl) ListByActivityID(activityID int64) ([]*model.DrawResult, error) {
	var results []*model.DrawResult
	sql := `SELECT * FROM t_draw_result WHERE activity_id = ? ORDER BY create_time ASC`
	err := r.db.Select(&results, sql, activityID)
	if err != nil {
		return nil, err
	}
	return results, nil
}

// DeleteByActivityID 根据活动ID删除所有抽奖结果
func (r *drawResultRepoImpl) DeleteByActivityID(activityID int64) error {
	sql := `DELETE FROM t_draw_result WHERE activity_id = ?`
	_, err := r.db.Exec(sql, activityID)
	return err
}

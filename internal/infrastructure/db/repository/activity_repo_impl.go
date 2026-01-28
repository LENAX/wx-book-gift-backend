package repository

import (
	"time"

	"wx-book-gift/internal/domain/model"
	"wx-book-gift/internal/domain/repository"

	"github.com/jmoiron/sqlx"
)

type activityRepoImpl struct {
	db *sqlx.DB
}

// NewActivityRepo 创建活动仓库实现
func NewActivityRepo(db *sqlx.DB) repository.ActivityRepo {
	return &activityRepoImpl{db: db}
}

// Save 保存活动
func (r *activityRepoImpl) Save(activity *model.Activity) error {
	now := time.Now()
	activity.CreateTime = now
	activity.UpdateTime = now

	sql := `
		INSERT INTO t_activity (name, status, sign_start_time, sign_end_time, draw_time, create_time, update_time)
		VALUES (:name, :status, :sign_start_time, :sign_end_time, :draw_time, :create_time, :update_time)
	`

	result, err := r.db.NamedExec(sql, activity)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	activity.ID = id

	return nil
}

// GetByID 根据ID查询活动
func (r *activityRepoImpl) GetByID(id int64) (*model.Activity, error) {
	var activity model.Activity
	sql := `SELECT * FROM t_activity WHERE id = ? LIMIT 1`
	err := r.db.Get(&activity, sql, id)
	if err != nil {
		return nil, err
	}
	return &activity, nil
}

// List 查询活动列表（支持按状态筛选）
func (r *activityRepoImpl) List(status *int) ([]*model.Activity, error) {
	var activities []*model.Activity
	var err error

	if status != nil {
		sql := `SELECT * FROM t_activity WHERE status = ? ORDER BY create_time DESC`
		err = r.db.Select(&activities, sql, *status)
	} else {
		sql := `SELECT * FROM t_activity ORDER BY create_time DESC`
		err = r.db.Select(&activities, sql)
	}

	if err != nil {
		return nil, err
	}
	return activities, nil
}

// ListUndrawnAndReachDrawTime 查询未开奖且已到开奖时间的活动列表
func (r *activityRepoImpl) ListUndrawnAndReachDrawTime() ([]*model.Activity, error) {
	var activities []*model.Activity
	now := time.Now()
	sql := `SELECT * FROM t_activity WHERE status != 2 AND draw_time <= ? ORDER BY draw_time ASC`
	err := r.db.Select(&activities, sql, now)
	if err != nil {
		return nil, err
	}
	return activities, nil
}

// Update 更新活动信息
func (r *activityRepoImpl) Update(activity *model.Activity) error {
	activity.UpdateTime = time.Now()
	sql := `
		UPDATE t_activity SET 
			name = :name,
			status = :status,
			sign_start_time = :sign_start_time,
			sign_end_time = :sign_end_time,
			draw_time = :draw_time,
			update_time = :update_time
		WHERE id = :id
	`
	_, err := r.db.NamedExec(sql, activity)
	return err
}

// Delete 删除活动
func (r *activityRepoImpl) Delete(id int64) error {
	sql := `DELETE FROM t_activity WHERE id = ?`
	_, err := r.db.Exec(sql, id)
	return err
}

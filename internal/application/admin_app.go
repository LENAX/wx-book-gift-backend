package application

import (
	"time"

	"github.com/jmoiron/sqlx"
	"wx-book-gift/internal/domain/model"
	"wx-book-gift/internal/domain/repository"
	"wx-book-gift/internal/infrastructure/task"
)

// AdminApp 管理侧应用服务
type AdminApp struct {
	db             *sqlx.DB
	activityRepo   repository.ActivityRepo
	giftRepo       repository.GiftRepo
	drawResultRepo repository.DrawResultRepo
	userRepo       repository.UserRepo
	scheduler      *task.Scheduler
}

// NewAdminApp 创建管理应用服务
func NewAdminApp(
	db *sqlx.DB,
	activityRepo repository.ActivityRepo,
	giftRepo repository.GiftRepo,
	drawResultRepo repository.DrawResultRepo,
	userRepo repository.UserRepo,
	scheduler *task.Scheduler,
) *AdminApp {
	return &AdminApp{
		db:             db,
		activityRepo:   activityRepo,
		giftRepo:       giftRepo,
		drawResultRepo: drawResultRepo,
		userRepo:       userRepo,
		scheduler:      scheduler,
	}
}

// CreateActivity 创建活动
func (app *AdminApp) CreateActivity(req *CreateActivityRequest) (int64, error) {
	activity := &model.Activity{
		Name:          req.Name,
		Status:        model.ActivityStatusSigning,
		SignStartTime: req.SignStartTime,
		SignEndTime:   req.SignEndTime,
		DrawTime:      req.DrawTime,
	}

	if err := app.activityRepo.Save(activity); err != nil {
		return 0, err
	}

	// 调度开奖任务
	if app.scheduler != nil {
		if err := app.scheduler.ScheduleActivity(activity); err != nil {
			// 调度失败不影响活动创建，只记录日志
			// 可以在启动时重新加载
		}
	}

	return activity.ID, nil
}

// UpdateActivity 更新活动
func (app *AdminApp) UpdateActivity(req *UpdateActivityRequest) error {
	activity, err := app.activityRepo.GetByID(req.ActivityID)
	if err != nil {
		return err
	}

	drawTimeChanged := false
	if req.Name != "" {
		activity.Name = req.Name
	}
	if req.Status != nil {
		activity.Status = *req.Status
		// 如果活动已开奖，取消定时任务
		if *req.Status == model.ActivityStatusDrawn && app.scheduler != nil {
			app.scheduler.UnscheduleActivity(activity.ID)
		}
	}
	if !req.SignStartTime.IsZero() {
		activity.SignStartTime = req.SignStartTime
	}
	if !req.SignEndTime.IsZero() {
		activity.SignEndTime = req.SignEndTime
	}
	if !req.DrawTime.IsZero() {
		drawTimeChanged = true
		activity.DrawTime = req.DrawTime
	}

	if err := app.activityRepo.Update(activity); err != nil {
		return err
	}

	// 如果开奖时间改变，重新调度
	if drawTimeChanged && app.scheduler != nil {
		// 使用已更新的activity对象（已经设置了新的DrawTime）
		// 不需要重新从数据库获取，因为activity对象已经更新
		if err := app.scheduler.ScheduleActivity(activity); err != nil {
			// 调度失败不影响更新，只记录日志
		}
	}

	return nil
}

// QueryActivity 查询活动
func (app *AdminApp) QueryActivity(activityID *int64, status *int) ([]*ActivityVO, error) {
	var activities []*model.Activity
	var err error

	if activityID != nil {
		activity, err := app.activityRepo.GetByID(*activityID)
		if err != nil {
			return nil, err
		}
		activities = []*model.Activity{activity}
	} else {
		activities, err = app.activityRepo.List(status)
		if err != nil {
			return nil, err
		}
	}

	// 转换为VO
	result := make([]*ActivityVO, 0, len(activities))
	for _, activity := range activities {
		result = append(result, &ActivityVO{
			ID:            activity.ID,
			Name:          activity.Name,
			Status:        activity.Status,
			SignStartTime: activity.SignStartTime,
			SignEndTime:   activity.SignEndTime,
			DrawTime:      activity.DrawTime,
			CreateTime:    activity.CreateTime,
			UpdateTime:    activity.UpdateTime,
		})
	}

	return result, nil
}

// QuerySignupList 查询报名列表
func (app *AdminApp) QuerySignupList(activityID int64, userID *int64) ([]*SignupVO, error) {
	var gifts []*model.Gift
	var err error

	if userID != nil {
		gift, err := app.giftRepo.GetByActivityAndUserID(activityID, *userID)
		if err != nil {
			return nil, err
		}
		gifts = []*model.Gift{gift}
	} else {
		gifts, err = app.giftRepo.ListByActivityID(activityID)
		if err != nil {
			return nil, err
		}
	}

	// 转换为VO
	result := make([]*SignupVO, 0, len(gifts))
	for _, gift := range gifts {
		user, err := app.userRepo.GetByID(gift.UserID)
		if err != nil {
			continue
		}

		result = append(result, &SignupVO{
			UserID:          user.ID,
			Nickname:        user.Nickname,
			BookName:        gift.BookName,
			BookDesc:        gift.BookDesc,
			UserMessage:     gift.UserMessage,
			ReceiverName:    user.ReceiverName,
			ReceiverMobile:  user.ReceiverMobile,
			ReceiverAddress: user.ReceiverProvince + user.ReceiverCity + user.ReceiverArea + user.ReceiverDetail,
		})
	}

	return result, nil
}

// QueryDrawResult 查询抽奖结果
func (app *AdminApp) QueryDrawResult(activityID int64, userID *int64) ([]*DrawResultVO, error) {
	var results []*model.DrawResult
	var err error

	if userID != nil {
		result, err := app.drawResultRepo.GetByActivityAndUserID(activityID, *userID)
		if err != nil {
			return nil, err
		}
		results = []*model.DrawResult{result}
	} else {
		results, err = app.drawResultRepo.ListByActivityID(activityID)
		if err != nil {
			return nil, err
		}
	}

	// 转换为VO
	resultVOs := make([]*DrawResultVO, 0, len(results))
	for _, result := range results {
		user, err := app.userRepo.GetByID(result.UserID)
		if err != nil {
			continue
		}

		pairedUser, err := app.userRepo.GetByID(result.PairedUserID)
		if err != nil {
			continue
		}

		resultVOs = append(resultVOs, &DrawResultVO{
			UserID:        result.UserID,
			UserNickname:  user.Nickname,
			PairedUserID:  result.PairedUserID,
			PairedNickname: pairedUser.Nickname,
		})
	}

	return resultVOs, nil
}

// DeleteActivity 删除活动（级联删除关联数据，使用事务保证原子性）
func (app *AdminApp) DeleteActivity(activityID int64) error {
	// 先查询活动是否存在（在事务外查询，避免事务时间过长）
	_, err := app.activityRepo.GetByID(activityID)
	if err != nil {
		return err
	}

	// 取消定时任务（如果存在，在事务外执行，避免影响数据库事务）
	if app.scheduler != nil {
		app.scheduler.UnscheduleActivity(activityID)
	}

	// 开始事务
	tx, err := app.db.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback() // 确保在函数返回时回滚（如果未提交）

	// 在事务中删除抽奖结果
	if _, err := tx.Exec(`DELETE FROM t_draw_result WHERE activity_id = ?`, activityID); err != nil {
		return err
	}

	// 在事务中删除礼品
	if _, err := tx.Exec(`DELETE FROM t_gift WHERE activity_id = ?`, activityID); err != nil {
		return err
	}

	// 在事务中删除活动
	if _, err := tx.Exec(`DELETE FROM t_activity WHERE id = ?`, activityID); err != nil {
		return err
	}

	// 提交事务
	if err := tx.Commit(); err != nil {
		return err
	}

	return nil
}

// CreateActivityRequest 创建活动请求
type CreateActivityRequest struct {
	Name          string
	SignStartTime time.Time
	SignEndTime   time.Time
	DrawTime      time.Time
}

// UpdateActivityRequest 更新活动请求
type UpdateActivityRequest struct {
	ActivityID    int64
	Name          string
	Status        *int
	SignStartTime time.Time
	SignEndTime   time.Time
	DrawTime      time.Time
}

// ActivityVO 活动视图对象
type ActivityVO struct {
	ID            int64     `json:"id"`
	Name          string    `json:"name"`
	Status        int       `json:"status"`
	SignStartTime time.Time `json:"sign_start_time"`
	SignEndTime   time.Time `json:"sign_end_time"`
	DrawTime      time.Time `json:"draw_time"`
	CreateTime    time.Time `json:"create_time"`
	UpdateTime    time.Time `json:"update_time"`
}

// SignupVO 报名视图对象
type SignupVO struct {
	UserID          int64  `json:"user_id"`
	Nickname        string `json:"nickname"`
	BookName        string `json:"book_name"`
	BookDesc        string `json:"book_desc"`
	UserMessage     string `json:"user_message"`
	ReceiverName    string `json:"receiver_name"`
	ReceiverMobile  string `json:"receiver_mobile"`
	ReceiverAddress string `json:"receiver_address"`
}

// DrawResultVO 抽奖结果视图对象（管理端）
type DrawResultVO struct {
	UserID        int64  `json:"user_id"`
	UserNickname  string `json:"user_nickname"`
	PairedUserID  int64  `json:"paired_user_id"`
	PairedNickname string `json:"paired_nickname"`
}

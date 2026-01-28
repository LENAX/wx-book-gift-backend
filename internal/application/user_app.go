package application

import (
	"wx-book-gift/internal/domain/model"
	"wx-book-gift/internal/domain/repository"
	"wx-book-gift/internal/domain/service"
)

// UserApp 用户侧应用服务
type UserApp struct {
	userRepo           repository.UserRepo
	activityRepo       repository.ActivityRepo
	giftRepo           repository.GiftRepo
	signupService      *service.SignupService
	resultQueryService *service.ResultQueryService
}

// NewUserApp 创建用户应用服务
func NewUserApp(
	userRepo repository.UserRepo,
	activityRepo repository.ActivityRepo,
	giftRepo repository.GiftRepo,
	signupService *service.SignupService,
	resultQueryService *service.ResultQueryService,
) *UserApp {
	return &UserApp{
		userRepo:           userRepo,
		activityRepo:       activityRepo,
		giftRepo:           giftRepo,
		signupService:      signupService,
		resultQueryService: resultQueryService,
	}
}

// LoginOrRegister 手机号登录或注册（一次注册+登录模式）
// 如果用户不存在则注册，存在则登录
// 返回：用户ID、是否为新用户、是否已报名
func (app *UserApp) LoginOrRegister(mobile string) (int64, bool, bool, error) {
	// 查询用户是否存在
	user, err := app.userRepo.GetByMobile(mobile)
	if err != nil {
		// 用户不存在，创建新用户
		newUser := &model.User{
			Mobile:   mobile,
			Nickname: mobile, // 默认昵称为手机号
			Avatar:   "",
		}

		if err := app.userRepo.Save(newUser); err != nil {
			return 0, false, false, err
		}

		// 新用户，未报名
		return newUser.ID, true, false, nil
	}

	// 用户已存在，检查是否已报名（查询是否有礼品记录）
	hasSignedUp := false
	// 这里可以查询当前活动，检查用户是否已报名
	// 为了简化，这里返回false，由调用方根据实际情况判断

	return user.ID, false, hasSignedUp, nil
}

// Signup 用户报名
func (app *UserApp) Signup(req *SignupRequest) error {
	// 查询活动
	activity, err := app.activityRepo.GetByID(req.ActivityID)
	if err != nil {
		return err
	}

	// 查询用户
	user, err := app.userRepo.GetByID(req.UserID)
	if err != nil {
		return err
	}

	// 校验报名规则
	if err := app.signupService.ValidateSignup(activity, req.UserID); err != nil {
		return err
	}

	// 更新用户收件信息
	user.ReceiverName = req.ReceiverName
	user.ReceiverMobile = req.ReceiverMobile
	user.ReceiverProvince = req.ReceiverProvince
	user.ReceiverCity = req.ReceiverCity
	user.ReceiverArea = req.ReceiverArea
	user.ReceiverDetail = req.ReceiverDetail

	// 创建礼品信息
	gift := &model.Gift{
		ActivityID:  req.ActivityID,
		UserID:      req.UserID,
		BookName:    req.BookName,
		BookDesc:    req.BookDesc,
		UserMessage: req.UserMessage,
	}

	// 执行报名
	return app.signupService.DoSignup(user, gift)
}

// QueryGift 查询礼品信息
func (app *UserApp) QueryGift(activityID, userID int64) (*GiftVO, error) {
	gift, err := app.giftRepo.GetByActivityAndUserID(activityID, userID)
	if err != nil {
		return nil, err
	}

	return &GiftVO{
		BookName:    gift.BookName,
		BookDesc:    gift.BookDesc,
		UserMessage: gift.UserMessage,
	}, nil
}

// UpdateGift 更新礼品信息
func (app *UserApp) UpdateGift(req *UpdateGiftRequest) error {
	gift, err := app.giftRepo.GetByActivityAndUserID(req.ActivityID, req.UserID)
	if err != nil {
		return err
	}

	// 校验礼品归属
	if gift.UserID != req.UserID {
		return ErrGiftNotOwned
	}

	// 更新礼品信息
	gift.BookName = req.BookName
	if req.BookDesc != "" {
		gift.BookDesc = req.BookDesc
	}
	if req.UserMessage != "" {
		gift.UserMessage = req.UserMessage
	}

	return app.giftRepo.Update(gift)
}

// QueryDrawResult 查询开奖结果
func (app *UserApp) QueryDrawResult(activityID, userID int64) (*service.DrawResultVO, error) {
	// 查询活动状态
	activity, err := app.activityRepo.GetByID(activityID)
	if err != nil {
		return nil, err
	}

	if activity.Status != model.ActivityStatusDrawn {
		return nil, ErrActivityNotDrawn
	}

	return app.resultQueryService.GetDrawResult(activityID, userID)
}

// QueryActivityList 查询活动列表（用户端，过滤已开奖的活动）
func (app *UserApp) QueryActivityList() ([]*ActivityVO, error) {
	// 查询所有活动
	activities, err := app.activityRepo.List(nil)
	if err != nil {
		return nil, err
	}

	// 过滤掉已开奖的活动（status = 2）
	result := make([]*ActivityVO, 0, len(activities))
	for _, activity := range activities {
		if activity.Status != model.ActivityStatusDrawn {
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
	}

	return result, nil
}

// SignupRequest 报名请求
type SignupRequest struct {
	UserID           int64
	ActivityID       int64
	BookName         string
	BookDesc         string
	UserMessage      string
	ReceiverName     string
	ReceiverMobile   string
	ReceiverProvince string
	ReceiverCity     string
	ReceiverArea     string
	ReceiverDetail   string
}

// UpdateGiftRequest 更新礼品请求
type UpdateGiftRequest struct {
	UserID      int64
	ActivityID  int64
	BookName    string
	BookDesc    string
	UserMessage string
}

// GiftVO 礼品视图对象
type GiftVO struct {
	BookName    string `json:"book_name"`
	BookDesc    string `json:"book_desc"`
	UserMessage string `json:"user_message"`
}

// 错误定义
var (
	ErrGiftNotOwned     = &AppError{Code: 1001, Message: "礼品不属于当前用户"}
	ErrActivityNotDrawn = &AppError{Code: 1002, Message: "活动未开奖"}
)

// AppError 应用错误
type AppError struct {
	Code    int
	Message string
}

func (e *AppError) Error() string {
	return e.Message
}

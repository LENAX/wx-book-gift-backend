package service

import (
	"errors"
	"time"

	"wx-book-gift/internal/domain/model"
	"wx-book-gift/internal/domain/repository"
)

// SignupService 报名领域服务
type SignupService struct {
	activityRepo repository.ActivityRepo
	giftRepo     repository.GiftRepo
	userRepo     repository.UserRepo
}

// NewSignupService 创建报名服务
func NewSignupService(
	activityRepo repository.ActivityRepo,
	giftRepo repository.GiftRepo,
	userRepo repository.UserRepo,
) *SignupService {
	return &SignupService{
		activityRepo: activityRepo,
		giftRepo:     giftRepo,
		userRepo:     userRepo,
	}
}

// ValidateSignup 校验报名规则
func (s *SignupService) ValidateSignup(activity *model.Activity, userID int64) error {
	// 规则1：活动状态必须为"报名中"
	if activity.Status != model.ActivityStatusSigning {
		return errors.New("活动已截止报名，无法参与")
	}

	// 规则2：当前时间在报名时间范围内
	now := time.Now()
	if now.Before(activity.SignStartTime) || now.After(activity.SignEndTime) {
		return errors.New("不在报名时间范围内")
	}

	// 规则3：同一用户在同一活动仅能报名1次（校验礼品表）
	exists, err := s.giftRepo.Exists(activity.ID, userID)
	if err != nil {
		return err
	}
	if exists {
		return errors.New("你已报名该活动，无需重复提交")
	}

	return nil
}

// DoSignup 执行报名（用户注册+礼品提交）
func (s *SignupService) DoSignup(user *model.User, gift *model.Gift) error {
	// 1. 保存用户信息（不存在则创建，存在则更新）
	if err := s.userRepo.Save(user); err != nil {
		return err
	}

	// 2. 设置gift的UserID（如果还未设置）
	if gift.UserID == 0 {
		gift.UserID = user.ID
	}

	// 3. 保存礼品信息
	if err := s.giftRepo.Save(gift); err != nil {
		return err
	}

	return nil
}

package service

import (
	"errors"
	"fmt"

	"wx-book-gift/internal/domain/repository"
)

// DrawResultVO 抽奖结果视图对象
type DrawResultVO struct {
	PairedUserID        int64  `json:"paired_user_id"`
	PairedNickname      string `json:"paired_nickname"`
	PairedBookName      string `json:"paired_book_name"`
	PairedBookDesc      string `json:"paired_book_desc"`
	PairedMessage       string `json:"paired_message"`
	PairedReceiverName  string `json:"paired_receiver_name"`
	PairedReceiverMobile string `json:"paired_receiver_mobile"`
	PairedReceiverAddress string `json:"paired_receiver_address"`
}

// ResultQueryService 结果查询领域服务
type ResultQueryService struct {
	drawResultRepo repository.DrawResultRepo
	userRepo       repository.UserRepo
	giftRepo       repository.GiftRepo
}

// NewResultQueryService 创建结果查询服务
func NewResultQueryService(
	drawResultRepo repository.DrawResultRepo,
	userRepo repository.UserRepo,
	giftRepo repository.GiftRepo,
) *ResultQueryService {
	return &ResultQueryService{
		drawResultRepo: drawResultRepo,
		userRepo:       userRepo,
		giftRepo:       giftRepo,
	}
}

// GetDrawResult 查询配对结果并组装VO
func (s *ResultQueryService) GetDrawResult(activityID, userID int64) (*DrawResultVO, error) {
	// 步骤1：查询抽奖结果
	result, err := s.drawResultRepo.GetByActivityAndUserID(activityID, userID)
	if err != nil {
		return nil, errors.New("暂未查询到配对结果，请稍后重试")
	}

	// 步骤2：查询配对用户信息
	pairedUser, err := s.userRepo.GetByID(result.PairedUserID)
	if err != nil {
		return nil, errors.New("配对用户信息不存在")
	}

	// 步骤3：查询配对用户的礼品信息
	pairedGift, err := s.giftRepo.GetByActivityAndUserID(activityID, result.PairedUserID)
	if err != nil {
		return nil, errors.New("配对用户未提交礼品信息")
	}

	// 组装VO返回
	return &DrawResultVO{
		PairedUserID:        pairedUser.ID,
		PairedNickname:      pairedUser.Nickname,
		PairedBookName:      pairedGift.BookName,
		PairedBookDesc:      pairedGift.BookDesc,
		PairedMessage:       pairedGift.UserMessage,
		PairedReceiverName:   pairedUser.ReceiverName,
		PairedReceiverMobile: pairedUser.ReceiverMobile,
		PairedReceiverAddress: fmt.Sprintf("%s%s%s%s",
			pairedUser.ReceiverProvince,
			pairedUser.ReceiverCity,
			pairedUser.ReceiverArea,
			pairedUser.ReceiverDetail,
		),
	}, nil
}

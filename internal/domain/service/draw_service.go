package service

import (
	"errors"
	"math/rand"
	"sync"
	"time"

	"wx-book-gift/internal/domain/model"
	"wx-book-gift/internal/domain/repository"
)

// DrawService 开奖配对领域服务
type DrawService struct {
	activityRepo   repository.ActivityRepo
	giftRepo       repository.GiftRepo
	drawResultRepo repository.DrawResultRepo
	mutex          sync.Mutex
}

// NewDrawService 创建开奖服务
func NewDrawService(
	activityRepo repository.ActivityRepo,
	giftRepo repository.GiftRepo,
	drawResultRepo repository.DrawResultRepo,
) *DrawService {
	return &DrawService{
		activityRepo:   activityRepo,
		giftRepo:       giftRepo,
		drawResultRepo: drawResultRepo,
	}
}

// AutoDraw 自动开奖主流程
func (s *DrawService) AutoDraw(activity *model.Activity) error {
	// 规则1：活动未开奖且已到开奖时间
	if activity.Status == model.ActivityStatusDrawn {
		return errors.New("活动已开奖，无需重复执行")
	}

	now := time.Now()
	if now.Before(activity.DrawTime) {
		return errors.New("未到开奖时间，无法执行开奖")
	}

	// 步骤1：获取活动下所有报名用户ID
	userIDs, err := s.giftRepo.ListUserIDsByActivityID(activity.ID)
	if err != nil {
		return err
	}
	if len(userIDs) == 0 {
		return errors.New("无报名用户，无法开奖")
	}

	// 步骤2：生成无自环的闭环配对序列（加锁保证原子性）
	s.mutex.Lock()
	defer s.mutex.Unlock()

	pairedMap, err := s.generateCirclePair(userIDs)
	if err != nil {
		return err
	}

	// 步骤3：写入抽奖结果表
	for userID, pairedUserID := range pairedMap {
		result := &model.DrawResult{
			ActivityID:   activity.ID,
			UserID:      userID,
			PairedUserID: pairedUserID,
		}
		if err := s.drawResultRepo.Save(result); err != nil {
			return err
		}
	}

	// 步骤4：更新活动状态为"已开奖"
	activity.Status = model.ActivityStatusDrawn
	activity.UpdateTime = time.Now()
	return s.activityRepo.Update(activity)
}

// generateCirclePair 生成无自环的闭环配对序列（核心算法）
func (s *DrawService) generateCirclePair(userIDs []int64) (map[int64]int64, error) {
	// 复制原数组避免修改源数据
	shuffled := make([]int64, len(userIDs))
	copy(shuffled, userIDs)

	// 随机洗牌
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	r.Shuffle(len(shuffled), func(i, j int) {
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	})

	// 校验自环并重新洗牌（最多重试3次）
	retry := 0
	for retry < 3 {
		hasSelf := false
		for i, id := range shuffled {
			// 闭环逻辑：最后一个元素配对第一个，其余配对下一个
			pairedIdx := (i + 1) % len(shuffled)
			if id == shuffled[pairedIdx] {
				hasSelf = true
				break
			}
		}
		if !hasSelf {
			break
		}
		// 有自环则重新洗牌
		r.Shuffle(len(shuffled), func(i, j int) {
			shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
		})
		retry++
	}

	// 如果重试3次仍有自环，返回错误（理论上不应该发生，除非只有1个用户）
	if retry >= 3 {
		hasSelf := false
		for i, id := range shuffled {
			pairedIdx := (i + 1) % len(shuffled)
			if id == shuffled[pairedIdx] {
				hasSelf = true
				break
			}
		}
		if hasSelf {
			return nil, errors.New("无法生成无自环的配对序列")
		}
	}

	// 构建配对映射
	pairedMap := make(map[int64]int64)
	for i, id := range shuffled {
		pairedIdx := (i + 1) % len(shuffled)
		pairedMap[id] = shuffled[pairedIdx]
	}

	return pairedMap, nil
}

package task

import (
	"wx-book-gift/internal/domain/repository"
	"wx-book-gift/internal/domain/service"
	"wx-book-gift/pkg/logger"
)

// DrawTask 执行开奖任务
func DrawTask(
	activityRepo repository.ActivityRepo,
	drawService *service.DrawService,
) {
	log := logger.Get()

	// 查询待开奖活动
	activities, err := activityRepo.ListUndrawnAndReachDrawTime()
	if err != nil {
		log.Errorf("查询待开奖活动失败: %v", err)
		return
	}

	if len(activities) == 0 {
		log.Info("没有待开奖的活动")
		return
	}

	// 遍历活动执行开奖
	for _, activity := range activities {
		if err := drawService.AutoDraw(activity); err != nil {
			log.Errorf("活动%d开奖失败: %v", activity.ID, err)
			continue
		}
		log.Infof("活动%d开奖成功", activity.ID)
	}
}

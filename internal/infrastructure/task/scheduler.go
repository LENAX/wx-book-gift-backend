package task

import (
	"fmt"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
	"wx-book-gift/internal/domain/model"
	"wx-book-gift/internal/domain/repository"
	"wx-book-gift/internal/domain/service"
	"wx-book-gift/pkg/logger"
)

// Scheduler 定时任务调度器
type Scheduler struct {
	cron        *cron.Cron
	activityRepo repository.ActivityRepo
	drawService  *service.DrawService
	entries      map[int64]cron.EntryID // 活动ID -> cron任务ID
	mutex        sync.RWMutex
}

// NewScheduler 创建定时任务调度器
func NewScheduler(
	activityRepo repository.ActivityRepo,
	drawService *service.DrawService,
) *Scheduler {
	// 使用秒级精度（支持秒级cron表达式）
	c := cron.New(cron.WithSeconds())
	
	return &Scheduler{
		cron:         c,
		activityRepo: activityRepo,
		drawService:  drawService,
		entries:      make(map[int64]cron.EntryID),
	}
}

// Start 启动调度器
func (s *Scheduler) Start() {
	s.cron.Start()
	log := logger.Get()
	log.Info("定时任务调度器已启动")
	
	// 启动时加载所有待开奖的活动
	s.loadPendingActivities()
}

// Stop 停止调度器
func (s *Scheduler) Stop() {
	s.cron.Stop()
	log := logger.Get()
	log.Info("定时任务调度器已停止")
}

// ScheduleActivity 为活动调度开奖任务
func (s *Scheduler) ScheduleActivity(activity *model.Activity) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	// 如果活动已开奖，不调度
	if activity.Status == model.ActivityStatusDrawn {
		return nil
	}
	
	// 如果开奖时间已过，立即执行
	now := time.Now()
	// 检查时间是否已过，添加2秒容差处理时间解析和网络延迟误差
	timeDiff := now.Sub(activity.DrawTime)
	log := logger.Get()
	
	// 如果时间差 >= -2秒（即时间已过或接近2秒内），立即执行
	// 这样可以处理时间解析误差和网络延迟
	if timeDiff >= -2*time.Second {
		log.Infof("活动%d开奖时间已到（当前: %s, 开奖时间: %s, 时间差: %v），立即执行开奖", 
			activity.ID, now.Format("2006-01-02 15:04:05"), activity.DrawTime.Format("2006-01-02 15:04:05"), timeDiff)
		go s.executeDraw(activity.ID)
		return nil
	}
	
	// 删除旧的任务（如果存在）
	if entryID, exists := s.entries[activity.ID]; exists {
		s.cron.Remove(entryID)
		delete(s.entries, activity.ID)
	}
	
	// 生成crontab表达式（基于开奖时间）
	spec := s.timeToCronSpec(activity.DrawTime)
	
	// 添加新的定时任务
	entryID, err := s.cron.AddFunc(spec, func() {
		s.executeDraw(activity.ID)
	})
	if err != nil {
		return err
	}
	
	s.entries[activity.ID] = entryID
	log.Infof("活动%d已调度，开奖时间: %s, cron表达式: %s", activity.ID, activity.DrawTime.Format("2006-01-02 15:04:05"), spec)
	
	return nil
}

// UnscheduleActivity 取消活动的定时任务
func (s *Scheduler) UnscheduleActivity(activityID int64) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	if entryID, exists := s.entries[activityID]; exists {
		s.cron.Remove(entryID)
		delete(s.entries, activityID)
		log := logger.Get()
		log.Infof("活动%d的定时任务已取消", activityID)
	}
}

// loadPendingActivities 加载所有待开奖的活动
func (s *Scheduler) loadPendingActivities() {
	activities, err := s.activityRepo.List(nil)
	if err != nil {
		log := logger.Get()
		log.Errorf("加载待开奖活动失败: %v", err)
		return
	}
	
	now := time.Now()
	for _, activity := range activities {
		// 只调度未开奖且开奖时间未到的活动
		if activity.Status != model.ActivityStatusDrawn && now.Before(activity.DrawTime) {
			if err := s.ScheduleActivity(activity); err != nil {
				log := logger.Get()
				log.Errorf("调度活动%d失败: %v", activity.ID, err)
			}
		}
	}
	
	log := logger.Get()
	log.Infof("已加载%d个待开奖活动", len(s.entries))
}

// executeDraw 执行开奖
func (s *Scheduler) executeDraw(activityID int64) {
	log := logger.Get()
	log.Infof("开始执行活动%d的开奖任务", activityID)
	
	activity, err := s.activityRepo.GetByID(activityID)
	if err != nil {
		log.Errorf("查询活动%d失败: %v", activityID, err)
		return
	}
	
	// 执行开奖
	if err := s.drawService.AutoDraw(activity); err != nil {
		log.Errorf("活动%d开奖失败: %v", activityID, err)
		return
	}
	
	// 开奖成功后，移除定时任务
	s.UnscheduleActivity(activityID)
	log.Infof("活动%d开奖成功，定时任务已移除", activityID)
}

// timeToCronSpec 将时间转换为crontab表达式
// 格式: 秒 分 时 日 月 周
// 例如: "0 0 15 * * *" 表示每天15:00:00执行
func (s *Scheduler) timeToCronSpec(t time.Time) string {
	second := t.Second()
	minute := t.Minute()
	hour := t.Hour()
	day := t.Day()
	month := int(t.Month())
	
	// 生成crontab表达式: 秒 分 时 日 月 周
	// 周使用"?"表示不指定
	return fmt.Sprintf("%d %d %d %d %d ?", second, minute, hour, day, month)
}

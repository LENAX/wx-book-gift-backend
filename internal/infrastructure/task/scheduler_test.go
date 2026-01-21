package task

import (
	"os"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"

	"wx-book-gift/internal/domain/model"
	"wx-book-gift/internal/domain/service"
	"wx-book-gift/internal/infrastructure/db"
	repo "wx-book-gift/internal/infrastructure/db/repository"
	"wx-book-gift/pkg/config"
	"wx-book-gift/pkg/logger"
)

func setupTestDBForScheduler(t *testing.T) (*sqlx.DB, func()) {
	tmpFile := "/tmp/test_scheduler_" + time.Now().Format("20060102150405") + ".db"
	
	cfg := &config.Config{
		Database: config.DatabaseConfig{
			Type: "sqlite",
			SQLite: config.SQLiteConfig{
				Path: tmpFile,
			},
		},
		Log: config.LogConfig{
			Level:  "info",
			Format: "text",
		},
	}
	
	// 初始化日志
	logger.Init(cfg)
	
	database, err := db.NewConnection(cfg)
	if err != nil {
		t.Fatalf("连接数据库失败: %v", err)
	}
	
	err = db.Migrate(database, cfg)
	if err != nil {
		t.Fatalf("数据库迁移失败: %v", err)
	}
	
	cleanup := func() {
		database.Close()
		os.Remove(tmpFile)
	}
	
	return database, cleanup
}

func TestScheduler_ScheduleActivity(t *testing.T) {
	database, cleanup := setupTestDBForScheduler(t)
	defer cleanup()
	
	activityRepo := repo.NewActivityRepo(database)
	giftRepo := repo.NewGiftRepo(database)
	drawResultRepo := repo.NewDrawResultRepo(database)
	userRepo := repo.NewUserRepo(database)
	drawService := service.NewDrawService(activityRepo, giftRepo, drawResultRepo)
	
	scheduler := NewScheduler(activityRepo, drawService)
	scheduler.Start()
	defer scheduler.Stop()
	
	// 创建活动（未来1分钟后开奖）
	now := time.Now()
	drawTime := now.Add(1 * time.Minute)
	activity := &model.Activity{
		Name:          "调度器测试活动",
		Status:        model.ActivityStatusSigning,
		SignStartTime: now.Add(-24 * time.Hour),
		SignEndTime:   now.Add(24 * time.Hour),
		DrawTime:      drawTime,
	}
	err := activityRepo.Save(activity)
	if err != nil {
		t.Fatalf("创建活动失败: %v", err)
	}
	
	// 创建3个用户并报名
	for i := 1; i <= 3; i++ {
		user := &model.User{
			OpenID:   "scheduler_user_" + string(rune(i)),
			Nickname: "调度器用户" + string(rune(i)),
		}
		err = userRepo.Save(user)
		if err != nil {
			t.Fatalf("创建用户失败: %v", err)
		}
		
		gift := &model.Gift{
			ActivityID: activity.ID,
			UserID:     user.ID,
			BookName:   "测试书籍" + string(rune(i)),
		}
		err = giftRepo.Save(gift)
		if err != nil {
			t.Fatalf("创建礼品失败: %v", err)
		}
	}
	
	// 调度活动
	err = scheduler.ScheduleActivity(activity)
	if err != nil {
		t.Fatalf("调度活动失败: %v", err)
	}
	
	// 验证cron表达式格式
	spec := scheduler.timeToCronSpec(drawTime)
	t.Logf("生成的cron表达式: %s", spec)
	
	// 等待一段时间让任务执行（实际测试中可能需要等待更长时间）
	time.Sleep(2 * time.Second)
	
	// 验证活动状态（应该还是报名中，因为还没到开奖时间）
	updatedActivity, err := activityRepo.GetByID(activity.ID)
	if err != nil {
		t.Fatalf("查询活动失败: %v", err)
	}
	if updatedActivity.Status != model.ActivityStatusSigning {
		t.Errorf("活动状态应该还是报名中，当前状态: %d", updatedActivity.Status)
	}
	
	t.Log("✓ 测试通过：活动已成功调度")
}

func TestScheduler_TimeToCronSpec(t *testing.T) {
	scheduler := &Scheduler{}
	
	// 测试时间转换
	testTime := time.Date(2026, 1, 21, 15, 30, 45, 0, time.Local)
	spec := scheduler.timeToCronSpec(testTime)
	
	expected := "45 30 15 21 1 ?"
	if spec != expected {
		t.Errorf("cron表达式错误，期望: %s, 实际: %s", expected, spec)
	}
	
	t.Logf("✓ 测试通过：时间转换为cron表达式正确: %s", spec)
}

func TestScheduler_ImmediateDraw(t *testing.T) {
	database, cleanup := setupTestDBForScheduler(t)
	defer cleanup()
	
	activityRepo := repo.NewActivityRepo(database)
	giftRepo := repo.NewGiftRepo(database)
	drawResultRepo := repo.NewDrawResultRepo(database)
	userRepo := repo.NewUserRepo(database)
	drawService := service.NewDrawService(activityRepo, giftRepo, drawResultRepo)
	
	scheduler := NewScheduler(activityRepo, drawService)
	scheduler.Start()
	defer scheduler.Stop()
	
	// 创建活动（开奖时间已过）
	now := time.Now()
	activity := &model.Activity{
		Name:          "立即开奖测试活动",
		Status:        model.ActivityStatusSigning,
		SignStartTime: now.Add(-48 * time.Hour),
		SignEndTime:   now.Add(-24 * time.Hour),
		DrawTime:      now.Add(-1 * time.Hour), // 1小时前
	}
	err := activityRepo.Save(activity)
	if err != nil {
		t.Fatalf("创建活动失败: %v", err)
	}
	
	// 创建3个用户并报名
	for i := 1; i <= 3; i++ {
		user := &model.User{
			OpenID:   "immediate_user_" + string(rune(i)),
			Nickname: "立即开奖用户" + string(rune(i)),
		}
		err = userRepo.Save(user)
		if err != nil {
			t.Fatalf("创建用户失败: %v", err)
		}
		
		gift := &model.Gift{
			ActivityID: activity.ID,
			UserID:     user.ID,
			BookName:   "测试书籍" + string(rune(i)),
		}
		err = giftRepo.Save(gift)
		if err != nil {
			t.Fatalf("创建礼品失败: %v", err)
		}
	}
	
	// 调度活动（应该立即执行）
	err = scheduler.ScheduleActivity(activity)
	if err != nil {
		t.Fatalf("调度活动失败: %v", err)
	}
	
	// 等待执行完成
	time.Sleep(500 * time.Millisecond)
	
	// 验证活动已开奖
	updatedActivity, err := activityRepo.GetByID(activity.ID)
	if err != nil {
		t.Fatalf("查询活动失败: %v", err)
	}
	if updatedActivity.Status != model.ActivityStatusDrawn {
		t.Errorf("活动应该已开奖，当前状态: %d", updatedActivity.Status)
	}
	
	t.Log("✓ 测试通过：开奖时间已过的活动立即执行开奖")
}

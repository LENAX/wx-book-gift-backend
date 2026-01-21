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

func setupTestDBForTask(t *testing.T) (*sqlx.DB, func()) {
	tmpFile := "/tmp/test_task_" + time.Now().Format("20060102150405") + ".db"
	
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

func TestDrawTask_NoActivities(t *testing.T) {
	database, cleanup := setupTestDBForTask(t)
	defer cleanup()
	
	activityRepo := repo.NewActivityRepo(database)
	giftRepo := repo.NewGiftRepo(database)
	drawResultRepo := repo.NewDrawResultRepo(database)
	drawService := service.NewDrawService(activityRepo, giftRepo, drawResultRepo)
	
	// 执行定时任务，应该没有待开奖活动
	DrawTask(activityRepo, drawService)
	
	// 验证：没有错误，正常返回
	t.Log("✓ 测试通过：没有待开奖活动时，定时任务正常返回")
}

func TestDrawTask_SingleActivity(t *testing.T) {
	database, cleanup := setupTestDBForTask(t)
	defer cleanup()
	
	activityRepo := repo.NewActivityRepo(database)
	giftRepo := repo.NewGiftRepo(database)
	drawResultRepo := repo.NewDrawResultRepo(database)
	userRepo := repo.NewUserRepo(database)
	drawService := service.NewDrawService(activityRepo, giftRepo, drawResultRepo)
	
	// 创建测试活动（已到开奖时间）
	now := time.Now()
	activity := &model.Activity{
		Name:          "定时任务测试活动1",
		Status:        model.ActivityStatusSigning,
		SignStartTime: now.Add(-48 * time.Hour),
		SignEndTime:   now.Add(-24 * time.Hour),
		DrawTime:      now.Add(-1 * time.Hour), // 已到开奖时间
	}
	err := activityRepo.Save(activity)
	if err != nil {
		t.Fatalf("创建活动失败: %v", err)
	}
	
	// 创建3个用户并报名
	userIDs := make([]int64, 0, 3)
	for i := 1; i <= 3; i++ {
		user := &model.User{
			OpenID:   "task_user_" + string(rune(i)),
			Nickname: "定时任务用户" + string(rune(i)),
		}
		err = userRepo.Save(user)
		if err != nil {
			t.Fatalf("创建用户失败: %v", err)
		}
		userIDs = append(userIDs, user.ID)
		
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
	
	// 执行定时任务
	DrawTask(activityRepo, drawService)
	
	// 验证活动状态已更新
	updatedActivity, err := activityRepo.GetByID(activity.ID)
	if err != nil {
		t.Fatalf("查询活动失败: %v", err)
	}
	if updatedActivity.Status != model.ActivityStatusDrawn {
		t.Errorf("活动状态未更新为已开奖，当前状态: %d", updatedActivity.Status)
	}
	
	// 验证所有用户都有配对结果
	for _, userID := range userIDs {
		result, err := drawResultRepo.GetByActivityAndUserID(activity.ID, userID)
		if err != nil {
			t.Errorf("用户%d没有配对结果: %v", userID, err)
			continue
		}
		
		// 验证无自环
		if result.UserID == result.PairedUserID {
			t.Errorf("发现自环: 用户%d配对到自己", result.UserID)
		}
	}
	
	t.Log("✓ 测试通过：单个活动定时开奖成功")
}

func TestDrawTask_MultipleActivities(t *testing.T) {
	database, cleanup := setupTestDBForTask(t)
	defer cleanup()
	
	activityRepo := repo.NewActivityRepo(database)
	giftRepo := repo.NewGiftRepo(database)
	drawResultRepo := repo.NewDrawResultRepo(database)
	userRepo := repo.NewUserRepo(database)
	drawService := service.NewDrawService(activityRepo, giftRepo, drawResultRepo)
	
	now := time.Now()
	
	// 创建2个待开奖活动
	activities := make([]*model.Activity, 0, 2)
	for i := 1; i <= 2; i++ {
		activity := &model.Activity{
			Name:          "定时任务测试活动" + string(rune(i)),
			Status:        model.ActivityStatusSigning,
			SignStartTime: now.Add(-48 * time.Hour),
			SignEndTime:   now.Add(-24 * time.Hour),
			DrawTime:      now.Add(-1 * time.Hour), // 已到开奖时间
		}
		err := activityRepo.Save(activity)
		if err != nil {
			t.Fatalf("创建活动%d失败: %v", i, err)
		}
		activities = append(activities, activity)
		
		// 为每个活动创建2个用户并报名
		for j := 1; j <= 2; j++ {
			user := &model.User{
				OpenID:   "task_user_" + string(rune(i)) + "_" + string(rune(j)),
				Nickname: "用户" + string(rune(i)) + "_" + string(rune(j)),
			}
			err = userRepo.Save(user)
			if err != nil {
				t.Fatalf("创建用户失败: %v", err)
			}
			
			gift := &model.Gift{
				ActivityID: activity.ID,
				UserID:     user.ID,
				BookName:   "测试书籍" + string(rune(i)) + "_" + string(rune(j)),
			}
			err = giftRepo.Save(gift)
			if err != nil {
				t.Fatalf("创建礼品失败: %v", err)
			}
		}
	}
	
	// 执行定时任务
	DrawTask(activityRepo, drawService)
	
	// 验证所有活动都已开奖
	for _, activity := range activities {
		updatedActivity, err := activityRepo.GetByID(activity.ID)
		if err != nil {
			t.Fatalf("查询活动%d失败: %v", activity.ID, err)
		}
		if updatedActivity.Status != model.ActivityStatusDrawn {
			t.Errorf("活动%d状态未更新为已开奖，当前状态: %d", activity.ID, updatedActivity.Status)
		}
	}
	
	t.Log("✓ 测试通过：多个活动定时开奖成功")
}

func TestDrawTask_ActivityNotReachDrawTime(t *testing.T) {
	database, cleanup := setupTestDBForTask(t)
	defer cleanup()
	
	activityRepo := repo.NewActivityRepo(database)
	giftRepo := repo.NewGiftRepo(database)
	drawResultRepo := repo.NewDrawResultRepo(database)
	drawService := service.NewDrawService(activityRepo, giftRepo, drawResultRepo)
	
	// 创建活动（未到开奖时间）
	now := time.Now()
	activity := &model.Activity{
		Name:          "未到开奖时间的活动",
		Status:        model.ActivityStatusSigning,
		SignStartTime: now.Add(-24 * time.Hour),
		SignEndTime:   now.Add(24 * time.Hour),
		DrawTime:      now.Add(1 * time.Hour), // 1小时后才开奖
	}
	err := activityRepo.Save(activity)
	if err != nil {
		t.Fatalf("创建活动失败: %v", err)
	}
	
	// 执行定时任务
	DrawTask(activityRepo, drawService)
	
	// 验证活动状态未改变
	updatedActivity, err := activityRepo.GetByID(activity.ID)
	if err != nil {
		t.Fatalf("查询活动失败: %v", err)
	}
	if updatedActivity.Status != model.ActivityStatusSigning {
		t.Errorf("活动状态不应改变，当前状态: %d", updatedActivity.Status)
	}
	
	t.Log("✓ 测试通过：未到开奖时间的活动不会被开奖")
}

func TestDrawTask_AlreadyDrawnActivity(t *testing.T) {
	database, cleanup := setupTestDBForTask(t)
	defer cleanup()
	
	activityRepo := repo.NewActivityRepo(database)
	giftRepo := repo.NewGiftRepo(database)
	drawResultRepo := repo.NewDrawResultRepo(database)
	drawService := service.NewDrawService(activityRepo, giftRepo, drawResultRepo)
	
	// 创建已开奖的活动
	now := time.Now()
	activity := &model.Activity{
		Name:          "已开奖的活动",
		Status:        model.ActivityStatusDrawn,
		SignStartTime: now.Add(-48 * time.Hour),
		SignEndTime:   now.Add(-24 * time.Hour),
		DrawTime:      now.Add(-1 * time.Hour),
	}
	err := activityRepo.Save(activity)
	if err != nil {
		t.Fatalf("创建活动失败: %v", err)
	}
	
	// 执行定时任务
	DrawTask(activityRepo, drawService)
	
	// 验证活动状态未改变（仍然是已开奖）
	updatedActivity, err := activityRepo.GetByID(activity.ID)
	if err != nil {
		t.Fatalf("查询活动失败: %v", err)
	}
	if updatedActivity.Status != model.ActivityStatusDrawn {
		t.Errorf("已开奖的活动状态不应改变，当前状态: %d", updatedActivity.Status)
	}
	
	t.Log("✓ 测试通过：已开奖的活动不会被重复开奖")
}

package service

import (
	"os"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"
	
	"wx-book-gift/internal/domain/model"
	repo "wx-book-gift/internal/infrastructure/db/repository"
	"wx-book-gift/internal/infrastructure/db"
	"wx-book-gift/pkg/config"
)

func setupTestDBForDraw(t *testing.T) (*sqlx.DB, func()) {
	tmpFile := "/tmp/test_draw_" + time.Now().Format("20060102150405") + ".db"
	
	cfg := &config.Config{
		Database: config.DatabaseConfig{
			Type: "sqlite",
			SQLite: config.SQLiteConfig{
				Path: tmpFile,
			},
		},
	}
	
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

func TestDrawService_GenerateCirclePair(t *testing.T) {
	database, cleanup := setupTestDBForDraw(t)
	defer cleanup()
	
	activityRepo := repo.NewActivityRepo(database)
	giftRepo := repo.NewGiftRepo(database)
	drawResultRepo := repo.NewDrawResultRepo(database)
	
	service := NewDrawService(activityRepo, giftRepo, drawResultRepo)
	
	t.Run("3人配对-无自环", func(t *testing.T) {
		userIDs := []int64{1, 2, 3}
		pairedMap, err := service.generateCirclePair(userIDs)
		if err != nil {
			t.Fatalf("生成配对失败: %v", err)
		}
		
		// 验证无自环
		for userID, pairedID := range pairedMap {
			if userID == pairedID {
				t.Errorf("发现自环: 用户%d配对到自己", userID)
			}
		}
		
		// 验证闭环
		visited := make(map[int64]bool)
		current := int64(1)
		for i := 0; i < len(userIDs); i++ {
			if visited[current] {
				t.Errorf("发现重复访问: %d", current)
			}
			visited[current] = true
			current = pairedMap[current]
		}
		
		// 验证所有用户都被访问
		if len(visited) != len(userIDs) {
			t.Errorf("闭环不完整，访问了%d个用户，期望%d个", len(visited), len(userIDs))
		}
	})
	
	t.Run("4人配对-无自环", func(t *testing.T) {
		userIDs := []int64{1, 2, 3, 4}
		pairedMap, err := service.generateCirclePair(userIDs)
		if err != nil {
			t.Fatalf("生成配对失败: %v", err)
		}
		
		// 验证无自环
		for userID, pairedID := range pairedMap {
			if userID == pairedID {
				t.Errorf("发现自环: 用户%d配对到自己", userID)
			}
		}
		
		// 验证闭环
		visited := make(map[int64]bool)
		current := int64(1)
		for i := 0; i < len(userIDs); i++ {
			if visited[current] {
				t.Errorf("发现重复访问: %d", current)
			}
			visited[current] = true
			current = pairedMap[current]
		}
		
		if len(visited) != len(userIDs) {
			t.Errorf("闭环不完整，访问了%d个用户，期望%d个", len(visited), len(userIDs))
		}
	})
	
	t.Run("5人配对-无自环", func(t *testing.T) {
		userIDs := []int64{1, 2, 3, 4, 5}
		pairedMap, err := service.generateCirclePair(userIDs)
		if err != nil {
			t.Fatalf("生成配对失败: %v", err)
		}
		
		// 验证无自环
		for userID, pairedID := range pairedMap {
			if userID == pairedID {
				t.Errorf("发现自环: 用户%d配对到自己", userID)
			}
		}
		
		// 验证闭环
		visited := make(map[int64]bool)
		current := int64(1)
		for i := 0; i < len(userIDs); i++ {
			if visited[current] {
				t.Errorf("发现重复访问: %d", current)
			}
			visited[current] = true
			current = pairedMap[current]
		}
		
		if len(visited) != len(userIDs) {
			t.Errorf("闭环不完整，访问了%d个用户，期望%d个", len(visited), len(userIDs))
		}
	})
}

func TestDrawService_AutoDraw(t *testing.T) {
	database, cleanup := setupTestDBForDraw(t)
	defer cleanup()
	
	activityRepo := repo.NewActivityRepo(database)
	giftRepo := repo.NewGiftRepo(database)
	drawResultRepo := repo.NewDrawResultRepo(database)
	userRepo := repo.NewUserRepo(database)
	
	service := NewDrawService(activityRepo, giftRepo, drawResultRepo)
	
	// 创建测试活动
	now := time.Now()
	activity := &model.Activity{
		Name:          "测试开奖活动",
		Status:        model.ActivityStatusSigning,
		SignStartTime: now.Add(-48 * time.Hour),
		SignEndTime:   now.Add(-24 * time.Hour),
		DrawTime:      now.Add(-1 * time.Hour), // 已到开奖时间
	}
	err := activityRepo.Save(activity)
	if err != nil {
		t.Fatalf("创建活动失败: %v", err)
	}
	
	// 创建3个测试用户并报名
	userIDs := make([]int64, 0, 3)
	for i := 1; i <= 3; i++ {
		user := &model.User{
			OpenID:   "test_openid_draw_" + string(rune(i)),
			Nickname: "测试用户" + string(rune(i)),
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
	
	// 执行开奖
	err = service.AutoDraw(activity)
	if err != nil {
		t.Fatalf("开奖失败: %v", err)
	}
	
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
	
	// 验证闭环
	visited := make(map[int64]bool)
	current := userIDs[0]
	for i := 0; i < len(userIDs); i++ {
		if visited[current] {
			t.Errorf("发现重复访问: %d", current)
		}
		visited[current] = true
		
		result, err := drawResultRepo.GetByActivityAndUserID(activity.ID, current)
		if err != nil {
			t.Fatalf("查询配对结果失败: %v", err)
		}
		current = result.PairedUserID
	}
	
	if len(visited) != len(userIDs) {
		t.Errorf("闭环不完整，访问了%d个用户，期望%d个", len(visited), len(userIDs))
	}
}

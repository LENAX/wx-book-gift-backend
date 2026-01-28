package e2e

import (
	"os"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"

	"wx-book-gift/internal/application"
	"wx-book-gift/internal/domain/model"
	"wx-book-gift/internal/domain/service"
	"wx-book-gift/internal/infrastructure/db"
	repo "wx-book-gift/internal/infrastructure/db/repository"
	"wx-book-gift/internal/infrastructure/task"
	"wx-book-gift/pkg/config"
	"wx-book-gift/pkg/logger"
)

func setupE2EDBForApp(t *testing.T) (*sqlx.DB, func()) {
	tmpFile := "/tmp/test_e2e_app_" + time.Now().Format("20060102150405") + ".db"
	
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

// TestAppServiceFullFlow E2E测试：应用服务层完整流程
// 测试：创建活动 -> 启用活动 -> 等待开奖 -> 开奖获取结果
func TestAppServiceFullFlow(t *testing.T) {
	database, cleanup := setupE2EDBForApp(t)
	defer cleanup()
	
	// 创建仓库
	userRepo := repo.NewUserRepo(database)
	activityRepo := repo.NewActivityRepo(database)
	giftRepo := repo.NewGiftRepo(database)
	drawResultRepo := repo.NewDrawResultRepo(database)
	
	// 创建领域服务
	signupService := service.NewSignupService(activityRepo, giftRepo, userRepo)
	drawService := service.NewDrawService(activityRepo, giftRepo, drawResultRepo)
	resultQueryService := service.NewResultQueryService(drawResultRepo, userRepo, giftRepo)
	
	// 创建定时任务调度器
	scheduler := task.NewScheduler(activityRepo, drawService)
	scheduler.Start()
	defer scheduler.Stop()
	
	// 创建应用服务
	userApp := application.NewUserApp(userRepo, activityRepo, giftRepo, signupService, resultQueryService)
	adminApp := application.NewAdminApp(database, activityRepo, giftRepo, drawResultRepo, userRepo, scheduler)
	
	now := time.Now()
	
	// 步骤1：管理员创建活动（初始状态为报名中）
	t.Log("=== 步骤1：创建活动 ===")
	createReq := &application.CreateActivityRequest{
		Name:          "应用服务E2E测试活动",
		SignStartTime: now.Add(-24 * time.Hour),
		SignEndTime:   now.Add(24 * time.Hour),
		DrawTime:      now.Add(2 * time.Second), // 2秒后开奖，便于测试
	}
	
	activityID, err := adminApp.CreateActivity(createReq)
	if err != nil {
		t.Fatalf("创建活动失败: %v", err)
	}
	t.Logf("✓ 活动创建成功，活动ID: %d", activityID)
	
	// 验证活动状态为报名中
	activities, err := adminApp.QueryActivity(&activityID, nil)
	if err != nil {
		t.Fatalf("查询活动失败: %v", err)
	}
	if len(activities) != 1 {
		t.Fatalf("查询活动数量错误，期望1个，实际%d个", len(activities))
	}
	if activities[0].Status != model.ActivityStatusSigning {
		t.Errorf("活动状态错误，期望%d（报名中），实际%d", model.ActivityStatusSigning, activities[0].Status)
	}
	t.Logf("✓ 活动状态验证：报名中")
	
	// 步骤2：启用活动（如果活动状态不是报名中，更新为报名中）
	t.Log("=== 步骤2：启用活动（确保活动为报名中状态）===")
	statusSigning := model.ActivityStatusSigning
	updateReq := &application.UpdateActivityRequest{
		ActivityID: activityID,
		Status:     &statusSigning,
	}
	err = adminApp.UpdateActivity(updateReq)
	if err != nil {
		t.Fatalf("更新活动状态失败: %v", err)
	}
	t.Logf("✓ 活动已启用（状态：报名中）")
	
	// 步骤3：用户报名
	t.Log("=== 步骤3：用户报名 ===")
	userIDs := make([]int64, 0, 3)
	for i := 1; i <= 3; i++ {
		// 先注册用户
		openid := "app_e2e_user_" + string(rune(i))
		userID, err := userApp.Register(openid, "应用测试用户"+string(rune(i)), "")
		if err != nil {
			t.Fatalf("注册用户%d失败: %v", i, err)
		}
		userIDs = append(userIDs, userID)
		
		// 报名
		signupReq := &application.SignupRequest{
			UserID:           userID,
			ActivityID:       activityID,
			BookName:         "测试书籍" + string(rune(i)),
			BookDesc:         "测试描述" + string(rune(i)),
			ReceiverName:     "收件人" + string(rune(i)),
			ReceiverMobile:   "1380013800" + string(rune(i)),
			ReceiverProvince: "广东省",
			ReceiverCity:     "深圳市",
			ReceiverArea:     "南山区",
			ReceiverDetail:   "测试地址" + string(rune(i)),
		}
		
		err = userApp.Signup(signupReq)
		if err != nil {
			t.Fatalf("用户%d报名失败: %v", i, err)
		}
		t.Logf("✓ 用户%d报名成功，用户ID: %d", i, userID)
	}
	
	// 验证报名名单
	signupList, err := adminApp.QuerySignupList(activityID, nil)
	if err != nil {
		t.Fatalf("查询报名名单失败: %v", err)
	}
	if len(signupList) != 3 {
		t.Errorf("报名人数错误，期望3人，实际%d人", len(signupList))
	}
	t.Logf("✓ 报名名单验证：共%d人", len(signupList))
	
	// 步骤4：等待开奖（模拟时间推进）
	t.Log("=== 步骤4：等待开奖时间 ===")
	// 更新活动开奖时间为1秒前，触发立即开奖
	updateTimeReq := &application.UpdateActivityRequest{
		ActivityID: activityID,
		DrawTime:   now.Add(-1 * time.Second),
	}
	err = adminApp.UpdateActivity(updateTimeReq)
	if err != nil {
		t.Fatalf("更新开奖时间失败: %v", err)
	}
	
	// 等待调度器执行开奖（最多等待3秒）
	timeout := time.After(3 * time.Second)
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	
	drawCompleted := false
	for !drawCompleted {
		select {
		case <-timeout:
			t.Fatalf("等待开奖超时")
		case <-ticker.C:
			activities, _ := adminApp.QueryActivity(&activityID, nil)
			if len(activities) > 0 && activities[0].Status == model.ActivityStatusDrawn {
				drawCompleted = true
			}
		}
	}
	t.Logf("✓ 开奖完成，活动状态：已开奖")
	
	// 步骤5：获取开奖结果
	t.Log("=== 步骤5：获取开奖结果 ===")
	
	// 5.1 用户查询配对结果
	for i, userID := range userIDs {
		result, err := userApp.QueryDrawResult(activityID, userID)
		if err != nil {
			t.Errorf("用户%d查询结果失败: %v", i+1, err)
			continue
		}
		
		if result.PairedUserID == 0 {
			t.Errorf("用户%d的配对结果为空", userID)
		}
		t.Logf("✓ 用户%d查询结果成功，配对用户: %s (ID: %d)", i+1, result.PairedNickname, result.PairedUserID)
	}
	
	// 5.2 管理员查询抽奖结果
	drawResults, err := adminApp.QueryDrawResult(activityID, nil)
	if err != nil {
		t.Fatalf("管理员查询抽奖结果失败: %v", err)
	}
	if len(drawResults) != 3 {
		t.Errorf("抽奖结果数量错误，期望3条，实际%d条", len(drawResults))
	}
	
	// 验证配对结果
	results := make(map[int64]int64)
	for _, result := range drawResults {
		// 验证无自环
		if result.UserID == result.PairedUserID {
			t.Errorf("发现自环: 用户%d配对到自己", result.UserID)
		}
		results[result.UserID] = result.PairedUserID
		t.Logf("✓ 配对关系：用户%d (%s) -> 用户%d (%s)", 
			result.UserID, result.UserNickname,
			result.PairedUserID, result.PairedNickname)
	}
	
	// 验证闭环
	visited := make(map[int64]bool)
	current := userIDs[0]
	for i := 0; i < len(userIDs); i++ {
		if visited[current] {
			t.Errorf("发现重复访问: %d", current)
		}
		visited[current] = true
		current = results[current]
	}
	
	if len(visited) != len(userIDs) {
		t.Errorf("闭环不完整，访问了%d个用户，期望%d个", len(visited), len(userIDs))
	}
	t.Logf("✓ 闭环验证成功")
	
	t.Log("=== E2E测试（应用服务层）：完整流程测试通过 ===")
}

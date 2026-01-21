package e2e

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
)

func setupE2EDB(t *testing.T) (*sqlx.DB, func()) {
	tmpFile := "/tmp/test_e2e_" + time.Now().Format("20060102150405") + ".db"
	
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

// TestFullFlow E2E测试：完整业务流程
func TestFullFlow(t *testing.T) {
	database, cleanup := setupE2EDB(t)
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
	
	// 步骤1：管理员创建活动
	now := time.Now()
	activity := &model.Activity{
		Name:          "E2E测试活动",
		Status:        model.ActivityStatusSigning,
		SignStartTime: now.Add(-24 * time.Hour),
		SignEndTime:   now.Add(24 * time.Hour),
		DrawTime:      now.Add(1 * time.Hour), // 1小时后开奖
	}
	err := activityRepo.Save(activity)
	if err != nil {
		t.Fatalf("创建活动失败: %v", err)
	}
	t.Logf("✓ 步骤1：创建活动成功，活动ID: %d", activity.ID)
	
	// 步骤2：3个用户报名
	userIDs := make([]int64, 0, 3)
	for i := 1; i <= 3; i++ {
		user := &model.User{
			OpenID:          "e2e_user_" + string(rune(i)),
			Nickname:        "E2E用户" + string(rune(i)),
			ReceiverName:    "收件人" + string(rune(i)),
			ReceiverMobile:  "1380013800" + string(rune(i)),
			ReceiverProvince: "广东省",
			ReceiverCity:    "深圳市",
			ReceiverArea:    "南山区",
			ReceiverDetail:  "测试地址" + string(rune(i)),
		}
		
		gift := &model.Gift{
			ActivityID: activity.ID,
			UserID:     user.ID,
			BookName:   "测试书籍" + string(rune(i)),
			BookDesc:   "测试描述" + string(rune(i)),
		}
		
		err := signupService.DoSignup(user, gift)
		if err != nil {
			t.Fatalf("用户%d报名失败: %v", i, err)
		}
		
		// 获取保存后的用户ID
		savedUser, err := userRepo.GetByOpenID(user.OpenID)
		if err != nil {
			t.Fatalf("查询用户失败: %v", err)
		}
		userIDs = append(userIDs, savedUser.ID)
		t.Logf("✓ 步骤2：用户%d报名成功，用户ID: %d", i, savedUser.ID)
	}
	
	// 步骤3：管理员查看报名名单
	gifts, err := giftRepo.ListByActivityID(activity.ID)
	if err != nil {
		t.Fatalf("查询报名名单失败: %v", err)
	}
	if len(gifts) != 3 {
		t.Errorf("报名人数错误，期望3人，实际%d人", len(gifts))
	}
	t.Logf("✓ 步骤3：查看报名名单成功，共%d人", len(gifts))
	
	// 步骤4：等待开奖时间（模拟时间推进）
	activity.DrawTime = now.Add(-1 * time.Minute) // 设置为1分钟前
	err = activityRepo.Update(activity)
	if err != nil {
		t.Fatalf("更新活动时间失败: %v", err)
	}
	
	// 步骤5：执行开奖
	err = drawService.AutoDraw(activity)
	if err != nil {
		t.Fatalf("开奖失败: %v", err)
	}
	t.Logf("✓ 步骤5：开奖成功")
	
	// 步骤6：验证开奖结果
	updatedActivity, err := activityRepo.GetByID(activity.ID)
	if err != nil {
		t.Fatalf("查询活动失败: %v", err)
	}
	if updatedActivity.Status != model.ActivityStatusDrawn {
		t.Errorf("活动状态错误，期望%d，实际%d", model.ActivityStatusDrawn, updatedActivity.Status)
	}
	
	// 验证所有用户都有配对结果
	results := make(map[int64]int64)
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
		
		results[result.UserID] = result.PairedUserID
		t.Logf("✓ 用户%d配对到用户%d", result.UserID, result.PairedUserID)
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
	t.Logf("✓ 步骤6：验证闭环成功")
	
	// 步骤7：用户查询配对结果
	for _, userID := range userIDs {
		result, err := resultQueryService.GetDrawResult(activity.ID, userID)
		if err != nil {
			t.Errorf("用户%d查询结果失败: %v", userID, err)
			continue
		}
		
		if result.PairedUserID == 0 {
			t.Errorf("用户%d的配对结果为空", userID)
		}
		t.Logf("✓ 用户%d查询结果成功，配对用户: %s", userID, result.PairedNickname)
	}
	
	// 步骤8：管理员查看抽奖结果
	drawResults, err := drawResultRepo.ListByActivityID(activity.ID)
	if err != nil {
		t.Fatalf("查询抽奖结果失败: %v", err)
	}
	if len(drawResults) != 3 {
		t.Errorf("抽奖结果数量错误，期望3条，实际%d条", len(drawResults))
	}
	t.Logf("✓ 步骤8：管理员查看抽奖结果成功，共%d条", len(drawResults))
	
	t.Log("✓ E2E测试：完整业务流程测试通过")
}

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

func setupTestDBForResult(t *testing.T) (*sqlx.DB, func()) {
	tmpFile := "/tmp/test_result_" + time.Now().Format("20060102150405") + ".db"
	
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

func TestResultQueryService_GetDrawResult(t *testing.T) {
	database, cleanup := setupTestDBForResult(t)
	defer cleanup()
	
	drawResultRepo := repo.NewDrawResultRepo(database)
	userRepo := repo.NewUserRepo(database)
	giftRepo := repo.NewGiftRepo(database)
	
	service := NewResultQueryService(drawResultRepo, userRepo, giftRepo)
	
	// 创建测试活动
	activityID := int64(1)
	
	// 创建用户1（查询者）
	user1 := &model.User{
		OpenID:   "test_openid_result_1",
		Nickname: "查询用户",
	}
	err := userRepo.Save(user1)
	if err != nil {
		t.Fatalf("创建用户失败: %v", err)
	}
	
	// 创建用户2（配对用户）
	user2 := &model.User{
		OpenID:          "test_openid_result_2",
		Nickname:        "配对用户",
		ReceiverName:    "收件人",
		ReceiverMobile:  "13800138000",
		ReceiverProvince: "广东省",
		ReceiverCity:    "深圳市",
		ReceiverArea:    "南山区",
		ReceiverDetail:  "测试地址",
	}
	err = userRepo.Save(user2)
	if err != nil {
		t.Fatalf("创建用户失败: %v", err)
	}
	
	// 创建配对结果
	drawResult := &model.DrawResult{
		ActivityID:   activityID,
		UserID:       user1.ID,
		PairedUserID: user2.ID,
	}
	err = drawResultRepo.Save(drawResult)
	if err != nil {
		t.Fatalf("创建配对结果失败: %v", err)
	}
	
	// 创建配对用户的礼品
	gift := &model.Gift{
		ActivityID:  activityID,
		UserID:      user2.ID,
		BookName:    "测试书籍",
		BookDesc:    "测试描述",
		UserMessage: "测试寄语",
	}
	err = giftRepo.Save(gift)
	if err != nil {
		t.Fatalf("创建礼品失败: %v", err)
	}
	
	// 查询结果
	result, err := service.GetDrawResult(activityID, user1.ID)
	if err != nil {
		t.Fatalf("查询结果失败: %v", err)
	}
	
	// 验证结果
	if result.PairedUserID != user2.ID {
		t.Errorf("配对用户ID错误，期望%d，实际%d", user2.ID, result.PairedUserID)
	}
	if result.PairedNickname != user2.Nickname {
		t.Errorf("配对用户昵称错误，期望%s，实际%s", user2.Nickname, result.PairedNickname)
	}
	if result.PairedBookName != gift.BookName {
		t.Errorf("配对书籍名称错误，期望%s，实际%s", gift.BookName, result.PairedBookName)
	}
	if result.PairedReceiverName != user2.ReceiverName {
		t.Errorf("收件人姓名错误，期望%s，实际%s", user2.ReceiverName, result.PairedReceiverName)
	}
}

package service

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"

	"wx-book-gift/internal/domain/model"
	"wx-book-gift/internal/infrastructure/db"
	repo "wx-book-gift/internal/infrastructure/db/repository"
	"wx-book-gift/pkg/config"
)

func setupTestDB(t *testing.T) (*sqlx.DB, func()) {
	// 创建临时数据库文件
	tmpFile := "/tmp/test_signup_" + time.Now().Format("20060102150405") + ".db"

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

	// 执行迁移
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

func TestSignupService_ValidateSignup(t *testing.T) {
	database, cleanup := setupTestDB(t)
	defer cleanup()

	activityRepo := repo.NewActivityRepo(database)
	giftRepo := repo.NewGiftRepo(database)
	userRepo := repo.NewUserRepo(database)

	service := NewSignupService(activityRepo, giftRepo, userRepo)

	// 创建测试活动
	now := time.Now()
	activity := &model.Activity{
		Name:          "测试活动",
		Status:        model.ActivityStatusSigning,
		SignStartTime: now.Add(-24 * time.Hour),
		SignEndTime:   now.Add(24 * time.Hour),
		DrawTime:      now.Add(48 * time.Hour),
	}
	err := activityRepo.Save(activity)
	if err != nil {
		t.Fatalf("创建活动失败: %v", err)
	}

	// 创建测试用户
	user := &model.User{
		OpenID:   "test_openid_1",
		Nickname: "测试用户1",
	}
	err = userRepo.Save(user)
	if err != nil {
		t.Fatalf("创建用户失败: %v", err)
	}

	t.Run("正常报名", func(t *testing.T) {
		err := service.ValidateSignup(activity, user.ID)
		if err != nil {
			t.Errorf("正常报名应该成功，但返回错误: %v", err)
		}
	})

	t.Run("活动已截止", func(t *testing.T) {
		activity.Status = model.ActivityStatusClosed
		err := activityRepo.Update(activity)
		if err != nil {
			t.Fatalf("更新活动失败: %v", err)
		}

		err = service.ValidateSignup(activity, user.ID)
		if err == nil {
			t.Error("活动已截止应该返回错误")
		}
		if err != nil && !strings.Contains(err.Error(), "已截止报名") {
			t.Errorf("错误信息应该包含'已截止报名'，实际: %v", err)
		}

		// 恢复状态
		activity.Status = model.ActivityStatusSigning
		activityRepo.Update(activity)
	})

	t.Run("不在报名时间范围内", func(t *testing.T) {
		activity.SignStartTime = now.Add(1 * time.Hour)
		err := activityRepo.Update(activity)
		if err != nil {
			t.Fatalf("更新活动失败: %v", err)
		}

		err = service.ValidateSignup(activity, user.ID)
		if err == nil {
			t.Error("不在报名时间范围内应该返回错误")
		}
		if err != nil && !strings.Contains(err.Error(), "不在报名时间范围内") {
			t.Errorf("错误信息应该包含'不在报名时间范围内'，实际: %v", err)
		}

		// 恢复时间
		activity.SignStartTime = now.Add(-24 * time.Hour)
		activityRepo.Update(activity)
	})

	t.Run("重复报名", func(t *testing.T) {
		// 先报名一次
		gift := &model.Gift{
			ActivityID: activity.ID,
			UserID:     user.ID,
			BookName:   "测试书籍",
		}
		err := giftRepo.Save(gift)
		if err != nil {
			t.Fatalf("创建礼品失败: %v", err)
		}

		// 再次报名应该失败
		err = service.ValidateSignup(activity, user.ID)
		if err == nil {
			t.Error("重复报名应该返回错误")
		}
		if err != nil && !strings.Contains(err.Error(), "已报名") {
			t.Errorf("错误信息应该包含'已报名'，实际: %v", err)
		}
	})
}

func TestSignupService_DoSignup(t *testing.T) {
	database, cleanup := setupTestDB(t)
	defer cleanup()

	activityRepo := repo.NewActivityRepo(database)
	giftRepo := repo.NewGiftRepo(database)
	userRepo := repo.NewUserRepo(database)

	service := NewSignupService(activityRepo, giftRepo, userRepo)

	// 创建测试活动
	now := time.Now()
	activity := &model.Activity{
		Name:          "测试活动",
		Status:        model.ActivityStatusSigning,
		SignStartTime: now.Add(-24 * time.Hour),
		SignEndTime:   now.Add(24 * time.Hour),
		DrawTime:      now.Add(48 * time.Hour),
	}
	err := activityRepo.Save(activity)
	if err != nil {
		t.Fatalf("创建活动失败: %v", err)
	}

	// 创建测试用户
	user := &model.User{
		OpenID:           "test_openid_2",
		Nickname:         "测试用户2",
		ReceiverName:     "收件人",
		ReceiverMobile:   "13800138000",
		ReceiverProvince: "广东省",
		ReceiverCity:     "深圳市",
		ReceiverArea:     "南山区",
		ReceiverDetail:   "测试地址",
	}

	gift := &model.Gift{
		ActivityID: activity.ID,
		UserID:     user.ID,
		BookName:   "测试书籍",
		BookDesc:   "测试描述",
	}

	err = service.DoSignup(user, gift)
	if err != nil {
		t.Fatalf("报名失败: %v", err)
	}

	// 验证用户已保存
	savedUser, err := userRepo.GetByOpenID(user.OpenID)
	if err != nil {
		t.Fatalf("查询用户失败: %v", err)
	}
	if savedUser.Nickname != user.Nickname {
		t.Errorf("用户昵称不匹配，期望%s，实际%s", user.Nickname, savedUser.Nickname)
	}

	// 验证礼品已保存
	savedGift, err := giftRepo.GetByActivityAndUserID(activity.ID, savedUser.ID)
	if err != nil {
		t.Fatalf("查询礼品失败: %v", err)
	}
	if savedGift.BookName != gift.BookName {
		t.Errorf("书籍名称不匹配，期望%s，实际%s", gift.BookName, savedGift.BookName)
	}
}

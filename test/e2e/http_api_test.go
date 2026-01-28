package e2e

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"

	"wx-book-gift/internal/api"
	"wx-book-gift/internal/application"
	"wx-book-gift/internal/domain/model"
	"wx-book-gift/internal/domain/service"
	"wx-book-gift/internal/infrastructure/db"
	repo "wx-book-gift/internal/infrastructure/db/repository"
	"wx-book-gift/internal/infrastructure/task"
	"wx-book-gift/internal/infrastructure/wechat"
	"wx-book-gift/pkg/config"
	"wx-book-gift/pkg/logger"
)

func setupE2EHTTPServer(t *testing.T) (*httptest.Server, *sqlx.DB, func()) {
	tmpFile := "/tmp/test_e2e_http_" + time.Now().Format("20060102150405") + ".db"

	cfg := &config.Config{
		Server: config.ServerConfig{
			Port: 8080,
			Mode: "debug",
			CORS: config.CORSConfig{
				AllowOrigins:     []string{"http://localhost:3000", "http://localhost:5173"},
				AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
				AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Requested-With"},
				ExposeHeaders:    []string{"Content-Length"},
				AllowCredentials: true,
				MaxAge:           43200,
			},
		},
		Database: config.DatabaseConfig{
			Type: "sqlite",
			SQLite: config.SQLiteConfig{
				Path: tmpFile,
			},
		},
		Wechat: config.WechatConfig{
			OfficialAccount: config.WechatAppConfig{AppID: "test_oa_appid", AppSecret: "test_oa_secret"},
			Miniprogram:     config.WechatAppConfig{AppID: "test_mp_appid", AppSecret: "test_mp_secret"},
		},
		Log: config.LogConfig{
			Level:  "debug", // 使用debug级别以便查看详细日志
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

	// 创建应用服务
	userApp := application.NewUserApp(userRepo, activityRepo, giftRepo, signupService, resultQueryService)
	adminApp := application.NewAdminApp(database, activityRepo, giftRepo, drawResultRepo, userRepo, scheduler)

	// 创建微信授权服务
	wechatAuth := wechat.NewWechatAuth(cfg)

	// 设置路由
	gin.SetMode(gin.TestMode)
	router := api.SetupRouter(cfg, userApp, adminApp, wechatAuth, nil)

	server := httptest.NewServer(router)

	cleanup := func() {
		scheduler.Stop()
		server.Close()
		database.Close()
		os.Remove(tmpFile)
	}

	return server, database, cleanup
}

// TestHTTPAPIFullFlow E2E测试：HTTP API层完整流程
// 测试：创建活动 -> 启用活动 -> 等待开奖 -> 开奖获取结果
func TestHTTPAPIFullFlow(t *testing.T) {
	server, database, cleanup := setupE2EHTTPServer(t)
	defer cleanup()

	// 预先创建测试用户（模拟微信授权后的用户）
	userRepo := repo.NewUserRepo(database)
	userIDs := make([]int64, 0, 3)
	for i := 1; i <= 3; i++ {
		user := &model.User{
			OpenID:   "http_e2e_user_" + strconv.Itoa(i),
			Nickname: "HTTP测试用户" + strconv.Itoa(i),
		}
		err := userRepo.Save(user)
		if err != nil {
			t.Fatalf("创建测试用户%d失败: %v", i, err)
		}
		userIDs = append(userIDs, user.ID)
	}
	t.Logf("✓ 预先创建3个测试用户，用户ID: %v", userIDs)

	now := time.Now()

	// 步骤1：管理员创建活动
	t.Log("=== 步骤1：通过HTTP API创建活动 ===")
	createActivityReq := map[string]interface{}{
		"name":            "HTTP API E2E测试活动",
		"sign_start_time": now.Add(-24 * time.Hour).Format("2006-01-02 15:04:05"),
		"sign_end_time":   now.Add(24 * time.Hour).Format("2006-01-02 15:04:05"),
		"draw_time":       now.Add(2 * time.Second).Format("2006-01-02 15:04:05"), // 2秒后开奖
	}

	body, _ := json.Marshal(createActivityReq)
	resp, err := http.Post(server.URL+"/api/admin/activity/create", "application/json", bytes.NewBuffer(body))
	if err != nil {
		t.Fatalf("创建活动请求失败: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("创建活动失败，状态码: %d", resp.StatusCode)
	}

	var createResp map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&createResp); err != nil {
		t.Fatalf("解析响应失败: %v", err)
	}

	if createResp["code"].(float64) != 0 {
		t.Fatalf("创建活动返回错误: %v", createResp["msg"])
	}

	activityID := int64(createResp["data"].(map[string]interface{})["activity_id"].(float64))
	t.Logf("✓ 活动创建成功，活动ID: %d", activityID)

	// 验证活动状态
	resp, err = http.Get(server.URL + "/api/admin/activity/query?activity_id=" + strconv.FormatInt(activityID, 10))
	if err != nil {
		t.Fatalf("查询活动请求失败: %v", err)
	}
	defer resp.Body.Close()

	var queryResp map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&queryResp)
	activities := queryResp["data"].([]interface{})
	if len(activities) != 1 {
		t.Fatalf("查询活动数量错误，期望1个，实际%d个", len(activities))
	}

	activityData := activities[0].(map[string]interface{})
	status := int(activityData["status"].(float64))
	if status != 0 { // 0 = ActivityStatusSigning
		t.Errorf("活动状态错误，期望0（报名中），实际%d", status)
	}
	t.Logf("✓ 活动状态验证：报名中")

	// 步骤2：启用活动（确保活动为报名中状态）
	t.Log("=== 步骤2：通过HTTP API启用活动 ===")
	updateActivityReq := map[string]interface{}{
		"activity_id": activityID,
		"status":      0, // 报名中
	}

	body, _ = json.Marshal(updateActivityReq)
	req, _ := http.NewRequest("PUT", server.URL+"/api/admin/activity/update", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("更新活动请求失败: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("更新活动失败，状态码: %d", resp.StatusCode)
	}

	var updateResp map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&updateResp)
	if updateResp["code"].(float64) != 0 {
		t.Fatalf("更新活动返回错误: %v", updateResp["msg"])
	}
	t.Logf("✓ 活动已启用（状态：报名中）")

	// 步骤3：用户报名
	t.Log("=== 步骤3：通过HTTP API用户报名 ===")

	for i, userID := range userIDs {
		// 报名
		signupReq := map[string]interface{}{
			"user_id":           userID,
			"activity_id":       activityID,
			"book_name":         "HTTP测试书籍" + strconv.Itoa(i+1),
			"book_desc":         "HTTP测试描述" + strconv.Itoa(i+1),
			"receiver_name":     "收件人" + strconv.Itoa(i+1),
			"receiver_mobile":   "1380013800" + strconv.Itoa(i+1),
			"receiver_province": "广东省",
			"receiver_city":     "深圳市",
			"receiver_area":     "南山区",
			"receiver_detail":   "HTTP测试地址" + strconv.Itoa(i+1),
		}

		body, _ := json.Marshal(signupReq)
		resp, err := http.Post(server.URL+"/api/user/signup", "application/json", bytes.NewBuffer(body))
		if err != nil {
			t.Fatalf("报名请求失败: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("报名失败，状态码: %d", resp.StatusCode)
		}

		var signupResp map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&signupResp)
		if signupResp["code"].(float64) != 0 {
			t.Fatalf("报名返回错误: %v", signupResp["msg"])
		}
		t.Logf("✓ 用户%d报名成功，用户ID: %d", i+1, userID)
	}

	// 验证报名名单
	resp, err = http.Get(server.URL + "/api/admin/signup/query?activity_id=" + strconv.FormatInt(activityID, 10))
	if err != nil {
		t.Fatalf("查询报名名单请求失败: %v", err)
	}
	defer resp.Body.Close()

	var signupResp map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&signupResp)
	if signupResp["code"].(float64) != 0 {
		t.Fatalf("查询报名名单返回错误: %v", signupResp["msg"])
	}
	signupList := signupResp["data"].([]interface{})
	if len(signupList) != 3 {
		t.Errorf("报名人数错误，期望3人，实际%d人", len(signupList))
	}
	t.Logf("✓ 报名名单验证：共%d人", len(signupList))

	// 步骤4：等待开奖（更新开奖时间为过去）
	t.Log("=== 步骤4：通过HTTP API更新开奖时间，触发立即开奖 ===")
	// 等待一小段时间确保报名数据已保存
	time.Sleep(100 * time.Millisecond)

	updateTimeReq := map[string]interface{}{
		"activity_id": activityID,
		"draw_time":   now.Add(-1 * time.Second).Format("2006-01-02 15:04:05"),
	}

	body, _ = json.Marshal(updateTimeReq)
	req, _ = http.NewRequest("PUT", server.URL+"/api/admin/activity/update", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("更新开奖时间请求失败: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("更新开奖时间失败，状态码: %d", resp.StatusCode)
	}

	var updateTimeResp map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&updateTimeResp)
	if updateTimeResp["code"].(float64) != 0 {
		t.Fatalf("更新开奖时间返回错误: %v", updateTimeResp["msg"])
	}

	// 等待调度器重新调度并执行（因为时间已过，应该立即执行）
	// ScheduleActivity检测到时间已过会立即执行（通过go routine），但需要时间
	time.Sleep(1 * time.Second)

	// 等待调度器执行开奖（最多等待5秒）
	// 因为更新开奖时间为过去时，调度器会立即执行（通过go routine）
	timeout := time.After(5 * time.Second)
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	drawCompleted := false
	for !drawCompleted {
		select {
		case <-timeout:
			// 如果超时，检查活动状态，可能是已经开奖了但状态还没更新
			resp, _ := http.Get(server.URL + "/api/admin/activity/query?activity_id=" + strconv.FormatInt(activityID, 10))
			if resp != nil && resp.StatusCode == http.StatusOK {
				var statusResp map[string]interface{}
				json.NewDecoder(resp.Body).Decode(&statusResp)
				resp.Body.Close()

				if statusResp["code"].(float64) == 0 {
					activities := statusResp["data"].([]interface{})
					if len(activities) > 0 {
						activityData := activities[0].(map[string]interface{})
						status := int(activityData["status"].(float64))
						if status == 2 { // 2 = ActivityStatusDrawn
							drawCompleted = true
							break
						}
					}
				}
			}
			if !drawCompleted {
				t.Fatalf("等待开奖超时，活动可能未开奖")
			}
		case <-ticker.C:
			resp, err := http.Get(server.URL + "/api/admin/activity/query?activity_id=" + strconv.FormatInt(activityID, 10))
			if err == nil && resp != nil && resp.StatusCode == http.StatusOK {
				var statusResp map[string]interface{}
				json.NewDecoder(resp.Body).Decode(&statusResp)
				resp.Body.Close()

				if statusResp["code"].(float64) == 0 {
					activities := statusResp["data"].([]interface{})
					if len(activities) > 0 {
						activityData := activities[0].(map[string]interface{})
						status := int(activityData["status"].(float64))
						if status == 2 { // 2 = ActivityStatusDrawn
							drawCompleted = true
						}
					}
				}
			}
		}
	}
	t.Logf("✓ 开奖完成，活动状态：已开奖")

	// 步骤5：通过HTTP API获取开奖结果
	t.Log("=== 步骤5：通过HTTP API获取开奖结果 ===")

	// 5.1 用户查询配对结果
	for i, userID := range userIDs {
		resp, err := http.Get(server.URL + "/api/user/draw/query?user_id=" + strconv.FormatInt(userID, 10) + "&activity_id=" + strconv.FormatInt(activityID, 10))
		if err != nil {
			t.Errorf("用户%d查询结果请求失败: %v", i+1, err)
			continue
		}
		defer resp.Body.Close()

		if resp.StatusCode == http.StatusOK {
			var resultResp map[string]interface{}
			json.NewDecoder(resp.Body).Decode(&resultResp)
			if resultResp["code"].(float64) == 0 {
				result := resultResp["data"].(map[string]interface{})
				pairedNickname := result["paired_nickname"].(string)
				t.Logf("✓ 用户%d查询结果成功，配对用户: %s", i+1, pairedNickname)
			}
		}
	}

	// 5.2 管理员查询抽奖结果
	resp, err = http.Get(server.URL + "/api/admin/draw/query?activity_id=" + strconv.FormatInt(activityID, 10))
	if err != nil {
		t.Fatalf("管理员查询抽奖结果请求失败: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		var drawResultResp map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&drawResultResp)
		if drawResultResp["code"].(float64) == 0 {
			drawResults := drawResultResp["data"].([]interface{})
			t.Logf("✓ 管理员查询抽奖结果成功，共%d条", len(drawResults))

			// 验证配对结果
			results := make(map[int64]int64)
			for _, item := range drawResults {
				result := item.(map[string]interface{})
				userID := int64(result["user_id"].(float64))
				pairedUserID := int64(result["paired_user_id"].(float64))

				// 验证无自环
				if userID == pairedUserID {
					t.Errorf("发现自环: 用户%d配对到自己", userID)
				}
				results[userID] = pairedUserID
			}

			// 验证闭环
			if len(results) > 0 {
				visited := make(map[int64]bool)
				var firstUserID int64
				for uid := range results {
					firstUserID = uid
					break
				}

				current := firstUserID
				for i := 0; i < len(results); i++ {
					if visited[current] {
						t.Errorf("发现重复访问: %d", current)
					}
					visited[current] = true
					current = results[current]
				}

				if len(visited) == len(results) {
					t.Logf("✓ 闭环验证成功")
				}
			}
		}
	}

	t.Log("=== E2E测试（HTTP API层）：完整流程测试通过 ===")
}

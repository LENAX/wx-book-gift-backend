package main

import (
	"flag"
	"fmt"
	"os"

	"wx-book-gift/internal/api"
	"wx-book-gift/internal/application"
	"wx-book-gift/internal/domain/service"
	"wx-book-gift/internal/infrastructure/db"
	repo "wx-book-gift/internal/infrastructure/db/repository"
	"wx-book-gift/internal/infrastructure/sms"
	"wx-book-gift/internal/infrastructure/task"
	"wx-book-gift/internal/infrastructure/wechat"
	"wx-book-gift/pkg/config"
	"wx-book-gift/pkg/logger"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func main() {
	// 解析命令行参数
	env := flag.String("env", "dev", "环境: dev 或 prod")
	flag.Parse()

	// 加载配置
	cfg, err := config.Load(*env)
	if err != nil {
		fmt.Printf("加载配置失败: %v\n", err)
		os.Exit(1)
	}

	// 初始化日志
	logger.Init(cfg)
	log := logger.Get()

	// 连接数据库
	database, err := db.NewConnection(cfg)
	if err != nil {
		log.Fatalf("连接数据库失败: %v", err)
	}
	defer database.Close()

	// 执行数据库迁移
	if err := db.Migrate(database, cfg); err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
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
	defer scheduler.Stop()

	// 创建应用服务
	userApp := application.NewUserApp(userRepo, activityRepo, giftRepo, signupService, resultQueryService)
	adminApp := application.NewAdminApp(database, activityRepo, giftRepo, drawResultRepo, userRepo, scheduler)

	// 创建微信授权服务（保留用于未来扩展）
	wechatAuth := wechat.NewWechatAuth(cfg)

	// 初始化验证码存储（开发环境用内存，生产环境用Redis）
	var codeStorage sms.CodeStorage
	if cfg.Redis.Enabled {
		redisClient := redis.NewClient(&redis.Options{
			Addr:     cfg.Redis.Addr,
			Password: cfg.Redis.Password,
			DB:       cfg.Redis.DB,
		})
		codeStorage = sms.NewRedisStorage(redisClient)
		log.Info("使用Redis存储验证码")
	} else {
		codeStorage = sms.NewMemoryStorage()
		log.Info("使用内存存储验证码（开发环境）")
	}

	// 创建短信服务
	smsService, err := sms.NewSMSService(cfg, codeStorage)
	if err != nil {
		log.Fatalf("创建短信服务失败: %v", err)
	}

	// 设置路由
	router := api.SetupRouter(cfg, userApp, adminApp, wechatAuth, smsService)

	// 设置Gin模式
	gin.SetMode(cfg.Server.Mode)

	// 启动服务
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Infof("服务启动在端口 %d", cfg.Server.Port)
	if err := router.Run(addr); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}

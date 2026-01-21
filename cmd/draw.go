package main

import (
	"flag"
	"fmt"
	"os"

	"wx-book-gift/internal/domain/service"
	"wx-book-gift/internal/infrastructure/db"
	repo "wx-book-gift/internal/infrastructure/db/repository"
	"wx-book-gift/internal/infrastructure/task"
	"wx-book-gift/pkg/config"
	"wx-book-gift/pkg/logger"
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
	activityRepo := repo.NewActivityRepo(database)
	giftRepo := repo.NewGiftRepo(database)
	drawResultRepo := repo.NewDrawResultRepo(database)

	// 创建领域服务
	drawService := service.NewDrawService(activityRepo, giftRepo, drawResultRepo)

	// 执行开奖任务
	log.Info("开始执行开奖任务...")
	task.DrawTask(activityRepo, drawService)
	log.Info("开奖任务执行完成")
}

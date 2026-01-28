package api

import (
	"time"

	"wx-book-gift/internal/api/handler"
	"wx-book-gift/internal/application"
	"wx-book-gift/internal/infrastructure/sms"
	"wx-book-gift/internal/infrastructure/wechat"
	"wx-book-gift/pkg/config"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// SetupRouter 设置路由
func SetupRouter(
	cfg *config.Config,
	userApp *application.UserApp,
	adminApp *application.AdminApp,
	wechatAuth *wechat.WechatAuth,
	smsService *sms.SMSService,
) *gin.Engine {
	r := gin.Default()

	// 配置CORS中间件（从配置文件读取）
	corsConfig := cors.Config{
		AllowOrigins:     cfg.Server.CORS.AllowOrigins,
		AllowMethods:     cfg.Server.CORS.AllowMethods,
		AllowHeaders:     cfg.Server.CORS.AllowHeaders,
		ExposeHeaders:    cfg.Server.CORS.ExposeHeaders,
		AllowCredentials: cfg.Server.CORS.AllowCredentials,
		MaxAge:           time.Duration(cfg.Server.CORS.MaxAge) * time.Second,
	}
	r.Use(cors.New(corsConfig))

	// 创建处理器
	userHandler := handler.NewUserHandler(userApp, wechatAuth, smsService)
	adminHandler := handler.NewAdminHandler(adminApp)

	// 用户侧接口
	api := r.Group("/api")
	{
		// 微信授权（保留用于未来扩展）
		api.GET("/wechat/auth/url", userHandler.GetAuthURL)

		// 短信验证码
		api.POST("/sms/send", userHandler.SendSMSCode)

		// 用户接口
		user := api.Group("/user")
		{
			user.POST("/login", userHandler.LoginWithSMS)             // 手机号+验证码登录/注册
			user.GET("/activity/list", userHandler.QueryActivityList) // 查询活动列表（过滤已开奖）
			user.POST("/signup", userHandler.Signup)
			user.GET("/gift/query", userHandler.QueryGift)
			user.PUT("/gift/update", userHandler.UpdateGift)
			user.GET("/draw/query", userHandler.QueryDrawResult)
		}

		// 管理侧接口
		admin := api.Group("/admin")
		{
			admin.POST("/activity/create", adminHandler.CreateActivity)
			admin.PUT("/activity/update", adminHandler.UpdateActivity)
			admin.DELETE("/activity/delete", adminHandler.DeleteActivity)
			admin.GET("/activity/query", adminHandler.QueryActivity)
			admin.GET("/signup/query", adminHandler.QuerySignupList)
			admin.GET("/draw/query", adminHandler.QueryDrawResult)
		}
	}

	return r
}

package api

import (
	"github.com/gin-gonic/gin"
	"wx-book-gift/internal/api/handler"
	"wx-book-gift/internal/application"
	"wx-book-gift/internal/infrastructure/wechat"
)

// SetupRouter 设置路由
func SetupRouter(
	userApp *application.UserApp,
	adminApp *application.AdminApp,
	wechatAuth *wechat.WechatAuth,
) *gin.Engine {
	r := gin.Default()

	// 创建处理器
	userHandler := handler.NewUserHandler(userApp, wechatAuth)
	adminHandler := handler.NewAdminHandler(adminApp)

	// 用户侧接口
	api := r.Group("/api")
	{
		// 微信授权
		api.GET("/wechat/auth/url", userHandler.GetAuthURL)

		// 用户接口
		user := api.Group("/user")
		{
			user.POST("/register", userHandler.Register)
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
			admin.GET("/activity/query", adminHandler.QueryActivity)
			admin.GET("/signup/query", adminHandler.QuerySignupList)
			admin.GET("/draw/query", adminHandler.QueryDrawResult)
		}
	}

	return r
}

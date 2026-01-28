package handler

import (
	"context"
	"net/http"
	"strconv"

	"wx-book-gift/internal/application"
	"wx-book-gift/internal/infrastructure/sms"
	"wx-book-gift/internal/infrastructure/wechat"
	"wx-book-gift/pkg/response"

	"github.com/gin-gonic/gin"
)

// UserHandler 用户侧处理器
type UserHandler struct {
	userApp    *application.UserApp
	wechatAuth *wechat.WechatAuth
	smsService *sms.SMSService
}

// NewUserHandler 创建用户处理器
func NewUserHandler(userApp *application.UserApp, wechatAuth *wechat.WechatAuth, smsService *sms.SMSService) *UserHandler {
	return &UserHandler{
		userApp:    userApp,
		wechatAuth: wechatAuth,
		smsService: smsService,
	}
}

// GetAuthURL 获取微信授权URL
// GET /api/wechat/auth/url?redirectUrl=xxx
func (h *UserHandler) GetAuthURL(c *gin.Context) {
	redirectURL := c.Query("redirectUrl")
	if redirectURL == "" {
		c.JSON(http.StatusOK, response.Error(400, "redirectUrl参数不能为空"))
		return
	}

	authURL := h.wechatAuth.GetAuthURL(redirectURL)
	c.JSON(http.StatusOK, response.Success(map[string]string{
		"authUrl": authURL,
	}))
}

// Signup 报名+提交礼品
// POST /api/user/signup
func (h *UserHandler) Signup(c *gin.Context) {
	var req struct {
		UserID           int64  `json:"user_id" binding:"required"`
		ActivityID       int64  `json:"activity_id" binding:"required"`
		BookName         string `json:"book_name" binding:"required"`
		BookDesc         string `json:"book_desc"`
		UserMessage      string `json:"user_message"`
		ReceiverName     string `json:"receiver_name" binding:"required"`
		ReceiverMobile   string `json:"receiver_mobile" binding:"required"`
		ReceiverProvince string `json:"receiver_province" binding:"required"`
		ReceiverCity     string `json:"receiver_city" binding:"required"`
		ReceiverArea     string `json:"receiver_area" binding:"required"`
		ReceiverDetail   string `json:"receiver_detail" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, response.Error(400, "参数错误: "+err.Error()))
		return
	}

	signupReq := &application.SignupRequest{
		UserID:           req.UserID,
		ActivityID:       req.ActivityID,
		BookName:         req.BookName,
		BookDesc:         req.BookDesc,
		UserMessage:      req.UserMessage,
		ReceiverName:     req.ReceiverName,
		ReceiverMobile:   req.ReceiverMobile,
		ReceiverProvince: req.ReceiverProvince,
		ReceiverCity:     req.ReceiverCity,
		ReceiverArea:     req.ReceiverArea,
		ReceiverDetail:   req.ReceiverDetail,
	}

	if err := h.userApp.Signup(signupReq); err != nil {
		c.JSON(http.StatusOK, response.Error(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.Success(map[string]string{
		"message": "报名成功",
	}))
}

// QueryGift 查询礼品信息
// GET /api/user/gift/query?user_id=xxx&activity_id=xxx
func (h *UserHandler) QueryGift(c *gin.Context) {
	userIDStr := c.Query("user_id")
	activityIDStr := c.Query("activity_id")

	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusOK, response.Error(400, "user_id参数错误"))
		return
	}

	activityID, err := strconv.ParseInt(activityIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusOK, response.Error(400, "activity_id参数错误"))
		return
	}

	gift, err := h.userApp.QueryGift(activityID, userID)
	if err != nil {
		c.JSON(http.StatusOK, response.Error(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.Success(gift))
}

// UpdateGift 修改礼品信息
// PUT /api/user/gift/update
func (h *UserHandler) UpdateGift(c *gin.Context) {
	var req struct {
		UserID      int64  `json:"user_id" binding:"required"`
		ActivityID  int64  `json:"activity_id" binding:"required"`
		BookName    string `json:"book_name" binding:"required"`
		BookDesc    string `json:"book_desc"`
		UserMessage string `json:"user_message"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, response.Error(400, "参数错误: "+err.Error()))
		return
	}

	updateReq := &application.UpdateGiftRequest{
		UserID:      req.UserID,
		ActivityID:  req.ActivityID,
		BookName:    req.BookName,
		BookDesc:    req.BookDesc,
		UserMessage: req.UserMessage,
	}

	if err := h.userApp.UpdateGift(updateReq); err != nil {
		c.JSON(http.StatusOK, response.Error(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.Success(map[string]string{
		"message": "更新成功",
	}))
}

// QueryDrawResult 查询开奖结果
// GET /api/user/draw/query?user_id=xxx&activity_id=xxx
func (h *UserHandler) QueryDrawResult(c *gin.Context) {
	userIDStr := c.Query("user_id")
	activityIDStr := c.Query("activity_id")

	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusOK, response.Error(400, "user_id参数错误"))
		return
	}

	activityID, err := strconv.ParseInt(activityIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusOK, response.Error(400, "activity_id参数错误"))
		return
	}

	result, err := h.userApp.QueryDrawResult(activityID, userID)
	if err != nil {
		c.JSON(http.StatusOK, response.Error(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.Success(result))
}

// SendSMSCode 发送短信验证码
// POST /api/sms/send
// body: { "mobile": "13800138000" }
func (h *UserHandler) SendSMSCode(c *gin.Context) {
	var req struct {
		Mobile string `json:"mobile" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, response.Error(400, "参数错误: "+err.Error()))
		return
	}

	// 获取客户端IP
	clientIP := c.ClientIP()
	if clientIP == "" {
		clientIP = c.GetHeader("X-Forwarded-For")
		if clientIP == "" {
			clientIP = c.GetHeader("X-Real-Ip")
		}
	}

	// 发送验证码
	ctx := context.Background()
	if err := h.smsService.SendCode(ctx, req.Mobile, clientIP); err != nil {
		c.JSON(http.StatusOK, response.Error(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.Success(map[string]string{
		"message": "验证码已发送",
	}))
}

// LoginWithSMS 手机号+验证码登录/注册
// POST /api/user/login
// body: { "mobile": "13800138000", "code": "123456" }
func (h *UserHandler) LoginWithSMS(c *gin.Context) {
	var req struct {
		Mobile string `json:"mobile" binding:"required"`
		Code   string `json:"code" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, response.Error(400, "参数错误: "+err.Error()))
		return
	}

	// 验证验证码
	ctx := context.Background()
	if err := h.smsService.VerifyCode(ctx, req.Mobile, req.Code); err != nil {
		c.JSON(http.StatusOK, response.Error(400, "验证码错误或已过期"))
		return
	}

	// 登录或注册（一次注册+登录模式）
	userID, isNewUser, hasSignedUp, err := h.userApp.LoginOrRegister(req.Mobile)
	if err != nil {
		c.JSON(http.StatusOK, response.Error(500, "登录失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.Success(map[string]interface{}{
		"user_id":       userID,
		"is_new_user":  isNewUser,
		"has_signed_up": hasSignedUp,
	}))
}

// QueryActivityList 查询活动列表（用户端，过滤已开奖的活动）
// GET /api/user/activity/list
func (h *UserHandler) QueryActivityList(c *gin.Context) {
	activities, err := h.userApp.QueryActivityList()
	if err != nil {
		c.JSON(http.StatusOK, response.Error(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.Success(activities))
}

package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"wx-book-gift/internal/application"
	"wx-book-gift/pkg/response"
)

// AdminHandler 管理侧处理器
type AdminHandler struct {
	adminApp *application.AdminApp
}

// NewAdminHandler 创建管理处理器
func NewAdminHandler(adminApp *application.AdminApp) *AdminHandler {
	return &AdminHandler{
		adminApp: adminApp,
	}
}

// CreateActivity 创建活动
// POST /api/admin/activity/create
func (h *AdminHandler) CreateActivity(c *gin.Context) {
	var req struct {
		Name          string `json:"name" binding:"required"`
		SignStartTime string `json:"sign_start_time" binding:"required"`
		SignEndTime   string `json:"sign_end_time" binding:"required"`
		DrawTime      string `json:"draw_time" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, response.Error(400, "参数错误: "+err.Error()))
		return
	}

	// 使用本地时区解析时间，确保与time.Now()的时区一致
	loc, _ := time.LoadLocation("Local")
	signStartTime, err := time.ParseInLocation("2006-01-02 15:04:05", req.SignStartTime, loc)
	if err != nil {
		c.JSON(http.StatusOK, response.Error(400, "sign_start_time格式错误"))
		return
	}

	signEndTime, err := time.ParseInLocation("2006-01-02 15:04:05", req.SignEndTime, loc)
	if err != nil {
		c.JSON(http.StatusOK, response.Error(400, "sign_end_time格式错误"))
		return
	}

	drawTime, err := time.ParseInLocation("2006-01-02 15:04:05", req.DrawTime, loc)
	if err != nil {
		c.JSON(http.StatusOK, response.Error(400, "draw_time格式错误"))
		return
	}

	createReq := &application.CreateActivityRequest{
		Name:          req.Name,
		SignStartTime: signStartTime,
		SignEndTime:   signEndTime,
		DrawTime:      drawTime,
	}

	activityID, err := h.adminApp.CreateActivity(createReq)
	if err != nil {
		c.JSON(http.StatusOK, response.Error(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.Success(map[string]int64{
		"activity_id": activityID,
	}))
}

// UpdateActivity 更新活动
// PUT /api/admin/activity/update
func (h *AdminHandler) UpdateActivity(c *gin.Context) {
	var req struct {
		ActivityID    int64   `json:"activity_id" binding:"required"`
		Name          *string `json:"name"`
		Status        *int    `json:"status"`
		SignStartTime *string `json:"sign_start_time"`
		SignEndTime   *string `json:"sign_end_time"`
		DrawTime      *string `json:"draw_time"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, response.Error(400, "参数错误: "+err.Error()))
		return
	}

	updateReq := &application.UpdateActivityRequest{
		ActivityID: req.ActivityID,
	}

	if req.Name != nil {
		updateReq.Name = *req.Name
	}
	if req.Status != nil {
		updateReq.Status = req.Status
	}
	// 使用本地时区解析时间，确保与time.Now()的时区一致
	loc, _ := time.LoadLocation("Local")
	if req.SignStartTime != nil {
		t, err := time.ParseInLocation("2006-01-02 15:04:05", *req.SignStartTime, loc)
		if err != nil {
			c.JSON(http.StatusOK, response.Error(400, "sign_start_time格式错误"))
			return
		}
		updateReq.SignStartTime = t
	}
	if req.SignEndTime != nil {
		t, err := time.ParseInLocation("2006-01-02 15:04:05", *req.SignEndTime, loc)
		if err != nil {
			c.JSON(http.StatusOK, response.Error(400, "sign_end_time格式错误"))
			return
		}
		updateReq.SignEndTime = t
	}
	if req.DrawTime != nil {
		t, err := time.ParseInLocation("2006-01-02 15:04:05", *req.DrawTime, loc)
		if err != nil {
			c.JSON(http.StatusOK, response.Error(400, "draw_time格式错误"))
			return
		}
		updateReq.DrawTime = t
	}

	if err := h.adminApp.UpdateActivity(updateReq); err != nil {
		c.JSON(http.StatusOK, response.Error(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.Success(map[string]int64{
		"activity_id": req.ActivityID,
	}))
}

// QueryActivity 查询活动
// GET /api/admin/activity/query?activity_id=xxx&status=xxx
func (h *AdminHandler) QueryActivity(c *gin.Context) {
	activityIDStr := c.Query("activity_id")
	statusStr := c.Query("status")

	var activityID *int64
	var status *int

	if activityIDStr != "" {
		id, err := strconv.ParseInt(activityIDStr, 10, 64)
		if err != nil {
			c.JSON(http.StatusOK, response.Error(400, "activity_id参数错误"))
			return
		}
		activityID = &id
	}

	if statusStr != "" {
		s, err := strconv.Atoi(statusStr)
		if err != nil {
			c.JSON(http.StatusOK, response.Error(400, "status参数错误"))
			return
		}
		status = &s
	}

	activities, err := h.adminApp.QueryActivity(activityID, status)
	if err != nil {
		c.JSON(http.StatusOK, response.Error(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.Success(activities))
}

// QuerySignupList 查询报名列表
// GET /api/admin/signup/query?activity_id=xxx&user_id=xxx
func (h *AdminHandler) QuerySignupList(c *gin.Context) {
	activityIDStr := c.Query("activity_id")
	userIDStr := c.Query("user_id")

	activityID, err := strconv.ParseInt(activityIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusOK, response.Error(400, "activity_id参数错误"))
		return
	}

	var userID *int64
	if userIDStr != "" {
		id, err := strconv.ParseInt(userIDStr, 10, 64)
		if err != nil {
			c.JSON(http.StatusOK, response.Error(400, "user_id参数错误"))
			return
		}
		userID = &id
	}

	list, err := h.adminApp.QuerySignupList(activityID, userID)
	if err != nil {
		c.JSON(http.StatusOK, response.Error(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.Success(list))
}

// QueryDrawResult 查询抽奖结果
// GET /api/admin/draw/query?activity_id=xxx&user_id=xxx
func (h *AdminHandler) QueryDrawResult(c *gin.Context) {
	activityIDStr := c.Query("activity_id")
	userIDStr := c.Query("user_id")

	activityID, err := strconv.ParseInt(activityIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusOK, response.Error(400, "activity_id参数错误"))
		return
	}

	var userID *int64
	if userIDStr != "" {
		id, err := strconv.ParseInt(userIDStr, 10, 64)
		if err != nil {
			c.JSON(http.StatusOK, response.Error(400, "user_id参数错误"))
			return
		}
		userID = &id
	}

	results, err := h.adminApp.QueryDrawResult(activityID, userID)
	if err != nil {
		c.JSON(http.StatusOK, response.Error(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.Success(results))
}

// DeleteActivity 删除活动
// DELETE /api/admin/activity/delete?activity_id=xxx
func (h *AdminHandler) DeleteActivity(c *gin.Context) {
	activityIDStr := c.Query("activity_id")
	if activityIDStr == "" {
		c.JSON(http.StatusOK, response.Error(400, "activity_id参数不能为空"))
		return
	}

	activityID, err := strconv.ParseInt(activityIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusOK, response.Error(400, "activity_id参数错误"))
		return
	}

	if err := h.adminApp.DeleteActivity(activityID); err != nil {
		c.JSON(http.StatusOK, response.Error(500, "删除失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.Success(map[string]int64{
		"activity_id": activityID,
	}))
}

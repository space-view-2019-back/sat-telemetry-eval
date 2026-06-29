package user

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Handler 用户HTTP处理器
type Handler struct {
	service Service
}

// NewHandler 创建用户HTTP处理器
func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// CreateUser 创建用户
func (h *Handler) CreateUser(c *gin.Context) {
	fmt.Printf("[Handler] 收到创建用户请求\n")

	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fmt.Printf("[Handler] 参数解析失败: %v\n", err)
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}

	fmt.Printf("[Handler] 请求参数: username=%s, phone=%s, realName=%s, email=%s\n",
		req.Username, req.Phone, req.RealName, req.Email)

	user, err := h.service.CreateUser(c, &req)
	if err != nil {
		fmt.Printf("[Handler] 创建用户失败: %v\n", err)
		// 业务逻辑错误返回 400，而不是 500
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	fmt.Printf("[Handler] 创建用户成功: userId=%d\n", user.ID)
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "创建成功", "data": user})
}

// GetUserByID 根据ID获取用户
func (h *Handler) GetUserByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的用户ID"})
		return
	}

	user, err := h.service.GetUserByID(c, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "获取成功", "data": user})
}

// UpdateUser 更新用户
func (h *Handler) UpdateUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的用户ID"})
		return
	}

	var req UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}

	user, err := h.service.UpdateUser(c, id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "更新成功", "data": user})
}

// DeleteUser 删除用户
func (h *Handler) DeleteUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的用户ID"})
		return
	}

	err = h.service.DeleteUser(c, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "删除成功"})
}

// ListUsers 获取用户列表
func (h *Handler) ListUsers(c *gin.Context) {
	var req UserListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}

	result, err := h.service.ListUsers(c, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "获取成功", "data": result})
}

// ResetPassword 重置密码
func (h *Handler) ResetPassword(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的用户ID"})
		return
	}

	var req ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}

	err = h.service.ResetPassword(c, id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "密码重置成功"})
}

// ToggleUserStatus 切换用户状态（启用/禁用）
func (h *Handler) ToggleUserStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的用户ID"})
		return
	}

	var req struct {
		Status int `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}

	// 手动验证 status 值
	if req.Status != 0 && req.Status != 1 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误: status 必须为 0 或 1"})
		return
	}

	user, err := h.service.ToggleUserStatus(c, id, req.Status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "状态更新成功", "data": user})
}

// SyncDingInfo 同步用户的钉钉信息
func (h *Handler) SyncDingInfo(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的用户ID"})
		return
	}

	fmt.Printf("[Handler] 收到同步钉钉信息请求: userId=%d\n", id)

	user, err := h.service.SyncDingInfo(c, id)
	if err != nil {
		fmt.Printf("[Handler] 同步钉钉信息失败: %v\n", err)
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	fmt.Printf("[Handler] 同步钉钉信息成功: userId=%d\n", id)
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "同步成功", "data": user})
}

// UpdatePhone 修改手机号并同步钉钉信息
func (h *Handler) UpdatePhone(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的用户ID"})
		return
	}

	var req struct {
		Phone string `json:"phone" binding:"required,len=11"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}

	fmt.Printf("[Handler] 收到修改手机号请求: userId=%d, newPhone=%s\n", id, req.Phone)

	user, err := h.service.UpdatePhoneAndSyncDingInfo(c, id, req.Phone)
	if err != nil {
		fmt.Printf("[Handler] 修改手机号失败: %v\n", err)
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	fmt.Printf("[Handler] 修改手机号成功: userId=%d\n", id)
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "手机号修改成功", "data": user})
}

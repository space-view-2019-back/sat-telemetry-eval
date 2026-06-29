package dingtalk_sync

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Handler 同步HTTP处理器
type Handler struct {
	service   Service
	scheduler *Scheduler
}

// NewHandler 创建同步HTTP处理器
func NewHandler(service Service, scheduler *Scheduler) *Handler {
	return &Handler{
		service:   service,
		scheduler: scheduler,
	}
}

// TriggerSync 手动触发同步
func (h *Handler) TriggerSync(c *gin.Context) {
	fmt.Printf("[Handler] 收到手动触发同步请求\n")

	result, err := h.scheduler.TriggerSync()
	if err != nil {
		fmt.Printf("[Handler] 触发同步失败: %v\n", err)
		c.JSON(http.StatusConflict, gin.H{"code": 409, "message": err.Error()})
		return
	}

	fmt.Printf("[Handler] 同步完成: status=%s\n", result.Status)
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "同步完成", "data": result})
}

// GetSyncStatus 获取同步状态
func (h *Handler) GetSyncStatus(c *gin.Context) {
	status, err := h.service.GetSyncStatus(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "获取成功", "data": status})
}

// GetSyncLogs 获取同步日志列表
func (h *Handler) GetSyncLogs(c *gin.Context) {
	var req SyncLogListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}

	result, err := h.service.GetSyncLogs(c, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "获取成功", "data": result})
}

// DeactivateInactiveUsers 手动触发离职用户处理
func (h *Handler) DeactivateInactiveUsers(c *gin.Context) {
	fmt.Printf("[Handler] 收到离职用户处理请求\n")

	count, err := h.service.DeactivateInactiveUsers(c)
	if err != nil {
		fmt.Printf("[Handler] 离职用户处理失败: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	fmt.Printf("[Handler] 离职用户处理完成: count=%d\n", count)
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": fmt.Sprintf("已禁用 %d 个离职用户", count)})
}

// ListDepartments 获取部门列表
func (h *Handler) ListDepartments(c *gin.Context) {
	departments, err := h.service.ListDepartments(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "获取成功", "data": departments})
}

// GetUserDepartments 获取用户所属部门
func (h *Handler) GetUserDepartments(c *gin.Context) {
	userIDStr := c.Param("id")
	var userID int64
	if _, err := fmt.Sscanf(userIDStr, "%d", &userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的用户ID"})
		return
	}

	departments, err := h.service.GetUserDepartments(c, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "获取成功", "data": departments})
}

package messagecenter

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Handler 消息中心HTTP处理器
type Handler struct {
	service Service
}

// NewHandler 创建HTTP处理器
func NewHandler(service Service) *Handler {
	return &Handler{
		service: service,
	}
}

// --- 机器人管理 ---

// ListRobots 获取机器人列表
func (h *Handler) ListRobots(c *gin.Context) {
	robots, err := h.service.ListRobots(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	if robots == nil {
		robots = []*DingTalkRobot{}
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "获取成功", "data": robots})
}

// GetRobot 获取单个机器人
func (h *Handler) GetRobot(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的机器人ID"})
		return
	}

	robot, err := h.service.GetRobot(c, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "获取成功", "data": robot})
}

// CreateRobot 创建机器人
func (h *Handler) CreateRobot(c *gin.Context) {
	var req CreateRobotRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}

	robot, err := h.service.CreateRobot(c, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "创建成功", "data": robot})
}

// UpdateRobot 更新机器人
func (h *Handler) UpdateRobot(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的机器人ID"})
		return
	}

	var req UpdateRobotRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}

	robot, err := h.service.UpdateRobot(c, id, &req)
	if err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "机器人不存在" {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"code": status, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "更新成功", "data": robot})
}

// UpdateRobotStatus 更新机器人状态（启用/禁用）
func (h *Handler) UpdateRobotStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的机器人ID"})
		return
	}

	var req UpdateRobotStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}

	if err := h.service.UpdateRobotStatus(c, id, &req); err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "机器人不存在" {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"code": status, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "状态更新成功"})
}

// DeleteRobot 删除机器人
func (h *Handler) DeleteRobot(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的机器人ID"})
		return
	}

	if err := h.service.DeleteRobot(c, id); err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "机器人不存在" {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"code": status, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "删除成功"})
}

// TestRobot 测试发送消息
func (h *Handler) TestRobot(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的机器人ID"})
		return
	}

	if err := h.service.TestRobot(c, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "测试消息发送成功"})
}

// --- 消息历史 ---

// ListMessages 获取消息历史列表
func (h *Handler) ListMessages(c *gin.Context) {
	var req MessageListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}

	// 默认值
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 20
	}

	result, err := h.service.ListMessages(c, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "获取成功", "data": result})
}

// --- 批量模拟 ---

// BulkSimulate 批量模拟发送
func (h *Handler) BulkSimulate(c *gin.Context) {
	countStr := c.DefaultQuery("count", "300")
	count, err := strconv.Atoi(countStr)
	if err != nil || count <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误: count必须为正整数"})
		return
	}

	result, err := h.service.BulkSimulate(c, count)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": fmt.Sprintf("批量模拟完成: 共%d条，成功入队%d条", result.Total, result.QueuedCount),
		"data":    result,
	})
}

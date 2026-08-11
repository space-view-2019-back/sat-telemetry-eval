package paramsync

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// Handler 参数同步 HTTP 处理器
type Handler struct {
	scheduler *Scheduler
}

// NewHandler 创建处理器
func NewHandler(scheduler *Scheduler) *Handler {
	return &Handler{scheduler: scheduler}
}

// TriggerSync 手动触发同步
// POST /api/paramsync/trigger
// TriggerSync 手动触发同步
// POST /api/paramsync/trigger
// 可选 query 参数 serialNums：逗号分隔的卫星序列号（如 ?serialNums=1,2,3），
// 不传或为空时同步全部有效卫星
func (h *Handler) TriggerSync(c *gin.Context) {
	serialNums, err := parseSerialNums(c.Query("serialNums"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	if err := h.scheduler.TriggerSync(serialNums); err != nil {
		c.JSON(http.StatusConflict, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	msg := "参数同步已触发"
	if len(serialNums) > 0 {
		msg = fmt.Sprintf("参数同步已触发（指定卫星 %d 个: %v）", len(serialNums), serialNums)
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": msg,
	})
}

// Status 查询运行状态
// GET /api/paramsync/status
func (h *Handler) Status(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"running": h.scheduler.IsRunning(),
		},
	})
}

// parseSerialNums 解析逗号分隔的卫星序列号，空字符串返回 nil（表示不过滤）
func parseSerialNums(raw string) ([]int64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	parts := strings.Split(raw, ",")
	nums := make([]int64, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		n, err := strconv.ParseInt(p, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("无效的卫星序列号: %q（应为数字，多个用逗号分隔）", p)
		}
		nums = append(nums, n)
	}
	return nums, nil
}

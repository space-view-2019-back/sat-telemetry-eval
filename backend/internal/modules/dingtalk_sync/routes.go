package dingtalk_sync

import (
	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册同步模块路由
func RegisterRoutes(r *gin.RouterGroup, h *Handler) {
	sync := r.Group("/dingtalk-sync")
	{
		sync.POST("/trigger", h.TriggerSync)                         // 手动触发同步
		sync.GET("/status", h.GetSyncStatus)                         // 获取同步状态
		sync.GET("/logs", h.GetSyncLogs)                             // 获取同步日志
		sync.POST("/deactivate-inactive", h.DeactivateInactiveUsers) // 手动触发离职用户处理
		sync.GET("/departments", h.ListDepartments)                  // 获取部门列表
		sync.GET("/users/:id/departments", h.GetUserDepartments)     // 获取用户所属部门
	}
}

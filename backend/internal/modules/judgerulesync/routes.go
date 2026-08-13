package judgerulesync

import "github.com/gin-gonic/gin"

// SetupRoutes 注册判读规则同步路由
func SetupRoutes(r *gin.RouterGroup, h *Handler) {
	group := r.Group("/judgerulesync")
	{
		group.POST("/trigger", h.TriggerSync)
		group.GET("/status", h.Status)
	}
}

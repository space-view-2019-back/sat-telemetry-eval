package instructionsync

import "github.com/gin-gonic/gin"

// SetupRoutes 注册卫星指令同步路由
func SetupRoutes(r *gin.RouterGroup, h *Handler) {
	group := r.Group("/instructionsync")
	{
		group.POST("/trigger", h.TriggerSync)
		group.GET("/status", h.Status)
	}
}

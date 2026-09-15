package paramsync

import "github.com/gin-gonic/gin"

// SetupRoutes 注册参数同步路由
func SetupRoutes(r *gin.RouterGroup, h *Handler) {
	group := r.Group("/paramsync")
	{
		group.POST("/trigger", h.TriggerSync)
		group.GET("/status", h.Status)
	}
}

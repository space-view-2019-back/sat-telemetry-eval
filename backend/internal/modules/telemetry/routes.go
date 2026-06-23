package telemetry

import "github.com/gin-gonic/gin"

// RegisterRoutes 注册遥测模块路由
func RegisterRoutes(r *gin.RouterGroup, handler *Handler) {
	telGroup := r.Group("/telemetry")
	telGroup.POST("/param-groups", handler.GetParamGroups)
}

package satellite

import "github.com/gin-gonic/gin"

// RegisterRoutes 注册卫星模块路由
func RegisterRoutes(r *gin.RouterGroup, handler *Handler) {
	satGroup := r.Group("/satellite")
	satGroup.GET("/authed-satellites", handler.GetAuthedSatellites)
}

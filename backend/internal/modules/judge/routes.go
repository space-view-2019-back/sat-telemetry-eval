package judge

import "github.com/gin-gonic/gin"

// RegisterRoutes 注册判读模块路由
func RegisterRoutes(r *gin.RouterGroup, handler *Handler) {
	g := r.Group("/judge")
	g.GET("/styles", handler.GetStyles)
	g.GET("/data-versions", handler.GetDataVersions)
	g.GET("/command-params", handler.GetCommandJudgeList)
	g.GET("/command-params/:cmdGUID", handler.GetCommandJudgeDetail)
	g.GET("/monitor-rules", handler.GetMonitorJudgeList)
	g.GET("/param-rules", handler.GetParamRules)
	g.GET("/params", handler.GetParams)
	g.GET("/algorithms", handler.GetAlgorithms)
	g.GET("/para-classes", handler.GetParaClasses)
	g.GET("/cmd-classes", handler.GetCmdClasses)
	g.GET("/version-children", handler.GetVersionChildren)
}

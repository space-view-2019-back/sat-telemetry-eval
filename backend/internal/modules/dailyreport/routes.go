package dailyreport

import "github.com/gin-gonic/gin"

// RegisterRoutes 注册每日判读报告配置路由
func RegisterRoutes(r *gin.RouterGroup, handler *Handler) {
	g := r.Group("/daily-report")

	// 配置 CRUD
	g.GET("/configs", handler.ListConfigs)
	g.POST("/configs", handler.CreateConfig)
	g.PUT("/configs/:id", handler.UpdateConfig)
	g.DELETE("/configs/:id", handler.DeleteConfig)

	// 勾选项（存在即参与校验）
	g.GET("/configs/:id/items", handler.ListItems)
	g.PUT("/configs/:id/items/batch", handler.SaveItems)
	g.POST("/configs/:id/items/bulk-add", handler.BulkAddItems)

	// 星上软件版本统计勾选项（按遥测参数代号，与判读规则分离）
	g.GET("/configs/:id/version-items", handler.ListVersionItems)
	g.PUT("/configs/:id/version-items/batch", handler.SaveVersionItems)

	// 定时任务（挂配置，1:1）
	g.GET("/configs/:id/task", handler.GetTask)
	g.PUT("/configs/:id/task", handler.SaveTask)
	g.POST("/configs/:id/task/trigger", handler.TriggerTask)

	// 运行记录（每次定时/手动触发一条）
	g.GET("/runs", handler.ListRuns)
	g.GET("/runs/:runId", handler.GetRun)
	g.PUT("/runs/:runId/save", handler.SaveRun)
	g.DELETE("/runs/:runId", handler.DeleteRun)
	g.GET("/runs/:runId/items", handler.ListRunItems)
	g.GET("/runs/:runId/version-items", handler.ListRunVersionItems)
}

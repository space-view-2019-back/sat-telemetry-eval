package messagecenter

import "github.com/gin-gonic/gin"

// RegisterRoutes 注册消息中心模块路由
func RegisterRoutes(r *gin.RouterGroup, h *Handler) {
	mc := r.Group("/message-center")
	{
		// 机器人管理
		mc.GET("/robots", h.ListRobots)                       // 获取机器人列表
		mc.GET("/robots/:id", h.GetRobot)                     // 获取单个机器人
		mc.POST("/robots", h.CreateRobot)                     // 创建机器人
		mc.PUT("/robots/:id", h.UpdateRobot)                  // 更新机器人
		mc.PUT("/robots/:id/status", h.UpdateRobotStatus)     // 更新机器人状态（启用/禁用）
		mc.DELETE("/robots/:id", h.DeleteRobot)               // 删除机器人
		mc.POST("/robots/:id/test", h.TestRobot)              // 测试发送

		// 消息历史
		mc.GET("/messages", h.ListMessages)                   // 获取消息历史列表

		// 批量模拟发送
		mc.POST("/simulate", h.BulkSimulate)                  // 批量模拟发送
	}
}

package user

import (
	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册用户模块路由
func RegisterRoutes(r *gin.RouterGroup, h *Handler) {
	users := r.Group("/users")
	{
		users.POST("", h.CreateUser)                       // 创建用户
		users.GET("/:id", h.GetUserByID)                   // 获取用户详情
		users.PUT("/:id", h.UpdateUser)                    // 更新用户
		users.PATCH("/:id/status", h.ToggleUserStatus)     // 切换用户状态（启用/禁用）
		users.DELETE("/:id", h.DeleteUser)                 // 删除用户
		users.GET("", h.ListUsers)                         // 获取用户列表
		users.POST("/:id/reset-password", h.ResetPassword) // 重置密码
		users.POST("/:id/sync-dinginfo", h.SyncDingInfo)  // 同步钉钉信息
		users.PATCH("/:id/phone", h.UpdatePhone)           // 修改手机号并同步钉钉
	}
}

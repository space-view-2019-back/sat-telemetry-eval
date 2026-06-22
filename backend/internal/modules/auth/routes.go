package auth

import (
	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册认证路由
func RegisterRoutes(r *gin.RouterGroup, handler *Handler) {
	// 账号密码登录
	r.POST("/auth/login", handler.Login)

	// 游客登录
	r.POST("/auth/guest-login", handler.GuestLogin)

	// 钉钉登录
	r.POST("/auth/dingtalk/login", handler.DingTalkLogin)

	// 获取钉钉登录URL
	r.GET("/auth/dingtalk/login-url", handler.DingTalkLoginURL)

	// 钉钉回调处理（GET请求，钉钉会重定向到这里）
	r.GET("/auth/dingtalk/callback", handler.DingTalkCallback)

	// 获取验证码
	r.GET("/auth/captcha", handler.Captcha)

	// 注意：退出登录路由已移至认证路由组（router.go），因为需要JWT中间件提供用户角色信息
}

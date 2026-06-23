package app

import (
	"github.com/gin-gonic/gin"

	"sat-telemetry-eval/backend/internal/modules/auth"
	"sat-telemetry-eval/backend/internal/modules/dingtalk_sync"
	"sat-telemetry-eval/backend/internal/modules/ruleengine"
	"sat-telemetry-eval/backend/internal/modules/user"
	"sat-telemetry-eval/backend/internal/platform/database"
	"sat-telemetry-eval/backend/internal/platform/jwt"
	"sat-telemetry-eval/backend/internal/platform/middleware"
	"sat-telemetry-eval/backend/internal/platform/redis"
)

func SetupRouter(deps *Dependencies) *gin.Engine {
	r := gin.Default()

	// 数据源路由中间件（从 X-Style-Code header 或 style_code 参数选择 SQL Server 数据源）
	r.Use(database.DatasourceMiddleware())

	// API 路由组
	api := r.Group("/api")

	// 注册认证路由（公开，无需认证）
	auth.RegisterRoutes(api, deps.AuthHandler)

	// 需要认证的路由组
	authorized := api.Group("")
	authorized.Use(jwt.JWTAuthMiddleware(redis.RedisClient))
	{
		// 获取当前用户信息（需要认证）
		authorized.GET("/auth/me", deps.AuthHandler.GetCurrentUser)

		// 退出登录（需要认证，以便获取用户角色释放游客资源）
		authorized.POST("/auth/logout", deps.AuthHandler.Logout)

		// 注册用户管理路由（需要认证）
		user.RegisterRoutes(authorized, deps.UserHandler)

		// 注册规则引擎路由（需要认证）
		ruleengine.RegisterRoutes(authorized, deps.RuleEngineHandler, middleware.RequireAdmin())

		// 注册钉钉同步路由（需要认证，仅管理员）
		dingtalk_sync.RegisterRoutes(authorized, deps.DingTalkSyncHandler)
	}
	// 其他模块暂未实现，注释掉
	// file.RegisterRoutes(api, deps.FileHandler)
	// template.RegisterRoutes(api, deps.TemplateHandler)
	// document.RegisterRoutes(api, deps.DocumentHandler)
	// review.RegisterRoutes(api, deps.ReviewHandler)
	// archive.RegisterRoutes(api, deps.ArchiveHandler)
	// audit.RegisterRoutes(api, deps.AuditHandler)

	return r
}

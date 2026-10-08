package app

import (
	"github.com/gin-gonic/gin"

	"sat-telemetry-eval/backend/internal/modules/auth"
	"sat-telemetry-eval/backend/internal/modules/dailyreport"
	"sat-telemetry-eval/backend/internal/modules/dingtalk_sync"
	"sat-telemetry-eval/backend/internal/modules/instructionsync"
	"sat-telemetry-eval/backend/internal/modules/judge"
	"sat-telemetry-eval/backend/internal/modules/judgerulesync"
	"sat-telemetry-eval/backend/internal/modules/messagecenter"
	"sat-telemetry-eval/backend/internal/modules/paramsync"
	"sat-telemetry-eval/backend/internal/modules/ruleengine"
	"sat-telemetry-eval/backend/internal/modules/satellite"
	"sat-telemetry-eval/backend/internal/modules/telemetry"
	"sat-telemetry-eval/backend/internal/modules/user"
	"sat-telemetry-eval/backend/internal/platform/config"
	"sat-telemetry-eval/backend/internal/platform/database"
	"sat-telemetry-eval/backend/internal/platform/jwt"
	"sat-telemetry-eval/backend/internal/platform/middleware"
	"sat-telemetry-eval/backend/internal/platform/redis"
	"sat-telemetry-eval/backend/internal/platform/websocket"
)

func SetupRouter(deps *Dependencies) *gin.Engine {
	r := gin.Default()

	// 数据源路由中间件（从 X-Style-Code header 或 style_code 参数选择 SQL Server 数据源）
	r.Use(database.DatasourceMiddleware())

	// API 路由组
	api := r.Group("/api")

	// 注册认证路由（公开，无需认证）
	auth.RegisterRoutes(api, deps.AuthHandler)

	// 参数同步（手动触发 + 状态查询）
	if deps.ParamSyncHandler != nil {
		paramsync.SetupRoutes(api, deps.ParamSyncHandler)
	}

	// 判读规则同步（手动触发 + 状态查询）
	if deps.JudgeRuleSyncHandler != nil {
		judgerulesync.SetupRoutes(api, deps.JudgeRuleSyncHandler)
	}

	// 卫星指令同步（手动触发 + 状态查询）
	if deps.InstructionSyncHandler != nil {
		instructionsync.SetupRoutes(api, deps.InstructionSyncHandler)
	}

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

		// 注册卫星模块路由（需要认证，SQL Server 未启用时跳过）
		if deps.SatelliteHandler != nil {
			satellite.RegisterRoutes(authorized, deps.SatelliteHandler)
		}

		// 注册遥测模块路由（需要认证，SQL Server 未启用时跳过）
		if deps.TelemetryHandler != nil {
			telemetry.RegisterRoutes(authorized, deps.TelemetryHandler)
		}

		// 注册判读模块路由（需要认证，SQL Server 未启用时跳过）
		if deps.JudgeHandler != nil {
			judge.RegisterRoutes(authorized, deps.JudgeHandler)
		}

		// 注册每日判读报告配置路由（需要认证；仅依赖 PostgreSQL，始终可用）
		dailyreport.RegisterRoutes(authorized, deps.DailyReportHandler)

		// 注册钉钉同步路由（需要认证，仅管理员）
		dingtalk_sync.RegisterRoutes(authorized, deps.DingTalkSyncHandler)

		// 注册消息中心路由（需要认证，仅管理员）
		if deps.MessageCenterHandler != nil {
			messagecenter.RegisterRoutes(authorized, deps.MessageCenterHandler)
		}
	}

	// WebSocket 路由（公共，无需认证）
	cfg := config.GetConfig()
	api.GET(cfg.WebSocket.Path, websocket.HandleWebSocket(deps.WSHub, cfg.WebSocket))
	// 其他模块暂未实现，注释掉
	// file.RegisterRoutes(api, deps.FileHandler)
	// template.RegisterRoutes(api, deps.TemplateHandler)
	// document.RegisterRoutes(api, deps.DocumentHandler)
	// review.RegisterRoutes(api, deps.ReviewHandler)
	// archive.RegisterRoutes(api, deps.ArchiveHandler)
	// audit.RegisterRoutes(api, deps.AuditHandler)

	return r
}

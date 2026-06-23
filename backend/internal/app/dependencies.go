package app

import (
	"context"
	"fmt"

	"sat-telemetry-eval/backend/internal/modules/auth"
	"sat-telemetry-eval/backend/internal/modules/ruleengine"
	"sat-telemetry-eval/backend/internal/modules/satellite"
	"sat-telemetry-eval/backend/internal/modules/telemetry"
	"sat-telemetry-eval/backend/internal/modules/user"
	"sat-telemetry-eval/backend/internal/platform/config"
	"sat-telemetry-eval/backend/internal/platform/database"
	"sat-telemetry-eval/backend/internal/platform/redis"
	redissubscriber "sat-telemetry-eval/backend/internal/platform/redis-subscriber"
	"sat-telemetry-eval/backend/internal/platform/websocket"
)

// Dependencies 应用依赖
type Dependencies struct {
	AuthHandler       *auth.Handler
	UserHandler       *user.Handler
	RuleEngineHandler *ruleengine.Handler
	SatelliteHandler  *satellite.Handler
	TelemetryHandler  *telemetry.Handler
	WSHub             *websocket.Hub
	RedisSubscriber   *redissubscriber.Subscriber
	// SQL Server 数据源管理器（供需要访问 SQL Server 的业务模块使用）
	DataSourceManager *database.DataSourceManager
}

// InitDependencies 初始化应用依赖
func InitDependencies() *Dependencies {
	// 初始化认证模块
	authService := auth.NewService(database.DB)
	// 注入Redis（用于Token黑名单和会话管理）
	if redis.RedisClient != nil {
		authService.SetRedis(redis.RedisClient)
	}
	authHandler := auth.NewHandler(authService)

	// 初始化用户管理模块（注入authService用于会话管理）
	userRepo := user.NewRepository(database.DB)
	userService := user.NewService(userRepo, authService)
	userHandler := user.NewHandler(userService)

	// 初始化规则引擎模块
	ruleEngineService, ruleEngineHandler, err := ruleengine.NewWithDB(database.DB)
	if err != nil {
		panic(fmt.Sprintf("初始化规则引擎失败: %v", err))
	}
	// 加载已发布规则到内存快照
	if err := ruleEngineService.Init(context.Background()); err != nil {
		fmt.Printf("警告: 规则引擎加载已发布规则失败: %v\n", err)
	}

	// 初始化卫星模块
	_, satHandler, err := satellite.NewWithManager(database.GetManager())
	if err != nil {
		panic(fmt.Sprintf("初始化satellite模块失败: %v", err))
	}

	// 初始化遥测模块
	_, telHandler, err := telemetry.NewWithManager(database.GetManager())
	if err != nil {
		panic(fmt.Sprintf("初始化telemetry模块失败: %v", err))
	}

	// 初始化 WebSocket Hub
	cfg := config.GetConfig()
	wsHub := websocket.NewHub(cfg.WebSocket)

	// 初始化 Redis 订阅器
	redisSub := redissubscriber.NewSubscriber(redis.RedisClient, wsHub)

	return &Dependencies{
		AuthHandler:       authHandler,
		UserHandler:       userHandler,
		RuleEngineHandler: ruleEngineHandler,
		SatelliteHandler:  satHandler,
		TelemetryHandler:  telHandler,
		WSHub:             wsHub,
		RedisSubscriber:   redisSub,
		DataSourceManager: database.GetManager(),
	}
}

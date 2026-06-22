package app

import (
	"context"
	"fmt"

	"sat-telemetry-eval/backend/internal/modules/auth"
	"sat-telemetry-eval/backend/internal/modules/ruleengine"
	"sat-telemetry-eval/backend/internal/modules/user"
	"sat-telemetry-eval/backend/internal/platform/database"
	"sat-telemetry-eval/backend/internal/platform/redis"
)

// Dependencies 应用依赖
type Dependencies struct {
	AuthHandler       *auth.Handler
	UserHandler       *user.Handler
	RuleEngineHandler *ruleengine.Handler
	// SQL Server 数据源管理器（供需要访问 SQL Server 的业务模块使用）
	DataSourceManager *database.DataSourceManager
	// 其他模块 Handler 将在实现后添加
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

	return &Dependencies{
		AuthHandler:       authHandler,
		UserHandler:       userHandler,
		RuleEngineHandler: ruleEngineHandler,
		DataSourceManager: database.GetManager(),
	}
}

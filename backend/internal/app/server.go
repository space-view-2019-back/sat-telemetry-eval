package app

// server.go - 启动服务器
// 负责初始化、启动服务器

import (
	"fmt"

	"sat-telemetry-eval/backend/internal/platform/config"
	"sat-telemetry-eval/backend/internal/platform/log"
	"sat-telemetry-eval/backend/internal/platform/migrations"
)

func StartServer() {
	// 执行数据库迁移（数据库已在main.go中初始化）
	migrations.RunMigrations()

	// 初始化依赖
	deps := InitDependencies()

	// 启动定时任务调度器
	deps.Scheduler.Start()
	defer deps.Scheduler.Stop()

	// 设置路由
	r := SetupRouter(deps)

	// 启动服务器
	cfg := config.GetConfig()
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Info("服务器启动在 %s", addr)
	r.Run(addr)
}

package main

// main.go - 程序入口
// 启动后端服务器

import (
	"fmt"
	"time"

	"sat-telemetry-eval/backend/internal/platform/config"
	"sat-telemetry-eval/backend/internal/platform/database"
	"sat-telemetry-eval/backend/internal/platform/jwt"
	"sat-telemetry-eval/backend/internal/platform/log"
	"sat-telemetry-eval/backend/internal/platform/redis"
	"sat-telemetry-eval/backend/internal/app"
)

func main() {
	// 1. 加载配置文件（配置系统会自动根据APP_ENV环境变量确定配置文件路径）
	cfg := config.GetConfig()
	_ = cfg // 避免未使用变量警告
	fmt.Println("配置文件加载成功")

	// 2. 初始化日志
	log.InitLogger()

	// 3. 初始化数据库
	database.InitDB()

	// 4. 初始化 SQL Server 多数据源
	if err := database.InitSQLServer(); err != nil {
		panic(fmt.Sprintf("SQL Server 初始化失败: %v", err))
	}

	// 5. 初始化 Redis
	redis.InitRedis()

	// 6. 初始化 JWT
	jwtCfg := cfg.JWT
	jwt.InitJWT(jwtCfg.Secret, time.Duration(jwtCfg.Expiration)*time.Second, jwtCfg.Issuer)
	fmt.Println("JWT 初始化成功")

	// 7. 启动服务器
	app.StartServer()
}

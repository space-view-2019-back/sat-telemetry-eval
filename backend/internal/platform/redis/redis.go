package redis

// redis.go - Redis 客户端
// 负责 Redis 连接和管理

import (
	"context"
	"fmt"

	"github.com/go-redis/redis/v8"
	"sat-telemetry-eval/backend/internal/platform/config"
)

var RedisClient *redis.Client
var Ctx = context.Background()

// InitRedis 初始化 Redis 连接
func InitRedis() {
	// 加载配置
	cfg := config.GetConfig()
	
	// 创建Redis客户端
	RedisClient = redis.NewClient(&redis.Options{
		Addr:       cfg.Redis.GetAddr(),
		Password:   cfg.Redis.Password,
		DB:         cfg.Redis.Database,
		PoolSize:   cfg.Redis.PoolSize,
		MinIdleConns: cfg.Redis.MinIdleConns,
	})

	_, err := RedisClient.Ping(Ctx).Result()
	if err != nil {
		panic(fmt.Sprintf("Redis连接失败: %v", err))
	}

	fmt.Println("Redis连接成功")
}

// GetRedis 获取Redis客户端
func GetRedis() *redis.Client {
	return RedisClient
}

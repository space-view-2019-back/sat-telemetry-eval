package database

// database.go - 数据库连接
// 负责数据库连接初始化和管理

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
	"sat-telemetry-eval/backend/internal/platform/config"
)

var DB *sql.DB

// GetDB 获取数据库连接
func GetDB() *sql.DB {
	return DB
}

// InitDB 初始化数据库连接
func InitDB() {
	// 加载配置
	cfg := config.GetConfig()
	
	// 获取数据库连接字符串
	connStr := cfg.Database.PostgreSQL.GetDSN()

	var err error
	DB, err = sql.Open("postgres", connStr)
	if err != nil {
		panic(fmt.Sprintf("数据库连接失败: %v", err))
	}

	err = DB.Ping()
	if err != nil {
		panic(fmt.Sprintf("数据库ping失败: %v", err))
	}

	// 设置连接池参数
	DB.SetMaxOpenConns(cfg.Database.PostgreSQL.MaxOpenConns)
	DB.SetMaxIdleConns(cfg.Database.PostgreSQL.MaxIdleConns)

	fmt.Println("数据库连接成功")
}

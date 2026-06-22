package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

func main() {
	// 连接到 postgres 数据库
	connStr := "host=10.67.206.150 port=5432 user=postgres password=123456 dbname=postgres sslmode=disable"
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("连接数据库失败:", err)
	}
	defer db.Close()

	// 终止所有连接到 sat_telemetry_eval 的会话
	_, err = db.Exec("SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = 'sat_telemetry_eval'")
	if err != nil {
		fmt.Println("终止连接失败（可能没有权限）:", err)
	}

	// 删除数据库（如果存在）
	_, err = db.Exec("DROP DATABASE IF EXISTS sat_telemetry_eval")
	if err != nil {
		log.Fatal("删除数据库失败:", err)
	}
	fmt.Println("数据库 sat_telemetry_eval 删除成功")

	// 创建数据库
	_, err = db.Exec("CREATE DATABASE sat_telemetry_eval")
	if err != nil {
		log.Fatal("创建数据库失败:", err)
	}
	fmt.Println("数据库 sat_telemetry_eval 创建成功")
}

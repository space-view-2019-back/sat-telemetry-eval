package database

import (
	"database/sql"
	"fmt"
	"testing"

	_ "github.com/microsoft/go-mssqldb"
	"sat-telemetry-eval/backend/internal/platform/config"
)

// TestViewAlgorithms 查看 B_ALGORITHM 表（算法定义）数据
func TestViewAlgorithms(t *testing.T) {
	cfgPath := "../../../configs/config.dev.yaml"
	cfg, err := config.LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("加载配置失败: %v", err)
	}

	db, err := sql.Open("sqlserver", cfg.Database.SQLServer.GetDSN())
	if err != nil {
		t.Fatalf("连接失败: %v", err)
	}
	defer db.Close()

	// 查看 B_ALGORITHM 表结构
	t.Log("=== B_ALGORITHM 表结构 (HT2_GLOBAL) ===")
	cols, err := db.Query(`
		SELECT COLUMN_NAME, DATA_TYPE, CHARACTER_MAXIMUM_LENGTH
		FROM INFORMATION_SCHEMA.COLUMNS
		WHERE TABLE_NAME = 'B_ALGORITHM'
		ORDER BY ORDINAL_POSITION
	`)
	if err != nil {
		t.Fatalf("查询表结构失败: %v", err)
	}
	defer cols.Close()
	for cols.Next() {
		var colName, dataType string
		var maxLen sql.NullInt64
		cols.Scan(&colName, &dataType, &maxLen)
		lenStr := "NULL"
		if maxLen.Valid {
			lenStr = fmt.Sprintf("%d", maxLen.Int64)
		}
		t.Logf("  %-30s %-15s maxlen=%s", colName, dataType, lenStr)
	}

	// 查看所有算法数据
	t.Log("\n=== B_ALGORITHM 全部数据 ===")
	rows, err := db.Query("SELECT * FROM B_ALGORITHM ORDER BY ALGORITHM_GUID")
	if err != nil {
		t.Fatalf("查询失败: %v", err)
	}
	defer rows.Close()

	dataCols, _ := rows.Columns()
	t.Logf("列: %v", dataCols)
	count := 0
	for rows.Next() {
		values := make([]interface{}, len(dataCols))
		ptrs := make([]interface{}, len(dataCols))
		for i := range values {
			ptrs[i] = &values[i]
		}
		rows.Scan(ptrs...)
		row := ""
		for i, v := range values {
			if i > 0 {
				row += " | "
			}
			row += fmt.Sprintf("%s=%v", dataCols[i], v)
		}
		t.Logf("  [%d] %s", count+1, row)
		count++
	}
	t.Logf("B_ALGORITHM 总数: %d", count)
}

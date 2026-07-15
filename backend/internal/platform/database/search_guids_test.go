package database

import (
	"database/sql"
	"fmt"
	"strings"
	"testing"

	_ "github.com/lib/pq"
	_ "github.com/microsoft/go-mssqldb"
	"sat-telemetry-eval/backend/internal/platform/config"
)

// TestSearchGUIDs 搜索两个 GUID 在 HT2_GLOBAL 和所有子数据源中的位置
func TestSearchGUIDs(t *testing.T) {
	cfgPath := "../../../configs/config.dev.yaml"
	_, err := config.LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("加载配置失败: %v", err)
	}

	targetGUIDs := []int64{8630451438642667520, 8630451375107350528}

	if err := InitSQLServer(); err != nil {
		t.Fatalf("初始化多数据源失败: %v", err)
	}
	defer Manager.CloseAll()

	names := Manager.Names()
	t.Logf("已注册数据源 (%d 个): %v", len(names), names)

	// 对每个数据源进行搜索
	for _, dsName := range names {
		db, err := Manager.Get(dsName)
		if err != nil {
			t.Logf("[%s] 获取数据源失败: %v", dsName, err)
			continue
		}

		t.Logf("\n====== 数据源 [%s] ======", dsName)

		// 列出所有表
		rows, err := db.Query(`
			SELECT TABLE_NAME
			FROM INFORMATION_SCHEMA.TABLES
			WHERE TABLE_TYPE = 'BASE TABLE'
			ORDER BY TABLE_NAME
		`)
		if err != nil {
			t.Logf("[%s] 查询表列表失败: %v", dsName, err)
			continue
		}

		var tables []string
		for rows.Next() {
			var name string
			rows.Scan(&name)
			tables = append(tables, name)
		}
		rows.Close()

		t.Logf("[%s] 共 %d 张表，开始搜索 GUID...", dsName, len(tables))

		for _, table := range tables {
			// 查询列信息
			cols, err := db.Query(fmt.Sprintf(`
				SELECT COLUMN_NAME, DATA_TYPE
				FROM INFORMATION_SCHEMA.COLUMNS
				WHERE TABLE_NAME = '%s'
				ORDER BY ORDINAL_POSITION
			`, table))
			if err != nil {
				continue
			}

			var colNames []string
			var guidCols []string
			for cols.Next() {
				var colName, dataType string
				cols.Scan(&colName, &dataType)
				colNames = append(colNames, colName)
				upperName := strings.ToUpper(colName)
				upperType := strings.ToUpper(dataType)
				// 找出所有 GUID/ID 相关的数值列
				if strings.Contains(upperName, "GUID") ||
					strings.Contains(upperName, "GU_ID") ||
					strings.Contains(upperName, "GUID") ||
					(upperName == "ID" && (upperType == "BIGINT" || upperType == "INT" || upperType == "NUMERIC")) {
					guidCols = append(guidCols, colName)
				}
			}
			cols.Close()

			if len(guidCols) == 0 {
				continue
			}

			// 对每个 GUID 列搜索目标值
			for _, guidCol := range guidCols {
				for _, targetGUID := range targetGUIDs {
					query := fmt.Sprintf("SELECT COUNT(*) FROM [%s] WHERE [%s] = @p1", table, guidCol)
					var count int
					err := db.QueryRow(query, targetGUID).Scan(&count)
					if err != nil {
						continue
					}
					if count > 0 {
						t.Logf("*** 找到匹配! [%s].[%s].[%s] = %d (共 %d 条)", dsName, table, guidCol, targetGUID, count)

						// 查询完整行数据
						dataRows, err := db.Query(fmt.Sprintf("SELECT * FROM [%s] WHERE [%s] = @p1", table, guidCol), targetGUID)
						if err != nil {
							t.Logf("    查询完整数据失败: %v", err)
							continue
						}
						dataCols, _ := dataRows.Columns()
						for dataRows.Next() {
							values := make([]interface{}, len(dataCols))
							ptrs := make([]interface{}, len(dataCols))
							for i := range values {
								ptrs[i] = &values[i]
							}
							dataRows.Scan(ptrs...)
							t.Logf("    完整行数据:")
							for i, v := range values {
								t.Logf("      %s = %v", dataCols[i], v)
							}
						}
						dataRows.Close()
					}
				}
			}
		}
	}

	t.Log("\n====== 搜索完成 ======")
}

// TestSearchGUIDsQuick 快速搜索两个 GUID（只查已知的 GUID 列，更快）
func TestSearchGUIDsQuick(t *testing.T) {
	cfgPath := "../../../configs/config.dev.yaml"
	_, err := config.LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("加载配置失败: %v", err)
	}

	targetGUIDs := []int64{8630451438642667520, 8630451375107350528}

	if err := InitSQLServer(); err != nil {
		t.Fatalf("初始化多数据源失败: %v", err)
	}
	defer Manager.CloseAll()

	// 已知的 GUID 列映射: 表名 -> GUID 列名列表
	knownGUIDColumns := map[string][]string{
		// HT2_GLOBAL 主库
		"G_STYLE":      {"STYLE_GUID"},
		"G_BATH":       {"BATH_GUID", "STYLE_GUID"},
		"G_SATELITE":   {"SATELITE_GUID", "PARENT_GUID"},
		"B_ALGORITHM":  {"ALGORITHM_GUID"},
		// 子数据源
		"B_SYS_CLASS":      {"GU_ID"},
		"B_PARA_CLASS":     {"PARA_CLASS_GUID", "PARENT_GUID", "STYLE_GUID"},
		"B_PARAM":          {"PARA_GUID", "PARA_CLASS_GUID", "PARENT_GUID"},
		"B_PKG":            {"PKG_GUID", "PARENT_GUID"},
		"B_JUDGE":          {"JUDGE_GUID", "PARENT_GUID", "CMD_GUID"},
		"B_JUDGE_ITEM":     {"GUID", "JUDGE_GUID", "ALGORITHM_GUID"},
		"B_COMMAND":        {"CMD_GUID"},
		"B_USU_JUDGE":      {"GU_ID", "PARENT_GUID", "ALG_GUID", "B_JUDGE_CLASS_GUID"},
		"B_NOCMD_JUDGE":    {"GU_ID", "PARENT_GUID", "ALG_GUID", "B_JUDGE_CLASS_GUID"},
		"B_JUDGE_CLASS":    {"B_JUDGE_CLASS_GUID"},
	}

	for _, dsName := range Manager.Names() {
		db, err := Manager.Get(dsName)
		if err != nil {
			t.Logf("[%s] 获取数据源失败: %v", dsName, err)
			continue
		}

		t.Logf("\n====== 数据源 [%s] ======", dsName)

		for table, guidCols := range knownGUIDColumns {
			// 检查表是否存在
			var tableExists int
			err := db.QueryRow(`
				SELECT COUNT(*) FROM INFORMATION_SCHEMA.TABLES
				WHERE TABLE_NAME = @p1
			`, table).Scan(&tableExists)
			if err != nil || tableExists == 0 {
				continue
			}

			// 检查行数
			var rowCount int
			db.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM [%s]", table)).Scan(&rowCount)
			if rowCount == 0 {
				continue
			}

			for _, guidCol := range guidCols {
				// 检查列是否存在
				var colExists int
				err := db.QueryRow(`
					SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS
					WHERE TABLE_NAME = @p1 AND COLUMN_NAME = @p2
				`, table, guidCol).Scan(&colExists)
				if err != nil || colExists == 0 {
					continue
				}

				for _, targetGUID := range targetGUIDs {
					var count int
					query := fmt.Sprintf("SELECT COUNT(*) FROM [%s] WHERE [%s] = @p1", table, guidCol)
					err := db.QueryRow(query, targetGUID).Scan(&count)
					if err != nil {
						continue
					}
					if count > 0 {
						t.Logf("*** 找到! [%s].[%s].[%s] = %d (共 %d 条, 表总行数 %d)",
							dsName, table, guidCol, targetGUID, count, rowCount)

						// 查询完整行
						dataRows, err := db.Query(
							fmt.Sprintf("SELECT * FROM [%s] WHERE [%s] = @p1", table, guidCol),
							targetGUID,
						)
						if err != nil {
							t.Logf("    查询完整数据失败: %v", err)
							continue
						}
						dataCols, _ := dataRows.Columns()
						for dataRows.Next() {
							values := make([]interface{}, len(dataCols))
							ptrs := make([]interface{}, len(dataCols))
							for i := range values {
								ptrs[i] = &values[i]
							}
							dataRows.Scan(ptrs...)
							t.Logf("    完整行数据:")
							for i, v := range values {
								t.Logf("      %s = %v", dataCols[i], v)
							}
						}
						dataRows.Close()
					}
				}
			}
		}
	}

	t.Log("\n====== 快速搜索完成 ======")
}

// TestSearchGUIDsPostgres 在 PostgreSQL 中搜索这两个 GUID
func TestSearchGUIDsPostgres(t *testing.T) {
	cfgPath := "../../../configs/config.dev.yaml"
	cfg, err := config.LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("加载配置失败: %v", err)
	}

	targetGUIDs := []int64{8630451438642667520, 8630451375107350528}

	pgDB, err := sql.Open("postgres", cfg.Database.PostgreSQL.GetDSN())
	if err != nil {
		t.Fatalf("连接 PostgreSQL 失败: %v", err)
	}
	defer pgDB.Close()

	if err := pgDB.Ping(); err != nil {
		t.Fatalf("Ping PostgreSQL 失败: %v", err)
	}
	t.Log("已连接 PostgreSQL (sat_telemetry_eval)")

	// 列出所有表
	rows, err := pgDB.Query(`
		SELECT tablename FROM pg_tables
		WHERE schemaname = 'public'
		ORDER BY tablename
	`)
	if err != nil {
		t.Fatalf("查询 PostgreSQL 表列表失败: %v", err)
	}

	var tables []string
	for rows.Next() {
		var name string
		rows.Scan(&name)
		tables = append(tables, name)
	}
	rows.Close()

	t.Logf("PostgreSQL 共 %d 张表", len(tables))

	for _, table := range tables {
		// 查询列信息
		cols, err := pgDB.Query(`
			SELECT column_name, data_type
			FROM information_schema.columns
			WHERE table_name = $1
			ORDER BY ordinal_position
		`, table)
		if err != nil {
			continue
		}

		var idCols []string
		for cols.Next() {
			var colName, dataType string
			cols.Scan(&colName, &dataType)
			upperName := strings.ToUpper(colName)
			upperType := strings.ToUpper(dataType)
			if upperName == "ID" || strings.Contains(upperName, "GUID") ||
				strings.Contains(upperName, "GU_ID") {
				if strings.Contains(upperType, "INT") || upperType == "BIGINT" ||
					upperType == "NUMERIC" || upperType == "INT8" || upperType == "INTEGER" {
					idCols = append(idCols, colName)
				}
			}
		}
		cols.Close()

		for _, idCol := range idCols {
			for _, targetGUID := range targetGUIDs {
				var count int
				query := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE \"%s\" = $1", table, idCol)
				err := pgDB.QueryRow(query, targetGUID).Scan(&count)
				if err != nil {
					continue
				}
				if count > 0 {
					t.Logf("*** 找到! [PostgreSQL].[%s].[%s] = %d (共 %d 条)", table, idCol, targetGUID, count)

					dataRows, err := pgDB.Query(fmt.Sprintf("SELECT * FROM %s WHERE \"%s\" = $1", table, idCol), targetGUID)
					if err != nil {
						t.Logf("    查询完整数据失败: %v", err)
						continue
					}
					dataCols, _ := dataRows.Columns()
					for dataRows.Next() {
						values := make([]interface{}, len(dataCols))
						ptrs := make([]interface{}, len(dataCols))
						for i := range values {
							ptrs[i] = &values[i]
						}
						dataRows.Scan(ptrs...)
						t.Logf("    完整行数据:")
						for i, v := range values {
							t.Logf("      %s = %v", dataCols[i], v)
						}
					}
					dataRows.Close()
				}
			}
		}
	}

	t.Log("\n====== PostgreSQL 搜索完成 ======")
}
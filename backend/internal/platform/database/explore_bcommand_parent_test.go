package database

import (
	"database/sql"
	"fmt"
	"strings"
	"testing"

	_ "github.com/microsoft/go-mssqldb"
	"sat-telemetry-eval/backend/internal/platform/config"
)

// TestExploreBCommandParentGuid 探索 B_COMMAND 表结构及 PARENT_GUID 关联关系
func TestExploreBCommandParentGuid(t *testing.T) {
	cfgPath := "../../../configs/config.dev.yaml"
	_, err := config.LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("加载配置失败: %v", err)
	}

	if err := InitSQLServer(); err != nil {
		t.Fatalf("初始化多数据源失败: %v", err)
	}
	defer Manager.CloseAll()

	names := Manager.Names()
	t.Logf("已注册数据源 (%d 个): %v", len(names), names)

	// ===== 1. 查看 B_COMMAND 表结构 =====
	t.Run("1_B_COMMAND表结构", func(t *testing.T) {
		for _, dsName := range names {
			if dsName == "primary" {
				continue
			}
			db, err := Manager.Get(dsName)
			if err != nil {
				continue
			}

			cols, err := db.Query(`
				SELECT COLUMN_NAME, DATA_TYPE, IS_NULLABLE, CHARACTER_MAXIMUM_LENGTH
				FROM INFORMATION_SCHEMA.COLUMNS
				WHERE TABLE_NAME = 'B_COMMAND'
				ORDER BY ORDINAL_POSITION
			`)
			if err != nil {
				t.Logf("[%s] B_COMMAND 表不存在或查询失败: %v", dsName, err)
				continue
			}

			t.Logf("\n[%s] B_COMMAND 表结构:", dsName)
			var hasParentGuid bool
			for cols.Next() {
				var colName, dataType, isNullable string
				var maxLen sql.NullInt64
				cols.Scan(&colName, &dataType, &isNullable, &maxLen)
				lenStr := "NULL"
				if maxLen.Valid {
					lenStr = fmt.Sprintf("%d", maxLen.Int64)
				}
				marker := ""
				if strings.Contains(strings.ToUpper(colName), "PARENT") ||
					strings.Contains(strings.ToUpper(colName), "GUID") ||
					strings.Contains(strings.ToUpper(colName), "CMD") {
					marker = " <==="
					if strings.Contains(strings.ToUpper(colName), "PARENT") {
						hasParentGuid = true
					}
				}
				t.Logf("  %-30s %-15s nullable=%-3s maxlen=%s%s", colName, dataType, isNullable, lenStr, marker)
			}
			cols.Close()

			if !hasParentGuid {
				t.Logf("  *** B_COMMAND 表没有 PARENT_GUID 列!")
			}

			// 查看前5条数据
			dataRows, err := db.Query("SELECT TOP 5 * FROM B_COMMAND")
			if err != nil {
				t.Logf("查询数据失败: %v", err)
				continue
			}
			dataCols, _ := dataRows.Columns()
			t.Logf("\n[%s] B_COMMAND 前5条数据 (列: %v):", dsName, dataCols)
			for dataRows.Next() {
				values := make([]interface{}, len(dataCols))
				ptrs := make([]interface{}, len(dataCols))
				for i := range values {
					ptrs[i] = &values[i]
				}
				dataRows.Scan(ptrs...)
				row := ""
				for i, v := range values {
					if i > 0 {
						row += " | "
					}
					row += fmt.Sprintf("%s=%v", dataCols[i], v)
				}
				t.Logf("  %s", row)
			}
			dataRows.Close()

			var total int
			db.QueryRow("SELECT COUNT(*) FROM B_COMMAND").Scan(&total)
			t.Logf("\n[%s] B_COMMAND 总数: %d", dsName, total)
			break // 只看第一个子数据源
		}
	})

	// ===== 2. 搜索所有表中引用 B_COMMAND 的表 =====
	t.Run("2_搜索引用B_COMMAND的表", func(t *testing.T) {
		for _, dsName := range names {
			if dsName == "primary" {
				continue
			}
			db, err := Manager.Get(dsName)
			if err != nil {
				continue
			}

			t.Logf("\n[%s] 搜索所有表中的 CMD_GUID / PARENT_GUID 列:", dsName)

			// 列出所有表
			tableRows, err := db.Query(`
				SELECT TABLE_NAME FROM INFORMATION_SCHEMA.TABLES
				WHERE TABLE_TYPE = 'BASE TABLE'
				ORDER BY TABLE_NAME
			`)
			if err != nil {
				continue
			}

			var tables []string
			for tableRows.Next() {
				var name string
				tableRows.Scan(&name)
				tables = append(tables, name)
			}
			tableRows.Close()

			// 每张表检查列
			for _, table := range tables {
				colRows, err := db.Query(fmt.Sprintf(`
					SELECT COLUMN_NAME, DATA_TYPE
					FROM INFORMATION_SCHEMA.COLUMNS
					WHERE TABLE_NAME = '%s'
					ORDER BY ORDINAL_POSITION
				`, table))
				if err != nil {
					continue
				}

				var relatedCols []string
				for colRows.Next() {
					var colName, dataType string
					colRows.Scan(&colName, &dataType)
					upper := strings.ToUpper(colName)
					if upper == "CMD_GUID" || upper == "COMMAND_GUID" ||
						strings.Contains(upper, "CMD_") && strings.Contains(upper, "GUID") {
						relatedCols = append(relatedCols, fmt.Sprintf("%s(%s)", colName, dataType))
					}
				}
				colRows.Close()

				if len(relatedCols) > 0 {
					var count int
					db.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM [%s]", table)).Scan(&count)
					t.Logf("  [%s] 引用列: %v, 行数: %d", table, relatedCols, count)
				}
			}

			break // 只看第一个子数据源
		}
	})

	// ===== 3. 查看 B_COMMAND 的完整关联关系 =====
	t.Run("3_B_COMMAND关联关系详情", func(t *testing.T) {
		for _, dsName := range names {
			if dsName == "primary" {
				continue
			}
			db, err := Manager.Get(dsName)
			if err != nil {
				continue
			}

			t.Logf("\n=== [%s] B_COMMAND 关联关系详情 ===", dsName)

			// 3.1 B_COMMAND 与 B_JUDGE 的关联
			t.Log("\n--- B_COMMAND ← B_JUDGE (通过 CMD_GUID) ---")
			var judgeCount int
			db.QueryRow("SELECT COUNT(*) FROM B_JUDGE").Scan(&judgeCount)
			t.Logf("  B_JUDGE 总数: %d", judgeCount)

			rows, err := db.Query(`
				SELECT TOP 5 c.CMD_GUID, c.CMD_CODE, c.CMD_NAME, COUNT(j.JUDGE_GUID) as judge_cnt
				FROM B_COMMAND c
				LEFT JOIN B_JUDGE j ON c.CMD_GUID = j.CMD_GUID
				GROUP BY c.CMD_GUID, c.CMD_CODE, c.CMD_NAME
				ORDER BY judge_cnt DESC
			`)
			if err == nil {
				defer rows.Close()
				t.Logf("  TOP 5 指令关联的判据数量:")
				for rows.Next() {
					var cmdGUID, cnt int64
					var code, name string
					rows.Scan(&cmdGUID, &code, &name, &cnt)
					t.Logf("    CMD_GUID=%d CODE=%s NAME=%s → %d 条判据", cmdGUID, code, name, cnt)
				}
			}

			// 3.2 B_COMMAND 与 B_TEST_CMD 的关联
			t.Log("\n--- B_COMMAND 与 B_TEST_CMD ---")
			var testCmdCount int
			err = db.QueryRow("SELECT COUNT(*) FROM B_TEST_CMD").Scan(&testCmdCount)
			if err == nil {
				t.Logf("  B_TEST_CMD 总数: %d", testCmdCount)
				showTableSample(t, db, "B_TEST_CMD", 3)
			} else {
				t.Logf("  B_TEST_CMD 表不存在或查询失败")
			}

			// 3.3 B_COMMAND 与 B_CMD_CLASS 的关联
			t.Log("\n--- B_COMMAND → B_CMD_CLASS (通过 CMD_CLASS_GUID) ---")
			var cmdClassCount int
			db.QueryRow("SELECT COUNT(*) FROM B_CMD_CLASS").Scan(&cmdClassCount)
			t.Logf("  B_CMD_CLASS 总数: %d", cmdClassCount)

			rows2, err := db.Query(`
				SELECT TOP 5 cc.CMD_CLASS_GUID, cc.CMD_CLASS_NAME, cc.CMD_CLASS_OTHERNAME, COUNT(c.CMD_GUID) as cmd_cnt
				FROM B_CMD_CLASS cc
				LEFT JOIN B_COMMAND c ON cc.CMD_CLASS_GUID = c.CMD_CLASS_GUID
				GROUP BY cc.CMD_CLASS_GUID, cc.CMD_CLASS_NAME, cc.CMD_CLASS_OTHERNAME
				ORDER BY cmd_cnt DESC
			`)
			if err == nil {
				defer rows2.Close()
				t.Logf("  TOP 5 指令分类关联的指令数量:")
				for rows2.Next() {
					var classGUID, cnt int64
					var name, otherName sql.NullString
					rows2.Scan(&classGUID, &name, &otherName, &cnt)
					t.Logf("    CLASS_GUID=%d NAME=%s OTHER=%s → %d 条指令", classGUID, nullStr2(name), nullStr2(otherName), cnt)
				}
			}

			// 3.4 B_COMMAND 与 B_SYS_CLASS 的关联 (通过 SYSTEM_GUID)
			t.Log("\n--- B_COMMAND → B_SYS_CLASS (通过 SYSTEM_GUID) ---")
			rows3, err := db.Query(`
				SELECT TOP 5 sc.GU_ID, sc.SYS_NAME, sc.SYS_CODE, COUNT(c.CMD_GUID) as cmd_cnt
				FROM B_SYS_CLASS sc
				LEFT JOIN B_COMMAND c ON sc.GU_ID = c.SYSTEM_GUID
				GROUP BY sc.GU_ID, sc.SYS_NAME, sc.SYS_CODE
				ORDER BY cmd_cnt DESC
			`)
			if err == nil {
				defer rows3.Close()
				t.Logf("  TOP 5 分系统关联的指令数量:")
				for rows3.Next() {
					var sysGUID, cnt int64
					var name, code string
					rows3.Scan(&sysGUID, &name, &code, &cnt)
					t.Logf("    SYS_GUID=%d NAME=%s CODE=%s → %d 条指令", sysGUID, name, code, cnt)
				}
			} else {
				t.Logf("  B_COMMAND 可能没有 SYSTEM_GUID 列: %v", err)
			}

			break
		}
	})

	// ===== 4. 在主库 HT2_GLOBAL 中搜索与 B_COMMAND 相关的表 =====
	t.Run("4_主库HT2_GLOBAL中搜索", func(t *testing.T) {
		primaryDB, err := Manager.GetPrimary()
		if err != nil {
			t.Fatalf("获取主库失败: %v", err)
		}

		t.Log("\n=== 主库 HT2_GLOBAL 中与 B_COMMAND 相关的表 ===")

		// 列出所有表
		rows, err := primaryDB.Query(`
			SELECT TABLE_NAME FROM INFORMATION_SCHEMA.TABLES
			WHERE TABLE_TYPE = 'BASE TABLE'
			ORDER BY TABLE_NAME
		`)
		if err != nil {
			t.Fatalf("查询表列表失败: %v", err)
		}

		var tables []string
		for rows.Next() {
			var name string
			rows.Scan(&name)
			tables = append(tables, name)
		}
		rows.Close()

		keywords := []string{"COMMAND", "CMD", "BATH", "STYLE", "SATELLITE", "ALGORITHM"}
		t.Logf("搜索与指令/批次/型号/卫星/算法相关的表:")
		for _, table := range tables {
			upper := strings.ToUpper(table)
			for _, kw := range keywords {
				if strings.Contains(upper, kw) {
					var count int
					primaryDB.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM [%s]", table)).Scan(&count)
					t.Logf("  [%s] %d 条", table, count)
					break
				}
			}
		}
	})

	// ===== 5. 跨库搜索 PARENT_GUID 列 =====
	t.Run("5_所有库中PARENT_GUID列的使用", func(t *testing.T) {
		for _, dsName := range names {
			db, err := Manager.Get(dsName)
			if err != nil {
				continue
			}

			t.Logf("\n[%s] 所有包含 PARENT_GUID 列的表:", dsName)

			tableRows, err := db.Query(`
				SELECT TABLE_NAME FROM INFORMATION_SCHEMA.TABLES
				WHERE TABLE_TYPE = 'BASE TABLE'
				ORDER BY TABLE_NAME
			`)
			if err != nil {
				continue
			}

			var tables []string
			for tableRows.Next() {
				var name string
				tableRows.Scan(&name)
				tables = append(tables, name)
			}
			tableRows.Close()

			found := false
			for _, table := range tables {
				colRows, err := db.Query(fmt.Sprintf(`
					SELECT COLUMN_NAME, DATA_TYPE
					FROM INFORMATION_SCHEMA.COLUMNS
					WHERE TABLE_NAME = '%s' AND COLUMN_NAME = 'PARENT_GUID'
				`, table))
				if err != nil {
					continue
				}

				if colRows.Next() {
					var colName, dataType string
					colRows.Scan(&colName, &dataType)
					var count int
					db.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM [%s]", table)).Scan(&count)

					// 查看 PARENT_GUID 的去重值分布
					distinctRows, _ := db.Query(fmt.Sprintf(
						"SELECT PARENT_GUID, COUNT(*) as cnt FROM [%s] GROUP BY PARENT_GUID ORDER BY cnt DESC", table))
					var distinctVals []string
					if distinctRows != nil {
						for distinctRows.Next() {
							var pg, cnt int64
							distinctRows.Scan(&pg, &cnt)
							distinctVals = append(distinctVals, fmt.Sprintf("%d(%d条)", pg, cnt))
						}
						distinctRows.Close()
					}

					t.Logf("  [%s].PARENT_GUID(%s) 总行数: %d, PARENT_GUID分布: %v",
						table, dataType, count, distinctVals)
					found = true
				}
				colRows.Close()
			}

			if !found {
				t.Logf("  (该库中没有包含 PARENT_GUID 列的表)")
			}
		}
	})
}

func showTableSample(t *testing.T, db *sql.DB, tableName string, limit int) {
	dataRows, err := db.Query(fmt.Sprintf("SELECT TOP %d * FROM [%s]", limit, tableName))
	if err != nil {
		return
	}
	defer dataRows.Close()

	cols, _ := dataRows.Columns()
	for dataRows.Next() {
		values := make([]interface{}, len(cols))
		ptrs := make([]interface{}, len(cols))
		for i := range values {
			ptrs[i] = &values[i]
		}
		dataRows.Scan(ptrs...)
		row := ""
		for i, v := range values {
			if i > 0 {
				row += " | "
			}
			row += fmt.Sprintf("%s=%v", cols[i], v)
		}
		t.Logf("    %s", row)
	}
}
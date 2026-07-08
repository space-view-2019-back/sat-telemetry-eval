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

// TestExploreCommandJudgeAndMonitorDatabases 探索"指令关联判读参数"和"常监视判读规则"涉及的数据库和表
// 只读操作，不做任何修改和删除
func TestExploreCommandJudgeAndMonitorDatabases(t *testing.T) {
	cfgPath := "../../../configs/config.dev.yaml"
	cfg, err := config.LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("加载配置失败: %v", err)
	}

	t.Run("A-1_连接HT2_GLOBAL主库_查看全局表", func(t *testing.T) {
		db, err := sql.Open("sqlserver", cfg.Database.SQLServer.GetDSN())
		if err != nil {
			t.Fatalf("连接 HT2_GLOBAL 失败: %v", err)
		}
		defer db.Close()

		if err := db.Ping(); err != nil {
			t.Fatalf("Ping HT2_GLOBAL 失败: %v", err)
		}
		t.Log("已连接 HT2_GLOBAL 主库")

		// 列出 HT2_GLOBAL 中所有用户表
		rows, err := db.Query(`
			SELECT TABLE_NAME
			FROM INFORMATION_SCHEMA.TABLES
			WHERE TABLE_TYPE = 'BASE TABLE'
			ORDER BY TABLE_NAME
		`)
		if err != nil {
			t.Fatalf("查询表列表失败: %v", err)
		}
		defer rows.Close()

		t.Log("HT2_GLOBAL 主库中的所有表:")
		var allTables []string
		for rows.Next() {
			var name string
			rows.Scan(&name)
			allTables = append(allTables, name)
			t.Logf("  - %s", name)
		}

		// 搜索与 指令/判读/监视 相关的表
		t.Log("\n搜索与 指令(command)/判读(judge)/监视(monitor) 相关的表:")
		keywords := []string{"COMMAND", "JUDGE", "MONITOR", "SURVEIL", "RULE", "PARAM", "JUDG"}
		for _, table := range allTables {
			upper := strings.ToUpper(table)
			for _, kw := range keywords {
				if strings.Contains(upper, kw) {
					t.Logf("  *** 匹配 [%s]: %s", kw, table)
					break
				}
			}
		}
	})

	t.Run("A-2_查看G_STYLE获取子数据源", func(t *testing.T) {
		db, err := sql.Open("sqlserver", cfg.Database.SQLServer.GetDSN())
		if err != nil {
			t.Fatalf("连接失败: %v", err)
		}
		defer db.Close()

		rows, err := db.Query(`
			SELECT STYLE_GUID, STYLE_CODE, STYLE_NAME,
			       STYLE_DB_IP, STYLE_DB_PORT, STYLE_DB_NAME,
			       STYLE_DB_USER
			FROM G_STYLE
		`)
		if err != nil {
			t.Fatalf("查询 G_STYLE 失败: %v", err)
		}
		defer rows.Close()

		t.Log("G_STYLE 子数据源配置:")
		for rows.Next() {
			var guid int64
			var code, name, ip, dbName, user string
			var port int
			rows.Scan(&guid, &code, &name, &ip, &port, &dbName, &user)
			t.Logf("  [%s] %s → %s:%d/%s (user=%s)", code, name, ip, port, dbName, user)
		}
	})

	t.Run("A-3_子数据源表结构发现_搜索判读和监视相关表", func(t *testing.T) {
		// 初始化多数据源管理器
		if err := InitSQLServer(); err != nil {
			t.Fatalf("初始化多数据源失败: %v", err)
		}
		defer Manager.CloseAll()

		names := Manager.Names()
		t.Logf("已注册数据源 (%d 个): %v", len(names), names)

		// 搜索关键词
		keywords := []string{
			"COMMAND", "JUDGE", "MONITOR", "SURVEIL", "RULE",
			"PARAM", "JUDG", "WATCH", "ALARM", "CHECK",
			"THRESHOLD", "LIMIT", "CONSTRAINT",
		}

		for _, dsName := range names {
			if dsName == "primary" {
				continue
			}
			db, err := Manager.Get(dsName)
			if err != nil {
				t.Logf("[%s] 获取失败: %v", dsName, err)
				continue
			}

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

			t.Logf("\n[%s] 共 %d 张表:", dsName, len(tables))
			for _, table := range tables {
				t.Logf("  - %s", table)
			}

			// 搜索匹配关键词的表
			t.Logf("[%s] 与指令/判读/监视相关的表:", dsName)
			for _, table := range tables {
				upper := strings.ToUpper(table)
				for _, kw := range keywords {
					if strings.Contains(upper, kw) {
						t.Logf("  *** 匹配 [%s]: %s", kw, table)
						break
					}
				}
			}
		}
	})

	t.Run("B-1_查看B_COMMAND表结构和数据", func(t *testing.T) {
		if err := InitSQLServer(); err != nil {
			t.Fatalf("初始化多数据源失败: %v", err)
		}
		defer Manager.CloseAll()

		// 取第一个子数据源查看 B_COMMAND
		for _, dsName := range Manager.Names() {
			if dsName == "primary" {
				continue
			}
			db, err := Manager.Get(dsName)
			if err != nil {
				continue
			}

			// 查看 B_COMMAND 表结构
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

			t.Logf("[%s] B_COMMAND 表结构:", dsName)
			for cols.Next() {
				var colName, dataType, isNullable string
				var maxLen sql.NullInt64
				cols.Scan(&colName, &dataType, &isNullable, &maxLen)
				lenStr := "NULL"
				if maxLen.Valid {
					lenStr = fmt.Sprintf("%d", maxLen.Int64)
				}
				t.Logf("  %-30s %-15s nullable=%-3s maxlen=%s", colName, dataType, isNullable, lenStr)
			}
			cols.Close()

			// 查看前 5 条数据
			dataRows, err := db.Query("SELECT TOP 5 * FROM B_COMMAND")
			if err != nil {
				t.Logf("[%s] 查询 B_COMMAND 数据失败: %v", dsName, err)
				continue
			}
			dataCols, _ := dataRows.Columns()
			t.Logf("[%s] B_COMMAND 前5条数据 (列: %v):", dsName, dataCols)
			count := 0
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
				t.Logf("  [%d] %s", count+1, row)
				count++
			}
			dataRows.Close()

			// 总数
			var total int
			db.QueryRow("SELECT COUNT(*) FROM B_COMMAND").Scan(&total)
			t.Logf("[%s] B_COMMAND 总数: %d", dsName, total)

			break // 只看第一个子数据源
		}
	})

	t.Run("B-2_查看所有子数据源中与指令关联判读参数相关的表的数据", func(t *testing.T) {
		if err := InitSQLServer(); err != nil {
			t.Fatalf("初始化多数据源失败: %v", err)
		}
		defer Manager.CloseAll()

		// 可能的表名模式
		targetTables := []string{
			"B_COMMAND", "B_CMD", "B_JUDGE", "B_JUDG",
			"B_PARAM", "B_PARA_CLASS",
			"B_MONITOR", "B_WATCH", "B_ALARM",
			"B_RULE", "B_THRESHOLD", "B_LIMIT",
			"B_CHECK", "B_CONSTRAINT",
		}

		for _, dsName := range Manager.Names() {
			if dsName == "primary" {
				continue
			}
			db, err := Manager.Get(dsName)
			if err != nil {
				continue
			}

			t.Logf("\n[%s] 检查目标表:", dsName)
			for _, table := range targetTables {
				var count int
				err := db.QueryRow(fmt.Sprintf(
					"SELECT COUNT(*) FROM INFORMATION_SCHEMA.TABLES WHERE TABLE_NAME = '%s'", table,
				)).Scan(&count)
				if err != nil || count == 0 {
					continue
				}

				// 表存在，查看数据
				var dataCount int
				db.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM %s", table)).Scan(&dataCount)
				t.Logf("  %s: %d 条记录", table, dataCount)

				// 查看前 3 条
				dataRows, err := db.Query(fmt.Sprintf("SELECT TOP 3 * FROM %s", table))
				if err != nil {
					t.Logf("    查询数据失败: %v", err)
					continue
				}
				cols, _ := dataRows.Columns()
				t.Logf("    列: %v", cols)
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
						row += fmt.Sprintf("%v", v)
					}
					t.Logf("    %s", row)
				}
				dataRows.Close()
			}

			break // 只看第一个子数据源的详细数据
		}
	})

	t.Run("C-1_PostgreSQL自身库_查看规则引擎表", func(t *testing.T) {
		pgDB, err := sql.Open("postgres", cfg.Database.PostgreSQL.GetDSN())
		if err != nil {
			t.Fatalf("连接 PostgreSQL 失败: %v", err)
		}
		defer pgDB.Close()

		if err := pgDB.Ping(); err != nil {
			t.Fatalf("Ping PostgreSQL 失败: %v", err)
		}
		t.Log("已连接 PostgreSQL (sat_telemetry_eval)")

		// 列出所有用户表
		rows, err := pgDB.Query(`
			SELECT tablename FROM pg_tables
			WHERE schemaname = 'public'
			ORDER BY tablename
		`)
		if err != nil {
			t.Fatalf("查询 PostgreSQL 表列表失败: %v", err)
		}
		defer rows.Close()

		t.Log("PostgreSQL 中的所有表:")
		for rows.Next() {
			var name string
			rows.Scan(&name)
			t.Logf("  - %s", name)
		}

		// 查看 rule_set 表结构和数据
		t.Log("\n--- rule_set 表 ---")
		ruleRows, err := pgDB.Query(`
			SELECT id, code, name, algorithm_code, rule_type, target_object, current_version, status
			FROM rule_set
			ORDER BY id
			LIMIT 10
		`)
		if err != nil {
			t.Logf("查询 rule_set 失败 (表可能不存在): %v", err)
		} else {
			defer ruleRows.Close()
			count := 0
			for ruleRows.Next() {
				var id int64
				var code, name, algCode, ruleType, targetObj, status string
				var version int64
				ruleRows.Scan(&id, &code, &name, &algCode, &ruleType, &targetObj, &version, &status)
				t.Logf("  [%d] code=%s name=%s alg=%s type=%s target=%s ver=%d status=%s",
					id, code, name, algCode, ruleType, targetObj, version, status)
				count++
			}
			if count == 0 {
				t.Log("  (rule_set 表为空)")
			}

			var total int
			pgDB.QueryRow("SELECT COUNT(*) FROM rule_set").Scan(&total)
			t.Logf("  rule_set 总数: %d", total)
		}

		// 查看 rule_version 表数据
		t.Log("\n--- rule_version 表 ---")
		verRows, err := pgDB.Query(`
			SELECT id, rule_set_id, version, status, created_by, created_at
			FROM rule_version
			ORDER BY id
			LIMIT 10
		`)
		if err != nil {
			t.Logf("查询 rule_version 失败: %v", err)
		} else {
			defer verRows.Close()
			count := 0
			for verRows.Next() {
				var id, ruleSetID, version int64
				var status, createdBy string
				var createdAt sql.NullTime
				verRows.Scan(&id, &ruleSetID, &version, &status, &createdBy, &createdAt)
				t.Logf("  [%d] rule_set_id=%d ver=%d status=%s by=%s at=%v",
					id, ruleSetID, version, status, createdBy, createdAt)
				count++
			}
			if count == 0 {
				t.Log("  (rule_version 表为空)")
			}

			var total int
			pgDB.QueryRow("SELECT COUNT(*) FROM rule_version").Scan(&total)
			t.Logf("  rule_version 总数: %d", total)
		}
	})

	t.Run("C-2_PostgreSQL搜索可能与判读和监视相关的表", func(t *testing.T) {
		pgDB, err := sql.Open("postgres", cfg.Database.PostgreSQL.GetDSN())
		if err != nil {
			t.Fatalf("连接 PostgreSQL 失败: %v", err)
		}
		defer pgDB.Close()

		// 搜索含有 judge/monitor/rule/command/param 关键词的表
		rows, err := pgDB.Query(`
			SELECT tablename FROM pg_tables
			WHERE schemaname = 'public'
			AND (
				tablename ILIKE '%judge%'
				OR tablename ILIKE '%monitor%'
				OR tablename ILIKE '%command%'
				OR tablename ILIKE '%param%'
				OR tablename ILIKE '%rule%'
				OR tablename ILIKE '%surveil%'
				OR tablename ILIKE '%watch%'
				OR tablename ILIKE '%alarm%'
			)
			ORDER BY tablename
		`)
		if err != nil {
			t.Fatalf("搜索失败: %v", err)
		}
		defer rows.Close()

		t.Log("PostgreSQL 中与判读/监视相关的表:")
		found := false
		for rows.Next() {
			var name string
			rows.Scan(&name)
			t.Logf("  *** %s", name)
			found = true
		}
		if !found {
			t.Log("  (未找到相关表)")
		}
	})
}

// TestDeepDiveCommandAndJudgeTables 深入查看指令关联判读参数相关的表数据
// 这个测试在第一个测试发现表之后，进一步查看具体数据
func TestDeepDiveCommandAndJudgeTables(t *testing.T) {
	cfgPath := "../../../configs/config.dev.yaml"
	_, err := config.LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("加载配置失败: %v", err)
	}

	if err := InitSQLServer(); err != nil {
		t.Fatalf("初始化多数据源失败: %v", err)
	}
	defer Manager.CloseAll()

	// 对每个子数据源，查看所有表并逐个检查数据
	for _, dsName := range Manager.Names() {
		if dsName == "primary" {
			continue
		}
		db, err := Manager.Get(dsName)
		if err != nil {
			t.Logf("[%s] 获取失败: %v", dsName, err)
			continue
		}

		t.Logf("\n====== 子数据源 [%s] 全表扫描 ======", dsName)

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

		// 对每张表，查看列和前 3 条数据
		for _, table := range tables {
			var count int
			err := db.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM [%s]", table)).Scan(&count)
			if err != nil {
				continue
			}

			t.Logf("\n  [%s.%s] 共 %d 条", dsName, table, count)

			// 查看列结构
			cols, err := db.Query(fmt.Sprintf(`
				SELECT COLUMN_NAME, DATA_TYPE
				FROM INFORMATION_SCHEMA.COLUMNS
				WHERE TABLE_NAME = '%s'
				ORDER BY ORDINAL_POSITION
			`, table))
			if err != nil {
				continue
			}
			var colInfo []string
			for cols.Next() {
				var colName, dataType string
				cols.Scan(&colName, &dataType)
				colInfo = append(colInfo, fmt.Sprintf("%s(%s)", colName, dataType))
			}
			cols.Close()
			t.Logf("    列: %s", strings.Join(colInfo, ", "))

			// 查看前 3 条数据（仅对行数较少的表）
			if count > 0 && count <= 10000 {
				dataRows, err := db.Query(fmt.Sprintf("SELECT TOP 3 * FROM [%s]", table))
				if err != nil {
					t.Logf("    查询数据失败: %v", err)
					continue
				}
				dataCols, _ := dataRows.Columns()
				rowNum := 0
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
						row += fmt.Sprintf("%v", v)
					}
					t.Logf("    [行%d] %s", rowNum+1, row)
					rowNum++
				}
				dataRows.Close()
			} else if count > 10000 {
				t.Logf("    (数据量过大，跳过抽样)")
			}
		}

		// 只深入查看第一个可用的子数据源
		break
	}
}

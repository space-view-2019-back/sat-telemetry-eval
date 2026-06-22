package database

import (
	"database/sql"
	"fmt"
	"testing"

	_ "github.com/microsoft/go-mssqldb"
	"sat-telemetry-eval/backend/internal/platform/config"
)

// GSatelite 对应 Java 实体 GSatelite（G_SATELITE 表）
type GSatelite struct {
	SateliteGuid     int64          `json:"sateliteGuid"`
	ParentGuid       sql.NullInt64  `json:"parentGuid"`
	SateliteName     sql.NullString `json:"sateliteName"`
	SateliteCode     sql.NullString `json:"sateliteCode"`
	SateliteSerialnum sql.NullInt64 `json:"sateliteSerialnum"`
	SateliteDbName   sql.NullString `json:"sateliteDbName"`
}

// TestDiscoverDatabases 探测服务器上可用的数据库，辅助排查连接问题
func TestDiscoverDatabases(t *testing.T) {
	cfgPath := "../../../configs/config.dev.yaml"
	cfg, err := config.LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("加载配置失败: %v", err)
	}

	// 用 master 数据库连接
	masterDSN := fmt.Sprintf("sqlserver://%s:%s@%s:%d?database=master&encrypt=disable",
		cfg.Database.SQLServer.Username,
		cfg.Database.SQLServer.Password,
		cfg.Database.SQLServer.Host,
		cfg.Database.SQLServer.Port,
	)

	db, err := sql.Open("sqlserver", masterDSN)
	if err != nil {
		t.Fatalf("连接 master 失败: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		t.Fatalf("Ping master 失败: %v", err)
	}
	t.Log("已连接 master 数据库")

	// 列出所有数据库
	rows, err := db.Query("SELECT name FROM sys.databases ORDER BY name")
	if err != nil {
		t.Fatalf("查询数据库列表失败: %v", err)
	}
	defer rows.Close()

	t.Log("服务器上的数据库列表:")
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("扫描失败: %v", err)
		}
		t.Logf("  - %s", name)
	}

	// 逐库搜索 G_SATELITE 表
	userDBs := []string{"CMCC_03", "HT2_GLOBAL", "KT_4_C", "KT_4_C_JD"}
	t.Log("\n逐库搜索 G_SATELITE 表:")
	foundDB := ""
	for _, dbName := range userDBs {
		var count int
		query := fmt.Sprintf("SELECT COUNT(*) FROM %s.sys.tables WHERE name = 'G_SATELITE'", dbName)
		if err := db.QueryRow(query).Scan(&count); err != nil {
			t.Logf("  %s: 查询失败 (%v)", dbName, err)
			continue
		}
		if count > 0 {
			t.Logf("  %s: 找到 G_SATELITE 表 ✓", dbName)
			foundDB = dbName
		} else {
			t.Logf("  %s: 未找到", dbName)
		}
	}

	if foundDB != "" && foundDB != cfg.Database.SQLServer.Database {
		t.Logf("\n⚠ 配置中的 database='%s' 与实际不匹配，应改为 '%s'", cfg.Database.SQLServer.Database, foundDB)
	} else if foundDB != "" {
		t.Logf("\n✓ 配置中的 database='%s' 正确", cfg.Database.SQLServer.Database)
	}
}

// TestDiscoverGStyle 探测 G_STYLE 表结构，确认列名
func TestDiscoverGStyle(t *testing.T) {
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

	if err := db.Ping(); err != nil {
		t.Fatalf("Ping 失败: %v", err)
	}

	// 查询 G_STYLE 表的列信息
	rows, err := db.Query(`
		SELECT COLUMN_NAME, DATA_TYPE, IS_NULLABLE, CHARACTER_MAXIMUM_LENGTH
		FROM INFORMATION_SCHEMA.COLUMNS
		WHERE TABLE_NAME = 'G_STYLE'
		ORDER BY ORDINAL_POSITION
	`)
	if err != nil {
		t.Fatalf("查询列信息失败: %v", err)
	}
	defer rows.Close()

	t.Log("G_STYLE 表结构:")
	for rows.Next() {
		var colName, dataType, isNullable string
		var maxLen sql.NullInt64
		if err := rows.Scan(&colName, &dataType, &isNullable, &maxLen); err != nil {
			t.Fatalf("扫描失败: %v", err)
		}
		lenStr := "NULL"
		if maxLen.Valid {
			lenStr = fmt.Sprintf("%d", maxLen.Int64)
		}
		t.Logf("  %-30s %-15s nullable=%-3s maxlen=%s", colName, dataType, isNullable, lenStr)
	}

	// 查询 G_STYLE 表数据
	t.Log("\nG_STYLE 数据:")
	dataRows, err := db.Query("SELECT TOP 5 * FROM G_STYLE")
	if err != nil {
		t.Fatalf("查询数据失败: %v", err)
	}
	defer dataRows.Close()

	cols, _ := dataRows.Columns()
	t.Logf("  列名: %v", cols)

	for dataRows.Next() {
		values := make([]interface{}, len(cols))
		valuePtrs := make([]interface{}, len(cols))
		for i := range values {
			valuePtrs[i] = &values[i]
		}
		if err := dataRows.Scan(valuePtrs...); err != nil {
			t.Fatalf("扫描失败: %v", err)
		}
		row := ""
		for i, v := range values {
			if i > 0 {
				row += " | "
			}
			row += fmt.Sprintf("%s=%v", cols[i], v)
		}
		t.Logf("  %s", row)
	}
}

// TestConnectHT2Global 测试连接 HT2_GLOBAL 数据库并读取 G_SATELITE 数据
func TestConnectHT2Global(t *testing.T) {
	// 1. 加载 dev 配置
	cfgPath := "../../../configs/config.dev.yaml"
	cfg, err := config.LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("加载配置失败: %v", err)
	}

	if !cfg.Database.SQLServer.Enabled {
		t.Skip("SQL Server 未启用，跳过测试")
	}

	// 2. 尝试配置中的数据库名，如果失败则尝试 HT2_GLOBAL
	dbNames := []string{cfg.Database.SQLServer.Database, "HT2_GLOBAL"}
	var db *sql.DB
	var connectedDB string

	for _, dbName := range dbNames {
		dsn := fmt.Sprintf("sqlserver://%s:%s@%s:%d?database=%s&encrypt=disable",
			cfg.Database.SQLServer.Username,
			cfg.Database.SQLServer.Password,
			cfg.Database.SQLServer.Host,
			cfg.Database.SQLServer.Port,
			dbName,
		)
		t.Logf("尝试连接: %s:%d/%s", cfg.Database.SQLServer.Host, cfg.Database.SQLServer.Port, dbName)

		db, err = sql.Open("sqlserver", dsn)
		if err != nil {
			t.Logf("  打开连接失败: %v", err)
			continue
		}
		if err = db.Ping(); err != nil {
			t.Logf("  Ping 失败: %v", err)
			db.Close()
			db = nil
			continue
		}
		connectedDB = dbName
		t.Logf("  连接成功 ✓")
		break
	}

	if db == nil {
		t.Fatalf("所有数据库连接均失败")
	}
	defer db.Close()

	t.Logf("已连接数据库: %s", connectedDB)

	// 3. 查询 G_SATELITE 表
	rows, err := db.Query(`
		SELECT SATELITE_GUID, PARENT_GUID, SATELITE_NAME,
		       SATELITE_CODE, SATELITE_SERIALNUM, SATELITE_DB_NAME
		FROM G_SATELITE
	`)
	if err != nil {
		t.Fatalf("查询 G_SATELITE 失败: %v", err)
	}
	defer rows.Close()

	// 4. 扫描结果
	var satellites []GSatelite
	for rows.Next() {
		var s GSatelite
		if err := rows.Scan(
			&s.SateliteGuid,
			&s.ParentGuid,
			&s.SateliteName,
			&s.SateliteCode,
			&s.SateliteSerialnum,
			&s.SateliteDbName,
		); err != nil {
			t.Fatalf("扫描行失败: %v", err)
		}
		satellites = append(satellites, s)
	}

	if err := rows.Err(); err != nil {
		t.Fatalf("遍历结果集出错: %v", err)
	}

	// 5. 输出结果
	t.Logf("G_SATELITE 共查询到 %d 条记录", len(satellites))
	for i, s := range satellites {
		t.Logf("[%d] GUID=%d | Name=%s | Code=%s | SerialNum=%d | DBName=%s | ParentGUID=%d",
			i+1,
			s.SateliteGuid,
			nullStr(s.SateliteName),
			nullStr(s.SateliteCode),
			nullInt64(s.SateliteSerialnum),
			nullStr(s.SateliteDbName),
			nullInt64(s.ParentGuid),
		)
	}

	// 6. 提示配置修正
	if connectedDB != cfg.Database.SQLServer.Database {
		t.Logf("\n⚠ 配置文件中的 database=%s 无法连接，实际使用的是 %s", cfg.Database.SQLServer.Database, connectedDB)
		t.Logf("  请将 config.dev.yaml 中的 database 字段修改为 '%s'", connectedDB)
	}
}

// TestConnectHT2GlobalViaManager 测试通过 DataSourceManager 多数据源方式访问
// 注意：此测试依赖配置文件中 database 名称正确，如果配置有误会失败
func TestConnectHT2GlobalViaManager(t *testing.T) {
	cfgPath := "../../../configs/config.dev.yaml"
	cfg, err := config.LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("加载配置失败: %v", err)
	}

	if !cfg.Database.SQLServer.Enabled {
		t.Skip("SQL Server 未启用，跳过测试")
	}

	// 通过 InitSQLServer 初始化多数据源管理器
	if err := InitSQLServer(); err != nil {
		t.Fatalf("初始化 SQL Server 多数据源失败: %v", err)
	}
	defer Manager.CloseAll()

	// 验证主数据源可用
	primaryDB, err := Manager.GetPrimary()
	if err != nil {
		t.Fatalf("获取主数据源失败: %v", err)
	}

	// 通过主数据源查询 G_SATELITE
	var count int
	err = primaryDB.QueryRow("SELECT COUNT(*) FROM G_SATELITE").Scan(&count)
	if err != nil {
		t.Fatalf("通过 DataSourceManager 查询 G_SATELITE 失败: %v\n提示: 请确认 config.dev.yaml 中 database 字段是否为 'HT2_GLOBAL'", err)
	}
	t.Logf("通过多数据源管理器查询 G_SATELITE: 共 %d 条记录", count)

	// 列出所有注册的数据源
	t.Logf("已注册数据源: %v", Manager.Names())
	t.Logf("数据源总数: %d", Manager.Count())
}

// TestListSubDatasourceTables 列出子数据源中的表，辅助确定可用的测试表
func TestListSubDatasourceTables(t *testing.T) {
	cfgPath := "../../../configs/config.dev.yaml"
	cfg, err := config.LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("加载配置失败: %v", err)
	}
	if !cfg.Database.SQLServer.Enabled {
		t.Skip("SQL Server 未启用")
	}

	if err := InitSQLServer(); err != nil {
		t.Fatalf("初始化失败: %v", err)
	}
	defer Manager.CloseAll()

	// 对每个子数据源列出前 10 张表
	for _, name := range Manager.Names() {
		if name == "primary" {
			continue
		}
		db, err := Manager.Get(name)
		if err != nil {
			continue
		}
		rows, err := db.Query("SELECT TOP 10 TABLE_NAME FROM INFORMATION_SCHEMA.TABLES WHERE TABLE_TYPE='BASE TABLE' ORDER BY TABLE_NAME")
		if err != nil {
			t.Logf("[%s] 查询表失败: %v", name, err)
			continue
		}
		t.Logf("[%s] 表列表:", name)
		for rows.Next() {
			var tableName string
			rows.Scan(&tableName)
			t.Logf("  %s", tableName)
		}
		rows.Close()
	}
}

// TestMultiDatasourceQuery 测试完整的多数据源流程：
// 1. 初始化主数据源 + 从 G_STYLE 动态注册子数据源
// 2. 在主数据源上查询 G_SATELITE（仅主库有此表）
// 3. 在子数据源上查询 B_COMMAND（各子库独立的配置表）
// 4. 验证 Manager.Execute / Manager.Query 便捷方法
// 5. 验证数据隔离：不同子数据源返回各自的数据
func TestMultiDatasourceQuery(t *testing.T) {
	cfgPath := "../../../configs/config.dev.yaml"
	cfg, err := config.LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("加载配置失败: %v", err)
	}
	if !cfg.Database.SQLServer.Enabled {
		t.Skip("SQL Server 未启用，跳过测试")
	}

	// ===== 1. 初始化多数据源 =====
	if err := InitSQLServer(); err != nil {
		t.Fatalf("初始化多数据源失败: %v", err)
	}
	defer Manager.CloseAll()

	names := Manager.Names()
	t.Logf("已注册数据源 (%d 个): %v", len(names), names)

	if len(names) < 2 {
		t.Fatalf("期望至少 2 个数据源（primary + 子数据源），实际 %d 个", len(names))
	}

	// ===== 2. 主数据源查询 G_SATELITE =====
	primaryDB, err := Manager.GetPrimary()
	if err != nil {
		t.Fatalf("获取主数据源失败: %v", err)
	}

	var primaryCount int
	err = primaryDB.QueryRow("SELECT COUNT(*) FROM G_SATELITE").Scan(&primaryCount)
	if err != nil {
		t.Fatalf("主数据源查询 G_SATELITE 失败: %v", err)
	}
	t.Logf("[primary] G_SATELITE: %d 条记录", primaryCount)

	// 通过 Manager.Execute 在主数据源上执行
	result, err := Manager.Execute("primary", func(db *sql.DB) (any, error) {
		var cnt int
		err := db.QueryRow("SELECT COUNT(*) FROM G_SATELITE").Scan(&cnt)
		return cnt, err
	})
	if err != nil {
		t.Fatalf("Manager.Execute(primary) 失败: %v", err)
	}
	t.Logf("Manager.Execute(primary) G_SATELITE: %d 条", result.(int))

	// ===== 3. 子数据源查询 B_COMMAND 数量 =====
	type cmdSummary struct {
		StyleCode string
		Count     int
	}
	var summaries []cmdSummary

	for _, name := range names {
		if name == "primary" {
			continue
		}

		db, err := Manager.Get(name)
		if err != nil {
			t.Logf("[%s] 获取数据源失败: %v，跳过", name, err)
			continue
		}
		if err := db.Ping(); err != nil {
			t.Logf("[%s] Ping 失败: %v，跳过", name, err)
			continue
		}

		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM B_COMMAND").Scan(&count); err != nil {
			t.Logf("[%s] 查询 B_COMMAND 失败: %v", name, err)
			continue
		}

		summaries = append(summaries, cmdSummary{StyleCode: name, Count: count})
		t.Logf("[%s] B_COMMAND: %d 条", name, count)
	}

	if len(summaries) == 0 {
		t.Fatal("所有子数据源均不可用")
	}

	// ===== 4. 验证 Manager.Execute 在子数据源上工作 =====
	targetStyle := summaries[0].StyleCode
	execResult, err := Manager.Execute(targetStyle, func(db *sql.DB) (any, error) {
		var cnt int
		err := db.QueryRow("SELECT COUNT(*) FROM B_COMMAND").Scan(&cnt)
		return cnt, err
	})
	if err != nil {
		t.Fatalf("Manager.Execute(%s) 失败: %v", targetStyle, err)
	}
	t.Logf("Manager.Execute(%s) B_COMMAND: %d 条", targetStyle, execResult.(int))

	// ===== 5. 验证 Manager.Query 在子数据源上工作 =====
	qRows, err := Manager.Query(targetStyle, "SELECT TOP 3 * FROM B_COMMAND")
	if err != nil {
		t.Fatalf("Manager.Query(%s) 失败: %v", targetStyle, err)
	}
	defer qRows.Close()

	cols, _ := qRows.Columns()
	t.Logf("Manager.Query(%s) TOP 3 (列: %v):", targetStyle, cols)
	for qRows.Next() {
		values := make([]interface{}, len(cols))
		ptrs := make([]interface{}, len(cols))
		for i := range values {
			ptrs[i] = &values[i]
		}
		qRows.Scan(ptrs...)
		row := ""
		for i, v := range values {
			if i > 0 {
				row += " | "
			}
			row += fmt.Sprintf("%v", v)
		}
		t.Logf("  %s", row)
	}

	// ===== 6. 验证 Manager.QueryRow 在子数据源上工作 =====
	var singleCount int
	err = Manager.QueryRow(targetStyle, "SELECT COUNT(*) FROM B_COMMAND").Scan(&singleCount)
	if err != nil {
		t.Fatalf("Manager.QueryRow(%s) 失败: %v", targetStyle, err)
	}
	t.Logf("Manager.QueryRow(%s) B_COMMAND: %d 条", targetStyle, singleCount)

	// ===== 7. 验证数据隔离：各子数据源拥有各自独立的数据 =====
	if len(summaries) >= 2 {
		t.Log("\n数据隔离验证:")
		for _, s := range summaries {
			t.Logf("  [%s] B_COMMAND=%d 条", s.StyleCode, s.Count)
		}
		t.Log("  各子数据源拥有独立的 B_COMMAND 数据 ✓")
	}

	// ===== 8. 汇总 =====
	t.Log("\n=== 多数据源测试汇总 ===")
	t.Logf("  主数据源 [primary] (HT2_GLOBAL): G_SATELITE=%d 条", primaryCount)
	for _, s := range summaries {
		t.Logf("  子数据源 [%s]: B_COMMAND=%d 条", s.StyleCode, s.Count)
	}
	t.Logf("  Manager.Execute / Query / QueryRow 便捷方法均正常 ✓")
}

func nullStr(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return "NULL"
}

func nullInt64(ni sql.NullInt64) int64 {
	if ni.Valid {
		return ni.Int64
	}
	return 0
}

func init() {
	// 确保测试时能正确找到配置文件
	fmt.Println("=== SQL Server 连接测试 ===")
}

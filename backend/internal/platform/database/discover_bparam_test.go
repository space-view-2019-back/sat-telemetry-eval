package database

import (
	"fmt"
	"testing"

	"sat-telemetry-eval/backend/internal/platform/config"
)

// TestDiscoverBParamColumns 探测 B_PARAM 表的完整列结构
func TestDiscoverBParamColumns(t *testing.T) {
	cfgPath := "../../../configs/config.dev.yaml"
	_, err := config.LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("加载配置失败: %v", err)
	}

	if err := InitSQLServer(); err != nil {
		t.Fatalf("初始化多数据源失败: %v", err)
	}
	defer Manager.CloseAll()

	// 取第一个可用的子数据源
	var targetDS string
	for _, name := range Manager.Names() {
		if name != "primary" {
			targetDS = name
			break
		}
	}
	if targetDS == "" {
		t.Fatal("没有可用的子数据源")
	}
	t.Logf("使用子数据源: %s", targetDS)

	db, err := Manager.Get(targetDS)
	if err != nil {
		t.Fatalf("获取数据源失败: %v", err)
	}

	// 查询 B_PARAM 表的所有列
	t.Log("\n=== B_PARAM 表完整结构 ===")
	cols, err := db.Query(`
		SELECT COLUMN_NAME, DATA_TYPE, IS_NULLABLE, CHARACTER_MAXIMUM_LENGTH
		FROM INFORMATION_SCHEMA.COLUMNS
		WHERE TABLE_NAME = 'B_PARAM'
		ORDER BY ORDINAL_POSITION
	`)
	if err != nil {
		t.Fatalf("查询 B_PARAM 列信息失败: %v", err)
	}
	defer cols.Close()

	var allColumns []string
	for cols.Next() {
		var colName, dataType, isNullable string
		var maxLen interface{}
		cols.Scan(&colName, &dataType, &isNullable, &maxLen)
		allColumns = append(allColumns, colName)
		t.Logf("  %-30s %-15s nullable=%-3s maxlen=%v", colName, dataType, isNullable, maxLen)
	}

	t.Logf("\n共 %d 列: %v", len(allColumns), allColumns)

	// 查看前 3 条数据
	t.Log("\n=== B_PARAM 前 3 条数据 ===")
	dataRows, err := db.Query("SELECT TOP 3 * FROM B_PARAM")
	if err != nil {
		t.Fatalf("查询 B_PARAM 数据失败: %v", err)
	}
	defer dataRows.Close()

	dataCols, _ := dataRows.Columns()
	t.Logf("列: %v", dataCols)

	rowNum := 0
	for dataRows.Next() {
		values := make([]interface{}, len(dataCols))
		ptrs := make([]interface{}, len(dataCols))
		for i := range values {
			ptrs[i] = &values[i]
		}
		dataRows.Scan(ptrs...)
		t.Logf("\n[行%d]", rowNum+1)
		for i, v := range values {
			t.Logf("  %s = %v", dataCols[i], v)
		}
		rowNum++
	}

	// 总数
	var total int
	db.QueryRow("SELECT COUNT(*) FROM B_PARAM").Scan(&total)
	t.Logf("\nB_PARAM 总行数: %d", total)
}

// TestDiscoverParamDefinitionTables 搜索可能与参数解析定义相关的表
func TestDiscoverParamDefinitionTables(t *testing.T) {
	cfgPath := "../../../configs/config.dev.yaml"
	_, err := config.LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("加载配置失败: %v", err)
	}

	if err := InitSQLServer(); err != nil {
		t.Fatalf("初始化多数据源失败: %v", err)
	}
	defer Manager.CloseAll()

	var targetDS string
	for _, name := range Manager.Names() {
		if name != "primary" {
			targetDS = name
			break
		}
	}
	if targetDS == "" {
		t.Fatal("没有可用的子数据源")
	}

	db, err := Manager.Get(targetDS)
	if err != nil {
		t.Fatalf("获取数据源失败: %v", err)
	}

	// 搜索所有表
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

	t.Log("=== 所有表 ===")
	keywords := []string{
		"PARAM", "PARA", "DEFINE", "DEF", "BYTE", "BIT", "OFFSET",
		"CALIBRAT", "CONVERT", "FORMULA", "CODEC", "DECODE", "PARSE",
		"B_PKG", "PACKAGE",
	}

	for rows.Next() {
		var name string
		rows.Scan(&name)
		t.Logf("  - %s", name)
	}

	// 重新查询并搜索匹配的表
	rows2, err := db.Query(`
		SELECT TABLE_NAME
		FROM INFORMATION_SCHEMA.TABLES
		WHERE TABLE_TYPE = 'BASE TABLE'
		ORDER BY TABLE_NAME
	`)
	if err != nil {
		t.Fatalf("查询表列表失败: %v", err)
	}
	defer rows2.Close()

	t.Log("\n=== 与参数解析相关的表 ===")
	for rows2.Next() {
		var name string
		rows2.Scan(&name)
		upper := name
		for _, kw := range keywords {
			if contains(upper, kw) {
				var count int
				db.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM [%s]", name)).Scan(&count)
				t.Logf("  *** [%s] %s (行数: %d)", kw, name, count)
				break
			}
		}
	}
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// TestExploreJAPackageParams 查看 JA 包的参数定义和算法表
func TestExploreJAPackageParams(t *testing.T) {
	cfgPath := "../../../configs/config.dev.yaml"
	_, err := config.LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("加载配置失败: %v", err)
	}

	if err := InitSQLServer(); err != nil {
		t.Fatalf("初始化多数据源失败: %v", err)
	}
	defer Manager.CloseAll()

	var targetDS string
	for _, name := range Manager.Names() {
		if name != "primary" {
			targetDS = name
			break
		}
	}

	db, err := Manager.Get(targetDS)
	if err != nil {
		t.Fatalf("获取数据源失败: %v", err)
	}

	// 1. 查看 JA 包的参数（PARA_CODE 以 JA 开头的参数）
	t.Log("=== JA 包参数定义 ===")
	rows, err := db.Query(`
		SELECT TOP 10 PARA_CODE, PARA_NAME, PARA_VALUE_TYPE, RAW_VALUE_TYPE, PARA_MODE,
		       PARA_LEN, OFFSET_1, OFFSET_2, OFFSET_3, OFFSET_4,
		       PARA_MASK, PROC_ID, PROC_DESC, VALUE_DESC, PARA_UNIT,
		       MIN_VALUE, MAX_VALUE
		FROM B_PARAM
		WHERE PARA_CODE LIKE 'JA%'
		ORDER BY PARA_CODE
	`)
	if err != nil {
		t.Fatalf("查询 JA 参数失败: %v", err)
	}
	defer rows.Close()

	cols, _ := rows.Columns()
	t.Logf("列: %v", cols)
	for rows.Next() {
		values := make([]interface{}, len(cols))
		ptrs := make([]interface{}, len(cols))
		for i := range values {
			ptrs[i] = &values[i]
		}
		rows.Scan(ptrs...)
		t.Log("---")
		for i, v := range values {
			t.Logf("  %-18s = %v", cols[i], v)
		}
	}

	// 2. 查看 PROC_ID 对应的算法表
	t.Log("\n=== 算法表探查 ===")
	// 先查找可能的算法表
	algoTables := []string{"B_ALGORITHM", "B_PROC", "B_PROCESS", "B_CONVERT", "B_CALIBRATE", "B_FORMULA"}
	for _, table := range algoTables {
		var count int
		err := db.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM INFORMATION_SCHEMA.TABLES WHERE TABLE_NAME = '%s'", table)).Scan(&count)
		if err != nil || count == 0 {
			continue
		}
		t.Logf("找到算法表: %s", table)

		// 查看表结构
		cols2, err := db.Query(fmt.Sprintf(`
			SELECT COLUMN_NAME, DATA_TYPE
			FROM INFORMATION_SCHEMA.COLUMNS
			WHERE TABLE_NAME = '%s'
			ORDER BY ORDINAL_POSITION
		`, table))
		if err != nil {
			continue
		}
		t.Logf("  %s 列:", table)
		for cols2.Next() {
			var colName, dataType string
			cols2.Scan(&colName, &dataType)
			t.Logf("    %-30s %s", colName, dataType)
		}
		cols2.Close()

		// 查看数据（特别是 PROC_ID=1906 等）
		dataRows, err := db.Query(fmt.Sprintf("SELECT TOP 5 * FROM [%s]", table))
		if err != nil {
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
			t.Logf("  [行%d]", rowNum+1)
			for i, v := range values {
				t.Logf("    %-20s = %v", dataCols[i], v)
			}
			rowNum++
		}
		dataRows.Close()
	}

	// 3. 查看 B_PKG 表（包定义）
	t.Log("\n=== B_PKG 包定义（PKG_CODE='JA'） ===")
	pkgRows, err := db.Query("SELECT * FROM B_PKG WHERE PKG_CODE = 'JA'")
	if err != nil {
		t.Logf("查询 B_PKG 失败: %v", err)
	} else {
		defer pkgRows.Close()
		pkgCols, _ := pkgRows.Columns()
		for pkgRows.Next() {
			values := make([]interface{}, len(pkgCols))
			ptrs := make([]interface{}, len(pkgCols))
			for i := range values {
				ptrs[i] = &values[i]
			}
			pkgRows.Scan(ptrs...)
			for i, v := range values {
				t.Logf("  %-18s = %v", pkgCols[i], v)
			}
		}
	}

	// 4. 查看 B_PARA_CLASS 中 ClassName='JA' 的记录
	t.Log("\n=== B_PARA_CLASS (ClassName='JA') ===")
	classRows, err := db.Query("SELECT * FROM B_PARA_CLASS WHERE CLASS_NAME = 'JA'")
	if err != nil {
		t.Logf("查询 B_PARA_CLASS 失败: %v", err)
	} else {
		defer classRows.Close()
		classCols, _ := classRows.Columns()
		for classRows.Next() {
			values := make([]interface{}, len(classCols))
			ptrs := make([]interface{}, len(classCols))
			for i := range values {
				ptrs[i] = &values[i]
			}
			classRows.Scan(ptrs...)
			for i, v := range values {
				t.Logf("  %-18s = %v", classCols[i], v)
			}
		}
	}
}

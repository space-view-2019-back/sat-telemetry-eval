package database

import (
	"fmt"
	"testing"

	"sat-telemetry-eval/backend/internal/platform/config"
)

// TestVerifyParaClassStyleGuid 验证 B_PARA_CLASS.STYLE_GUID 到底指向哪一层
// 将子库 B_PARA_CLASS.STYLE_GUID 与主库 G_STYLE / G_BATH / G_SATELLITE 交叉比对
func TestVerifyParaClassStyleGuid(t *testing.T) {
	cfgPath := "../../../configs/config.dev.yaml"
	_, err := config.LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("加载配置失败: %v", err)
	}

	if err := InitSQLServer(); err != nil {
		t.Fatalf("初始化多数据源失败: %v", err)
	}
	defer Manager.CloseAll()

	// ===== 1. 从主库拿 G_STYLE / G_BATH / G_SATELLITE 的 GUID 集合 =====
	primary, err := Manager.GetPrimary()
	if err != nil {
		t.Fatalf("获取主数据源失败: %v", err)
	}

	styleGUIDs := make(map[int64]string)   // GUID → STYLE_NAME
	bathGUIDs := make(map[int64]string)    // GUID → BATH_NAME
	satGUIDs := make(map[int64]string)     // GUID → SATELITE_NAME

	rows, err := primary.Query("SELECT STYLE_GUID, STYLE_NAME, STYLE_CODE FROM G_STYLE")
	if err != nil {
		t.Fatalf("查询 G_STYLE 失败: %v", err)
	}
	for rows.Next() {
		var guid int64
		var name, code string
		rows.Scan(&guid, &name, &code)
		styleGUIDs[guid] = fmt.Sprintf("%s(%s)", name, code)
	}
	rows.Close()
	t.Logf("G_STYLE 数量: %d", len(styleGUIDs))

	rows, err = primary.Query("SELECT BATH_GUID, BATH_NAME FROM G_BATH")
	if err != nil {
		t.Fatalf("查询 G_BATH 失败: %v", err)
	}
	for rows.Next() {
		var guid int64
		var name string
		rows.Scan(&guid, &name)
		bathGUIDs[guid] = name
	}
	rows.Close()
	t.Logf("G_BATH 数量: %d", len(bathGUIDs))

	rows, err = primary.Query("SELECT SATELITE_GUID, SATELITE_NAME FROM G_SATELITE")
	if err != nil {
		t.Fatalf("查询 G_SATELLITE 失败: %v", err)
	}
	for rows.Next() {
		var guid int64
		var name string
		rows.Scan(&guid, &name)
		satGUIDs[guid] = name
	}
	rows.Close()
	t.Logf("G_SATELLITE 数量: %d", len(satGUIDs))

	// ===== 2. 遍历每个子库，查 B_PARA_CLASS 并交叉比对 =====
	for _, dsName := range Manager.Names() {
		if dsName == "primary" {
			continue
		}

		db, err := Manager.Get(dsName)
		if err != nil {
			t.Logf("跳过数据源 %s: %v", dsName, err)
			continue
		}

		t.Logf("\n========== 子数据源: %s ==========", dsName)

		pcRows, err := db.Query(`
			SELECT PARA_CLASS_GUID, PARENT_GUID, STYLE_GUID, CLASS_NAME,
			       ISNULL(MODIFY_DESC, '') AS MODIFY_DESC
			FROM B_PARA_CLASS
			ORDER BY PARA_CLASS_GUID
		`)
		if err != nil {
			t.Logf("查询 B_PARA_CLASS 失败: %v", err)
			continue
		}

		matchStyle := 0
		matchBath := 0
		matchSat := 0
		matchNone := 0
		total := 0

		for pcRows.Next() {
			var paraClassGUID, parentGUID, styleGUID int64
			var className, modifyDesc string
			pcRows.Scan(&paraClassGUID, &parentGUID, &styleGUID, &className, &modifyDesc)
			total++

			level := "❓未匹配"
			if name, ok := styleGUIDs[styleGUID]; ok {
				level = fmt.Sprintf("🔵 G_STYLE → %s", name)
				matchStyle++
			} else if name, ok := bathGUIDs[styleGUID]; ok {
				level = fmt.Sprintf("🟡 G_BATH → %s", name)
				matchBath++
			} else if name, ok := satGUIDs[styleGUID]; ok {
				level = fmt.Sprintf("🟢 G_SATELLITE → %s", name)
				matchSat++
			} else {
				matchNone++
			}

			t.Logf("  PARA_CLASS_GUID=%-6d  CLASS_NAME=%-12s  STYLE_GUID=%-6d  PARENT_GUID=%-4d  → %s",
				paraClassGUID, className+modifyDesc, styleGUID, parentGUID, level)
		}
		pcRows.Close()

		t.Logf("\n  --- 汇总 (子库 %s) ---", dsName)
		t.Logf("  B_PARA_CLASS 总数: %d", total)
		t.Logf("  匹配 G_STYLE:     %d", matchStyle)
		t.Logf("  匹配 G_BATH:      %d", matchBath)
		t.Logf("  匹配 G_SATELLITE: %d", matchSat)
		t.Logf("  未匹配:           %d", matchNone)
	}

	// ===== 3. 额外：查 B_PKG 看看有没有 STYLE_GUID 或层级字段 =====
	t.Log("\n========== B_PKG 表结构 ==========")
	for _, dsName := range Manager.Names() {
		if dsName == "primary" {
			continue
		}
		db, err := Manager.Get(dsName)
		if err != nil {
			continue
		}
		cols, err := db.Query(`
			SELECT COLUMN_NAME, DATA_TYPE
			FROM INFORMATION_SCHEMA.COLUMNS
			WHERE TABLE_NAME = 'B_PKG'
			ORDER BY ORDINAL_POSITION
		`)
		if err != nil {
			t.Logf("查询 B_PKG 列失败: %v", err)
			continue
		}
		t.Logf("子库 %s 的 B_PKG 列:", dsName)
		for cols.Next() {
			var colName, dataType string
			cols.Scan(&colName, &dataType)
			t.Logf("  %-30s %s", colName, dataType)
		}
		cols.Close()

		// 看看 B_PKG 前 5 条数据
		dataRows, err := db.Query("SELECT TOP 5 * FROM B_PKG ORDER BY PKG_CODE")
		if err != nil {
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
			t.Log("  ---")
			for i, v := range values {
				t.Logf("    %-18s = %v", dataCols[i], v)
			}
		}
		dataRows.Close()
		break // 只看第一个子库
	}
}

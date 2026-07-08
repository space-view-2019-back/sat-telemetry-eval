package database

import (
	"fmt"
	"testing"

	_ "github.com/microsoft/go-mssqldb"
	"sat-telemetry-eval/backend/internal/platform/config"
)

// TestStep6_ParentIsSelfRef 检查 PARENT_GUID 是否是自引用
func TestStep6_ParentIsSelfRef(t *testing.T) {
	cfgPath := "../../../configs/config.dev.yaml"
	_, _ = config.LoadConfig(cfgPath)
	_ = InitSQLServer()
	defer Manager.CloseAll()

	db, _ := Manager.Get("CMCC_03")

	// 三个PARENT_GUID: 8630451176070848512, 8630451375107350528, 8630451438642667520
	parentGUIDs := []int64{8630451176070848512, 8630451375107350528, 8630451438642667520}

	t.Log("====== PARENT_GUID 是否指向 B_JUDGE 自身? ======")
	for _, pg := range parentGUIDs {
		var cnt int
		db.QueryRow(`SELECT COUNT(*) FROM B_JUDGE WHERE JUDGE_GUID = @p1`, pg).Scan(&cnt)
		t.Logf("PARENT_GUID=%d → B_JUDGE.JUDGE_GUID 匹配: %d 条", pg, cnt)
	}

	t.Log("\n====== PARENT_GUID 是否指向 B_COMMAND? ======")
	for _, pg := range parentGUIDs {
		var cnt int
		db.QueryRow(`SELECT COUNT(*) FROM B_COMMAND WHERE CMD_GUID = @p1`, pg).Scan(&cnt)
		t.Logf("PARENT_GUID=%d → B_COMMAND.CMD_GUID 匹配: %d 条", pg, cnt)
	}

	t.Log("\n====== PARENT_GUID 是否指向 B_TEST_SERIES? ======")
	for _, pg := range parentGUIDs {
		var cnt int
		db.QueryRow(`SELECT COUNT(*) FROM B_TEST_SERIES WHERE SERIES_GUID = @p1`, pg).Scan(&cnt)
		t.Logf("PARENT_GUID=%d → B_TEST_SERIES.SERIES_GUID 匹配: %d 条", pg, cnt)
	}

	t.Log("\n====== PARENT_GUID 是否指向 B_SERIES_ITEM? ======")
	for _, pg := range parentGUIDs {
		var cnt int
		db.QueryRow(`SELECT COUNT(*) FROM B_SERIES_ITEM WHERE ITEM_GUID = @p1`, pg).Scan(&cnt)
		t.Logf("PARENT_GUID=%d → B_SERIES_ITEM.ITEM_GUID 匹配: %d 条", pg, cnt)
	}

	// 在主库 HT2_GLOBAL 中查找
	t.Log("\n====== 在主库 HT2_GLOBAL 中查找 PARENT_GUID ======")
	primaryDB, _ := Manager.GetPrimary()
	for _, pg := range parentGUIDs {
		// 查 G_STYLE
		var cnt int
		primaryDB.QueryRow(`SELECT COUNT(*) FROM G_STYLE WHERE STYLE_GUID = @p1`, pg).Scan(&cnt)
		if cnt > 0 {
			var name string
			primaryDB.QueryRow(`SELECT STYLE_NAME FROM G_STYLE WHERE STYLE_GUID = @p1`, pg).Scan(&name)
			t.Logf("PARENT_GUID=%d → G_STYLE.STYLE_GUID: %s", pg, name)
		}
	}
}

// TestStep7_BatchSatelliteHierarchy 探索卫星/批次/分系统层级
func TestStep7_BatchSatelliteHierarchy(t *testing.T) {
	cfgPath := "../../../configs/config.dev.yaml"
	_, _ = config.LoadConfig(cfgPath)
	_ = InitSQLServer()
	defer Manager.CloseAll()

	db, _ := Manager.Get("CMCC_03")

	// B_COMMAND 有 SYSTEM_GUID, 查 B_SYS_CLASS
	t.Log("====== B_SYS_CLASS 表（分系统分类） ======")
	r, _ := db.Query(`SELECT * FROM B_SYS_CLASS`)
	cols, _ := r.Columns()
	t.Logf("列: %v", cols)
	for r.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals { ptrs[i] = &vals[i] }
		r.Scan(ptrs...)
		s := ""
		for i, v := range vals { s += fmt.Sprintf("%s=%v; ", cols[i], v) }
		t.Logf("%s", s)
	}
	r.Close()

	// B_COMMAND 中 SYSTEM_GUID 分布
	t.Log("\n====== B_COMMAND 中 SYSTEM_GUID 分布 ======")
	r2, _ := db.Query(`SELECT SYSTEM_GUID, COUNT(*) FROM B_COMMAND GROUP BY SYSTEM_GUID ORDER BY SYSTEM_GUID`)
	for r2.Next() {
		var sg, cnt int64
		r2.Scan(&sg, &cnt)
		t.Logf("SYSTEM_GUID=%d → %d 条", sg, cnt)
	}
	r2.Close()

	// B_FLOW 表有 SATELLITE_GUID
	t.Log("\n====== B_FLOW 表结构 ======")
	r3, _ := db.Query(`SELECT TOP 3 * FROM B_FLOW`)
	cols3, _ := r3.Columns()
	t.Logf("列: %v", cols3)
	for r3.Next() {
		vals := make([]any, len(cols3))
		ptrs := make([]any, len(cols3))
		for i := range vals { ptrs[i] = &vals[i] }
		r3.Scan(ptrs...)
		s := ""
		for i, v := range vals { s += fmt.Sprintf("%s=%v; ", cols3[i], v) }
		t.Logf("%s", s)
	}
	r3.Close()

	// 查看 B_TEST_CMD 表，它可能有批次信息
	t.Log("\n====== B_TEST_CMD 表结构及数据 ======")
	r4, _ := db.Query(`SELECT TOP 3 * FROM B_TEST_CMD`)
	cols4, _ := r4.Columns()
	t.Logf("列: %v", cols4)
	for r4.Next() {
		vals := make([]any, len(cols4))
		ptrs := make([]any, len(cols4))
		for i := range vals { ptrs[i] = &vals[i] }
		r4.Scan(ptrs...)
		s := ""
		for i, v := range vals { s += fmt.Sprintf("%s=%v; ", cols4[i], v) }
		t.Logf("%s", s)
	}
	r4.Close()

	// 查看 B_SERIES_CATALOG 和 B_TEST_SERIES 的层级关系
	t.Log("\n====== B_SERIES_CATALOG (序列目录) ======")
	r5, _ := db.Query(`SELECT * FROM B_SERIES_CATALOG`)
	cols5, _ := r5.Columns()
	t.Logf("共 %d 列", len(cols5))
	for r5.Next() {
		vals := make([]any, len(cols5))
		ptrs := make([]any, len(cols5))
		for i := range vals { ptrs[i] = &vals[i] }
		r5.Scan(ptrs...)
		s := ""
		for i, v := range vals { s += fmt.Sprintf("%s=%v; ", cols5[i], v) }
		t.Logf("%s", s)
	}
	r5.Close()

	// B_TEST_SERIES 的 PARENT_GUID 分布
	t.Log("\n====== B_TEST_SERIES 的 PARENT_GUID 分布 ======")
	r6, _ := db.Query(`SELECT PARENT_GUID, COUNT(*) FROM B_TEST_SERIES GROUP BY PARENT_GUID ORDER BY PARENT_GUID`)
	for r6.Next() {
		var pg, cnt int64
		r6.Scan(&pg, &cnt)
		t.Logf("PARENT_GUID=%d → %d 条", pg, cnt)
	}
	r6.Close()

	// 关键：B_JUDGE 的 PARENT_GUID 是否对应 B_TEST_SERIES.SERIES_GUID?
	judgeParents := []int64{8630451176070848512, 8630451375107350528, 8630451438642667520}
	t.Log("\n====== B_JUDGE.PARENT_GUID 对应 B_TEST_SERIES.SERIES_GUID? ======")
	for _, pg := range judgeParents {
		var cnt int
		db.QueryRow(`SELECT COUNT(*) FROM B_TEST_SERIES WHERE SERIES_GUID = @p1`, pg).Scan(&cnt)
		if cnt > 0 {
			r, _ := db.Query(`SELECT * FROM B_TEST_SERIES WHERE SERIES_GUID = @p1`, pg)
			cols, _ := r.Columns()
			for r.Next() {
				vals := make([]any, len(cols))
				ptrs := make([]any, len(cols))
				for i := range vals { ptrs[i] = &vals[i] }
				r.Scan(ptrs...)
				s := ""
				for i, v := range vals { s += fmt.Sprintf("%s=%v; ", cols[i], v) }
				t.Logf("PARENT_GUID=%d → B_TEST_SERIES: %s", pg, s)
			}
			r.Close()
		} else {
			t.Logf("PARENT_GUID=%d → B_TEST_SERIES: 无匹配", pg)
		}
	}

	// B_QUICK_SEQUENCE 有 BATCH_ID
	t.Log("\n====== B_QUICK_SEQUENCE 表 ======")
	r7, _ := db.Query(`SELECT * FROM B_QUICK_SEQUENCE`)
	cols7, _ := r7.Columns()
	t.Logf("列: %v", cols7)
	for r7.Next() {
		vals := make([]any, len(cols7))
		ptrs := make([]any, len(cols7))
		for i := range vals { ptrs[i] = &vals[i] }
		r7.Scan(ptrs...)
		s := ""
		for i, v := range vals { s += fmt.Sprintf("%s=%v; ", cols7[i], v) }
		t.Logf("%s", s)
	}
	r7.Close()
}

// TestStep8_UnderstandParent 理解 PARENT_GUID 的真实含义
func TestStep8_UnderstandParent(t *testing.T) {
	cfgPath := "../../../configs/config.dev.yaml"
	_, _ = config.LoadConfig(cfgPath)
	_ = InitSQLServer()
	defer Manager.CloseAll()

	db, _ := Manager.Get("CMCC_03")

	// 三个PARENT_GUID对应三个B_TEST_SERIES
	// 查这些SERIES属于哪个CATALOG
	t.Log("====== 三个 B_TEST_SERIES 对应的 CATALOG ======")
	r, _ := db.Query(`
		SELECT ts.SERIES_GUID, ts.SERIES_NAME, ts.SERIES_GROUP, ts.CATALOG_GUID, sc.CATALOG_NAME
		FROM B_TEST_SERIES ts
		LEFT JOIN B_SERIES_CATALOG sc ON ts.CATALOG_GUID = sc.CATALOG_GUID
		WHERE ts.SERIES_GUID IN (8630451176070848512, 8630451375107350528, 8630451438642667520)
	`)
	cols, _ := r.Columns()
	t.Logf("列: %v", cols)
	for r.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals { ptrs[i] = &vals[i] }
		r.Scan(ptrs...)
		s := ""
		for i, v := range vals { s += fmt.Sprintf("%s=%v; ", cols[i], v) }
		t.Logf("%s", s)
	}
	r.Close()

	// 查看 B_TEST_SERIES 中所有 SERIES_NAME 和 SERIES_GROUP
	t.Log("\n====== B_TEST_SERIES 的 SERIES_NAME 和 SERIES_GROUP ======")
	r2, _ := db.Query(`SELECT SERIES_GUID, SERIES_NAME, SERIES_GROUP, CATALOG_GUID FROM B_TEST_SERIES ORDER BY SERIES_GROUP, SERIES_NAME`)
	for r2.Next() {
		var guid, group, catGUID int64
		var name string
		r2.Scan(&guid, &name, &group, &catGUID)
		t.Logf("SERIES_GUID=%d NAME=%s GROUP=%d CATALOG=%d", guid, name, group, catGUID)
	}
	r2.Close()

	// 查看 B_SERIES_CATALOG 表
	t.Log("\n====== B_SERIES_CATALOG 完整数据 ======")
	r3, _ := db.Query(`SELECT * FROM B_SERIES_CATALOG ORDER BY CATALOG_INDEX`)
	cols3, _ := r3.Columns()
	for r3.Next() {
		vals := make([]any, len(cols3))
		ptrs := make([]any, len(cols3))
		for i := range vals { ptrs[i] = &vals[i] }
		r3.Scan(ptrs...)
		s := ""
		for i, v := range vals { s += fmt.Sprintf("%s=%v; ", cols3[i], v) }
		t.Logf("%s", s)
	}
	r3.Close()

	// 用 B_TEST_SERIES 的 SERIES_NAME 做 GROUP BY 看批次
	t.Log("\n====== 按 SERIES_GROUP 和 CATALOG 分组统计 ======")
	r4, _ := db.Query(`
		SELECT sc.CATALOG_NAME, ts.SERIES_GROUP, COUNT(*) as cnt
		FROM B_TEST_SERIES ts
		JOIN B_SERIES_CATALOG sc ON ts.CATALOG_GUID = sc.CATALOG_GUID
		GROUP BY sc.CATALOG_NAME, ts.SERIES_GROUP
		ORDER BY sc.CATALOG_NAME, ts.SERIES_GROUP
	`)
	for r4.Next() {
		var catName string
		var group, cnt int64
		r4.Scan(&catName, &group, &cnt)
		t.Logf("CATALOG=%s GROUP=%d → %d 条", catName, group, cnt)
	}
	r4.Close()
}
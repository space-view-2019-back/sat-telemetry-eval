package database

import (
	"database/sql"
	"fmt"
	"strings"
	"testing"

	_ "github.com/microsoft/go-mssqldb"
	"sat-telemetry-eval/backend/internal/platform/config"
)

// TestDeepDiveJudgeTables 深入查看指令关联判读参数和常监视判读规则相关的所有表
// 只读操作
func TestDeepDiveJudgeTables(t *testing.T) {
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

	// ===== 1. B_JUDGE_CLASS 判读分类 =====
	t.Run("1_B_JUDGE_CLASS_判读分类", func(t *testing.T) {
		t.Log("\n=== B_JUDGE_CLASS (判读分类表) ===")
		showTableStructure(t, db, "B_JUDGE_CLASS")
		showTableData(t, db, "B_JUDGE_CLASS", 10)
	})

	// ===== 2. B_JUDEG_CLASS_DETAIL 判读分类明细 =====
	t.Run("2_B_JUDEG_CLASS_DETAIL_判读分类明细", func(t *testing.T) {
		t.Log("\n=== B_JUDEG_CLASS_DETAIL (判读分类明细表) ===")
		showTableStructure(t, db, "B_JUDEG_CLASS_DETAIL")
		showTableData(t, db, "B_JUDEG_CLASS_DETAIL", 10)
	})

	// ===== 3. B_JUDGE 指令关联判读 =====
	t.Run("3_B_JUDGE_指令关联判读", func(t *testing.T) {
		t.Log("\n=== B_JUDGE (指令关联判读表) ===")
		showTableStructure(t, db, "B_JUDGE")
		showTableData(t, db, "B_JUDGE", 10)
	})

	// ===== 4. B_JUDGE_ITEM 判读项/判读参数 =====
	t.Run("4_B_JUDGE_ITEM_判读参数项", func(t *testing.T) {
		t.Log("\n=== B_JUDGE_ITEM (判读参数项表) ===")
		showTableStructure(t, db, "B_JUDGE_ITEM")
		showTableData(t, db, "B_JUDGE_ITEM", 10)
	})

	// ===== 5. B_USU_JUDGE 常监视判读 =====
	t.Run("5_B_USU_JUDGE_常监视判读", func(t *testing.T) {
		t.Log("\n=== B_USU_JUDGE (常监视判读表 - USU=Usual) ===")
		showTableStructure(t, db, "B_USU_JUDGE")
		showTableData(t, db, "B_USU_JUDGE", 10)
	})

	// ===== 6. B_NOCMD_JUDGE 无指令判读（常监视另一种） =====
	t.Run("6_B_NOCMD_JUDGE_无指令判读", func(t *testing.T) {
		t.Log("\n=== B_NOCMD_JUDGE (无指令判读表 - 常监视相关) ===")
		showTableStructure(t, db, "B_NOCMD_JUDGE")
		showTableData(t, db, "B_NOCMD_JUDGE", 10)
	})

	// ===== 7. 关联关系探查 =====
	t.Run("7_关联关系探查", func(t *testing.T) {
		t.Log("\n=== 关联关系探查 ===")

		// 查看 B_JUDGE 和 B_COMMAND 的关联（通过 CMD_GUID）
		t.Log("\n--- B_JUDGE 与 B_COMMAND 的关联 ---")
		rows, err := db.Query(`
			SELECT TOP 5 j.JUDGE_GUID, j.JUDGE_CODE, j.CMD_GUID, c.CMD_CODE, c.CMD_NAME
			FROM B_JUDGE j
			INNER JOIN B_COMMAND c ON j.CMD_GUID = c.CMD_GUID
		`)
		if err != nil {
			t.Logf("关联查询失败: %v", err)
		} else {
			defer rows.Close()
			for rows.Next() {
				var judgeGUID, cmdGUID int64
				var judgeCode, cmdCode, cmdName string
				rows.Scan(&judgeGUID, &judgeCode, &cmdGUID, &cmdCode, &cmdName)
				t.Logf("  JUDGE[%s](GUID=%d) → CMD[%s](GUID=%d) 名称=%s",
					judgeCode, judgeGUID, cmdCode, cmdGUID, cmdName)
			}
		}

		// 查看 B_JUDGE_ITEM 和 B_JUDGE 的关联（通过 JUDGE_GUID）
		t.Log("\n--- B_JUDGE_ITEM 与 B_JUDGE 的关联 ---")
		rows2, err := db.Query(`
			SELECT TOP 10 ji.JUDGE_ITEM_GUID, ji.JUDGE_GUID, ji.PARA_CODE, ji.JUDGE_TYPE,
			       ji.ALGORITHM_CODE, ji.EXPRESSION, ji.JUDGE_DESC
			FROM B_JUDGE_ITEM ji
		`)
		if err != nil {
			t.Logf("查询 B_JUDGE_ITEM 失败: %v", err)
		} else {
			defer rows2.Close()
			for rows2.Next() {
				var itemGUID, judgeGUID int64
				var paraCode string
				var judgeType sql.NullInt64
				var algCode, expression, judgeDesc sql.NullString
				rows2.Scan(&itemGUID, &judgeGUID, &paraCode, &judgeType, &algCode, &expression, &judgeDesc)
				t.Logf("  ITEM(GUID=%d) JUDGE_GUID=%d PARA=%s type=%v alg=%s expr=%s desc=%s",
					itemGUID, judgeGUID, paraCode, judgeType, nullStr2(algCode), nullStr2(expression), nullStr2(judgeDesc))
			}
		}

		// 查看 B_JUDGE_ITEM 与 B_PARAM 的关联（通过 PARA_CODE）
		t.Log("\n--- B_JUDGE_ITEM 关联的遥测参数 (PARA_CODE) ---")
		rows3, err := db.Query(`
			SELECT TOP 5 ji.PARA_CODE, p.PARA_NAME, p.PARA_GUID
			FROM B_JUDGE_ITEM ji
			INNER JOIN B_PARAM p ON ji.PARA_CODE = p.PARA_CODE
		`)
		if err != nil {
			t.Logf("关联查询失败: %v", err)
		} else {
			defer rows3.Close()
			for rows3.Next() {
				var paraCode string
				var paraName sql.NullString
				var paraGUID int64
				rows3.Scan(&paraCode, &paraName, &paraGUID)
				t.Logf("  PARA_CODE=%s → %s (GUID=%d)", paraCode, nullStr2(paraName), paraGUID)
			}
		}

		// 查看 B_USU_JUDGE 的关联
		t.Log("\n--- B_USU_JUDGE 常监视判读关联参数 ---")
		rows4, err := db.Query(`
			SELECT TOP 5 * FROM B_USU_JUDGE
		`)
		if err != nil {
			t.Logf("查询 B_USU_JUDGE 失败: %v", err)
		} else {
			defer rows4.Close()
			cols, _ := rows4.Columns()
			for rows4.Next() {
				values := make([]interface{}, len(cols))
				ptrs := make([]interface{}, len(cols))
				for i := range values {
					ptrs[i] = &values[i]
				}
				rows4.Scan(ptrs...)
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

		// 查看 B_NOCMD_JUDGE 的关联
		t.Log("\n--- B_NOCMD_JUDGE 无指令判读详情 ---")
		rows5, err := db.Query(`
			SELECT TOP 5 * FROM B_NOCMD_JUDGE
		`)
		if err != nil {
			t.Logf("查询 B_NOCMD_JUDGE 失败: %v", err)
		} else {
			defer rows5.Close()
			cols, _ := rows5.Columns()
			for rows5.Next() {
				values := make([]interface{}, len(cols))
				ptrs := make([]interface{}, len(cols))
				for i := range values {
					ptrs[i] = &values[i]
				}
				rows5.Scan(ptrs...)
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

		// 统计各表数据量
		t.Log("\n--- 各判读相关表数据量统计 ---")
		tables := []string{"B_JUDGE_CLASS", "B_JUDEG_CLASS_DETAIL", "B_JUDGE", "B_JUDGE_ITEM",
			"B_USU_JUDGE", "B_NOCMD_JUDGE", "B_COMMAND", "B_PARAM"}
		for _, table := range tables {
			var count int
			err := db.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM [%s]", table)).Scan(&count)
			if err != nil {
				t.Logf("  %s: 查询失败 (%v)", table, err)
			} else {
				t.Logf("  %s: %d 条", table, count)
			}
		}
	})

	// ===== 8. B_JUDGE_CLASS 与 B_JUDGE 的层级关系 =====
	t.Run("8_判读分类层级关系", func(t *testing.T) {
		t.Log("\n=== 判读分类层级关系 ===")

		// B_JUDGE 的 PARENT_GUID 关联到 B_JUDGE_CLASS 还是 G_BATH?
		t.Log("\n--- B_JUDGE.PARENT_GUID 关联分析 ---")
		rows, err := db.Query(`
			SELECT TOP 5 j.JUDGE_GUID, j.JUDGE_CODE, j.PARENT_GUID, j.CMD_GUID
			FROM B_JUDGE j
		`)
		if err != nil {
			t.Logf("查询失败: %v", err)
		} else {
			defer rows.Close()
			for rows.Next() {
				var jGUID, parentGUID, cmdGUID int64
				var jCode string
				rows.Scan(&jGUID, &jCode, &parentGUID, &cmdGUID)
				t.Logf("  JUDGE[%s] GUID=%d PARENT_GUID=%d CMD_GUID=%d", jCode, jGUID, parentGUID, cmdGUID)
			}
		}

		// 检查 B_JUDGE.PARENT_GUID 是否指向 G_BATH（批次）
		primaryDB, _ := Manager.GetPrimary()
		t.Log("\n--- G_BATH 批次表 (HT2_GLOBAL) ---")
		bathRows, err := primaryDB.Query(`
			SELECT TOP 5 BATH_GUID, STYLE_GUID, BATH_NAME, BATH_CODE, BATH_SERIALNUM
			FROM G_BATH
		`)
		if err != nil {
			t.Logf("查询 G_BATH 失败: %v", err)
		} else {
			defer bathRows.Close()
			for bathRows.Next() {
				var bathGUID, styleGUID int64
				var bathName, bathCode string
				var serialNum sql.NullInt64
				bathRows.Scan(&bathGUID, &styleGUID, &bathName, &bathCode, &serialNum)
				t.Logf("  BATH[%s] GUID=%d STYLE_GUID=%d serial=%v", bathName, bathGUID, styleGUID, serialNum)
			}
		}

		// B_JUDGE_CLASS 详情
		t.Log("\n--- B_JUDGE_CLASS 判读分类详情 ---")
		classRows, err := db.Query(`SELECT TOP 10 * FROM B_JUDGE_CLASS`)
		if err != nil {
			t.Logf("查询失败: %v", err)
		} else {
			defer classRows.Close()
			cols, _ := classRows.Columns()
			t.Logf("  列: %v", cols)
			for classRows.Next() {
				values := make([]interface{}, len(cols))
				ptrs := make([]interface{}, len(cols))
				for i := range values {
					ptrs[i] = &values[i]
				}
				classRows.Scan(ptrs...)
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
	})
}

// showTableStructure 显示表结构
func showTableStructure(t *testing.T, db *sql.DB, tableName string) {
	cols, err := db.Query(fmt.Sprintf(`
		SELECT COLUMN_NAME, DATA_TYPE, IS_NULLABLE, CHARACTER_MAXIMUM_LENGTH
		FROM INFORMATION_SCHEMA.COLUMNS
		WHERE TABLE_NAME = '%s'
		ORDER BY ORDINAL_POSITION
	`, tableName))
	if err != nil {
		t.Logf("查询 %s 结构失败: %v", tableName, err)
		return
	}
	defer cols.Close()

	t.Logf("[%s] 表结构:", tableName)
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
}

// showTableData 显示表数据
func showTableData(t *testing.T, db *sql.DB, tableName string, limit int) {
	var count int
	err := db.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM [%s]", tableName)).Scan(&count)
	if err != nil {
		t.Logf("查询 %s 数量失败: %v", tableName, err)
		return
	}
	t.Logf("[%s] 总记录数: %d", tableName, count)

	if count == 0 {
		t.Logf("  (空表)")
		return
	}

	dataRows, err := db.Query(fmt.Sprintf("SELECT TOP %d * FROM [%s]", limit, tableName))
	if err != nil {
		t.Logf("查询 %s 数据失败: %v", tableName, err)
		return
	}
	defer dataRows.Close()

	cols, _ := dataRows.Columns()
	t.Logf("[%s] 列: %s", tableName, strings.Join(cols, ", "))
	rowNum := 0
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
		t.Logf("  [行%d] %s", rowNum+1, row)
		rowNum++
	}
}

func nullStr2(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return "NULL"
}

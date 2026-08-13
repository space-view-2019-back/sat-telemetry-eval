package main

import (
	"fmt"
	"log"

	"sat-telemetry-eval/backend/internal/platform/config"
	"sat-telemetry-eval/backend/internal/platform/database"
)

func main() {
	_, err := config.LoadConfig("configs/config.dev.yaml")
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	if err := database.InitSQLServer(); err != nil {
		log.Fatalf("初始化SQL Server失败: %v", err)
	}
	defer database.Manager.CloseAll()

	names := database.Manager.Names()
	var targetStyle string
	for _, n := range names {
		if n != "primary" {
			targetStyle = n
			break
		}
	}
	subDB, err := database.Manager.Get(targetStyle)
	if err != nil {
		log.Fatalf("获取子库失败: %v", err)
	}

	// 各算法类型的样本（B_USU_JUDGE）
	algSamples := []struct {
		algGUID int64
		name    string
	}{
		{8154264036143202304, "区间范围(LNSRangeCheck)"},
		{8154267740036595712, "状态(LNSStateCheck)"},
		{8258218526944329728, "分层原码值连续增加或减小(LNSRawChangeCheck)"},
		{8258218820671438848, "累加值中断检测(LNSIncrementInterrupt)"},
		{8427798663292452864, "双参数算术计算判读(LNS2ParamCalRangeCheck)"},
	}

	for _, s := range algSamples {
		fmt.Printf("\n========== B_USU_JUDGE: %s (GUID=%d) 样本 ==========\n", s.name, s.algGUID)
		rows, err := subDB.Query(`SELECT TOP 3 GU_ID, JUG_CODE, JUG_DESC, VALUE01, VALUE02, VALUE03, VALUE04, VALUE05, VALUE06, VALUE07, VALUE08 FROM B_USU_JUDGE WHERE ALG_GUID = @p1`, s.algGUID)
		if err != nil {
			log.Printf("查询失败: %v", err)
			continue
		}
		for rows.Next() {
			var guid int64
			var code, desc string
			var v [8]string
			rows.Scan(&guid, &code, &desc, &v[0], &v[1], &v[2], &v[3], &v[4], &v[5], &v[6], &v[7])
			fmt.Printf("  GUID=%d CODE=%s DESC=%q V1=%q V2=%q V3=%q V4=%q V5=%q V6=%q V7=%q V8=%q\n",
				guid, code, desc, v[0], v[1], v[2], v[3], v[4], v[5], v[6], v[7])
		}
		rows.Close()
	}

	// B_NOCMD_JUDGE 各算法样本
	nocmdSamples := []struct {
		algGUID int64
		name    string
	}{
		{8258219891095568384, "多参数状态检测(LNSMultiStateCheck)"},
		{8154264036143202304, "区间范围(LNSRangeCheck)"},
		{8154267740036595712, "状态(LNSStateCheck)"},
	}

	for _, s := range nocmdSamples {
		fmt.Printf("\n========== B_NOCMD_JUDGE: %s (GUID=%d) 样本 ==========\n", s.name, s.algGUID)
		rows, err := subDB.Query(`SELECT TOP 3 GU_ID, JUG_CODE, JUG_DESC, TIME_OUT, VALUE01, VALUE02, VALUE03, VALUE04, VALUE05, VALUE06, VALUE07, VALUE08, VALUE09, VALUE10 FROM B_NOCMD_JUDGE WHERE ALG_GUID = @p1`, s.algGUID)
		if err != nil {
			log.Printf("查询失败: %v", err)
			continue
		}
		for rows.Next() {
			var guid int64
			var code, desc string
			var timeout interface{}
			var v [10]string
			rows.Scan(&guid, &code, &desc, &timeout, &v[0], &v[1], &v[2], &v[3], &v[4], &v[5], &v[6], &v[7], &v[8], &v[9])
			fmt.Printf("  GUID=%d CODE=%s DESC=%q TIMEOUT=%v V1=%q V2=%q V3=%q V4=%q V5=%q V6=%q V7=%q V8=%q V9=%q V10=%q\n",
				guid, code, desc, timeout, v[0], v[1], v[2], v[3], v[4], v[5], v[6], v[7], v[8], v[9])
		}
		rows.Close()
	}

	// 查看卫星列表（主库）
	primaryDB, _ := database.Manager.GetPrimary()
	fmt.Println("\n========== 卫星+型号列表 ==========")
	rows, err := primaryDB.Query(`
		SELECT s.SATELITE_GUID, s.SATELITE_NAME, s.SATELITE_CODE, st.STYLE_CODE, st.STYLE_NAME
		FROM G_SATELITE s
		INNER JOIN G_BATH b ON s.PARENT_GUID = b.BATH_GUID
		INNER JOIN G_STYLE st ON b.STYLE_GUID = st.STYLE_GUID
		WHERE s.SATELITE_SERIALNUM > 0
		UNION ALL
		SELECT s.SATELITE_GUID, s.SATELITE_NAME, s.SATELITE_CODE, st.STYLE_CODE, st.STYLE_NAME
		FROM G_SATELITE s
		INNER JOIN G_STYLE st ON s.PARENT_GUID = st.STYLE_GUID
		WHERE s.SATELITE_SERIALNUM > 0
	`)
	if err != nil {
		log.Printf("查询卫星列表失败: %v", err)
	} else {
		for rows.Next() {
			var guid int64
			var name, code, styleCode, styleName string
			rows.Scan(&guid, &name, &code, &styleCode, &styleName)
			fmt.Printf("  GUID=%d NAME=%q CODE=%q STYLE_CODE=%q STYLE_NAME=%q\n", guid, name, code, styleCode, styleName)
		}
		rows.Close()
	}
}

package database

import (
	"fmt"
	"strings"
	"testing"

	"sat-telemetry-eval/backend/internal/platform/config"
)

// 一次性数据探测：USU 上下限空值、NOC RuleName 超长、multi_range 真实数据格式、未支持算法
func TestProbeJudgeSyncData(t *testing.T) {
	cfgPath := "../../../configs/config.dev.yaml"
	if _, err := config.LoadConfig(cfgPath); err != nil {
		t.Fatalf("加载配置失败: %v", err)
	}
	if err := InitSQLServer(); err != nil {
		t.Fatalf("初始化多数据源失败: %v", err)
	}
	defer Manager.CloseAll()

	// 1) 找到 serialNum=2031874 的卫星 → styleCode/satGUID
	primary, err := Manager.GetPrimary()
	if err != nil {
		t.Fatalf("获取主库失败: %v", err)
	}
	var satGUID int64
	var satCode, styleCode string
	err = primary.QueryRow(`
		SELECT s.SATELITE_GUID, s.SATELITE_CODE, st.STYLE_CODE
		FROM G_SATELITE s
		LEFT JOIN G_BATH b ON s.PARENT_GUID = b.BATH_GUID
		LEFT JOIN G_STYLE st ON b.STYLE_GUID = st.STYLE_GUID
		WHERE s.SATELITE_SERIALNUM = 2031874
	`).Scan(&satGUID, &satCode, &styleCode)
	if err != nil {
		t.Fatalf("查卫星失败: %v", err)
	}
	t.Logf("satGUID=%d satCode=%s styleCode=%s", satGUID, satCode, styleCode)

	db, err := Manager.Get(styleCode)
	if err != nil {
		t.Fatalf("获取子数据源 %s 失败: %v", styleCode, err)
	}

	// 2) USU0258-0260 完整行（看 VALUE02/03 是不是真的空，还是 row 里其它字段）
	t.Log("\n=== USU0258-0260 完整行 ===")
	rows, err := db.Query(`
		SELECT JUG_CODE, ALG_GUID, JUG_DESC, VALUE01, VALUE02, VALUE03, VALUE04,
		       VALUE05, VALUE06, VALUE07, VALUE08, VALUE09, VALUE10
		FROM B_USU_JUDGE
		WHERE PARENT_GUID = @p1 AND JUG_CODE IN ('USU0258','USU0259','USU0260')
		ORDER BY JUG_CODE
	`, satGUID)
	if err != nil {
		t.Fatalf("查 USU0258-0260 失败: %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		var code, desc string
		var alg int64
		var v [10]string
		rows.Scan(&code, &alg, &desc, &v[0], &v[1], &v[2], &v[3], &v[4], &v[5], &v[6], &v[7], &v[8], &v[9])
		var nonempty []string
		for i, x := range v {
			if x != "" {
				nonempty = append(nonempty, fmt.Sprintf("V%02d=%q", i+1, x))
			}
		}
		t.Logf("  %s alg=%d desc=%q non-empty: %s", code, alg, desc, strings.Join(nonempty, " "))
	}

	// 3) NOC0106/0113 JUG_DESC 长度 + 完整 VALUE
	t.Log("\n=== NOC0106/0113 JUG_DESC 长度 + VALUE ===")
	rows2, err := db.Query(`
		SELECT JUG_CODE, ALG_GUID, JUG_DESC, LEN(JUG_DESC) AS descLen,
		       VALUE01, VALUE02, VALUE03, VALUE04, VALUE05, VALUE06, VALUE07, VALUE08
		FROM B_NOCMD_JUDGE
		WHERE PARENT_GUID = @p1 AND JUG_CODE IN ('NOC0106','NOC0113')
		ORDER BY JUG_CODE
	`, satGUID)
	if err != nil {
		t.Fatalf("查 NOC0106/0113 失败: %v", err)
	}
	defer rows2.Close()
	for rows2.Next() {
		var code, desc string
		var alg int64
		var descLen int
		var v [8]string
		rows2.Scan(&code, &alg, &desc, &descLen, &v[0], &v[1], &v[2], &v[3], &v[4], &v[5], &v[6], &v[7])
		var nonempty []string
		for i, x := range v {
			if x != "" {
				nonempty = append(nonempty, fmt.Sprintf("V%02d=%q", i+1, x))
			}
		}
		t.Logf("  %s alg=%d descLen=%d (256 截断建议保留前256) non-empty: %s", code, alg, descLen, strings.Join(nonempty, " "))
		t.Logf("    desc(head)=%q", desc[:min(80, len(desc))])
	}

	// 4) multi_range 算法（ALG_GUID=8258219891095568384）的真实数据格式
	//    任选 5 条 ALG_GUID=8258219891095568384 的记录，列所有非空 VALUE
	t.Log("\n=== multi_range 算法 (ALG_GUID=8258219891095568384) 真实数据格式（任意5条）===")
	rows3, err := db.Query(`
		SELECT TOP 5 JUG_CODE, JUG_DESC, VALUE01, VALUE02, VALUE03, VALUE04, VALUE05, VALUE06,
		       VALUE07, VALUE08, VALUE09, VALUE10, VALUE11, VALUE12, VALUE13, VALUE14
		FROM B_NOCMD_JUDGE
		WHERE PARENT_GUID = @p1 AND ALG_GUID = 8258219891095568384
		ORDER BY JUG_CODE
	`, satGUID)
	if err != nil {
		t.Fatalf("查 multi_range 数据失败: %v", err)
	}
	defer rows3.Close()
	for rows3.Next() {
		var code, desc string
		var v [14]string
		rows3.Scan(&code, &desc, &v[0], &v[1], &v[2], &v[3], &v[4], &v[5], &v[6], &v[7], &v[8], &v[9], &v[10], &v[11], &v[12], &v[13])
		var nonempty []string
		for i, x := range v {
			if x != "" {
				nonempty = append(nonempty, fmt.Sprintf("V%02d=%q", i+1, x))
			}
		}
		t.Logf("  %s  desc=%q", code, desc)
		t.Logf("    %s", strings.Join(nonempty, " "))
	}

	// 5) 未支持的两个 ALG_GUID 信息
	t.Log("\n=== 未支持的 ALG_GUID 信息 ===")
	for _, alg := range []int64{8258219746916368384, 8427798663292452864} {
		var name, fn string
		err := primary.QueryRow(
			`SELECT ALGORITHM_NAME, ISNULL(ALGORITHM_FUN, '') FROM B_ALGORITHM WHERE ALGORITHM_GUID = @p1`,
			alg,
		).Scan(&name, &fn)
		if err != nil {
			t.Logf("  ALG_GUID=%d 查不到: %v", alg, err)
			continue
		}
		// 此类算法下 B_NOCMD_JUDGE 的样例
		var sampleCode, sampleDesc string
		var sampleV [4]string
		db.QueryRow(`
			SELECT TOP 1 JUG_CODE, JUG_DESC, VALUE01, VALUE02, VALUE03, VALUE04
			FROM B_NOCMD_JUDGE
			WHERE PARENT_GUID = @p1 AND ALG_GUID = @p2
		`, satGUID, alg).Scan(&sampleCode, &sampleDesc, &sampleV[0], &sampleV[1], &sampleV[2], &sampleV[3])
		t.Logf("  ALG_GUID=%d  name=%q  fun=%q", alg, name, fn)
		t.Logf("    样例 JUG_CODE=%s desc=%q V01-V04=%v", sampleCode, sampleDesc, sampleV)
	}

	// 6) 抽样看下 B_PARAM 白名单里有什么 — 取 10 条已启用的，看 PARA_CODE 长什么样
	t.Log("\n=== B_PARAM 白名单样例 (前10条启用) ===")
	rows6, err := db.Query(`
		SELECT TOP 10 PARA_CODE, PARA_NAME, PARA_VALUE_TYPE, PARA_LEN
		FROM B_PARAM
		WHERE IS_ENABLE = 1 OR IS_ENABLE IS NULL
		ORDER BY PARA_CODE
	`)
	if err != nil {
		t.Logf("查 B_PARAM 失败: %v", err)
	} else {
		defer rows6.Close()
		for rows6.Next() {
			var code, name, vt string
			var ln interface{}
			rows6.Scan(&code, &name, &vt, &ln)
			t.Logf("  PARA_CODE=%-20s NAME=%-30s TYPE=%-5s LEN=%v", code, name, vt, ln)
		}
	}

	// 7) 验证 USU 系列实际用到的 parameterCode 是不是在 B_PARAM 里 — 抽样几条
	t.Log("\n=== USU 规则用到的 parameterCode 是否都在 B_PARAM ===")
	rows7, err := db.Query(`
		SELECT JUG_CODE, VALUE01
		FROM B_USU_JUDGE
		WHERE PARENT_GUID = @p1 AND ALG_GUID IN (8154267740036595712, 8154264036143202304, 8154265349337841664, 8258218820671438848)
		  AND JUG_CODE IN ('USU0002','USU0257','USU0258','USU0259','USU0260','USU0261')
		ORDER BY JUG_CODE
	`, satGUID)
	if err != nil {
		t.Logf("查 USU 失败: %v", err)
	} else {
		defer rows7.Close()
		for rows7.Next() {
			var code, v01 string
			rows7.Scan(&code, &v01)
			var paraName string
			primary.QueryRow(
				`SELECT TOP 1 PARA_NAME FROM B_PARAM WHERE PARA_CODE = @p1`, v01,
			).Scan(&paraName)
			hit := "不在"
			if paraName != "" {
				hit = "在白名单"
			}
			t.Logf("  %s  VALUE01=%-20s → B_PARAM.%s  %s", code, v01, hit, paraName)
		}
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
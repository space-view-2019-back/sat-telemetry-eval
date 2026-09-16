package database

import (
	"sort"
	"strings"
	"testing"

	"sat-telemetry-eval/backend/internal/platform/config"
)

// TestProbeMonitorParamCodeWhitelist
//
// 目的：核对"判读服务侧 b_param 白名单"的事实锚点。
//
// ConvertMonitorJudge 真正会处理的 5 种算法 → 它们的 VALUE01 在判读发布接口 100% 通过校验。
// → 这一组 VALUE01（去重后）就是 "判读服务侧白名单一定认可的 parameterCode 集合"。
//
// 同时把：
//   - PS_*/PI_* 当前失败的 163 条 "xx" 在源库哪里(B_PARA_CLASS.CLASS_NAME) 查到；
//   - FI_* 当前失败的 satCode=KT_4_C_PC001_WX002 在主库 B_CODEC 里有哪些帧字段；
//   - 子库 B_PARAM 里 PARA_CODE 以 KT_/FRM/FRAME_/VC_ 开头的真实参数（用于反推帧计数器）。
//
// 跑法(在 backend 目录下):
//   go test -run TestProbeMonitorParamCodeWhitelist -v ./internal/platform/database/...
func TestProbeMonitorParamCodeWhitelist(t *testing.T) {
	cfgPath := "../../../configs/config.dev.yaml"
	if _, err := config.LoadConfig(cfgPath); err != nil {
		t.Fatalf("加载配置失败: %v", err)
	}
	if err := InitSQLServer(); err != nil {
		t.Fatalf("初始化多数据源失败: %v", err)
	}
	defer Manager.CloseAll()

	// ----- 0. 找卫星 -----
	primary, err := Manager.GetPrimary()
	if err != nil {
		t.Fatalf("获取主库失败: %v", err)
	}
	var satGUID int64
	var satCode, styleCode string
	if err := primary.QueryRow(`
		SELECT s.SATELITE_GUID, s.SATELITE_CODE, st.STYLE_CODE
		FROM G_SATELITE s
		LEFT JOIN G_BATH b ON s.PARENT_GUID = b.BATH_GUID
		LEFT JOIN G_STYLE st ON b.STYLE_GUID = st.STYLE_GUID
		WHERE s.SATELITE_SERIALNUM = 2031874
	`).Scan(&satGUID, &satCode, &styleCode); err != nil {
		t.Fatalf("查卫星失败: %v", err)
	}
	t.Logf("[0] satGUID=%d satCode=%s styleCode=%s", satGUID, satCode, styleCode)

	db, err := Manager.Get(styleCode)
	if err != nil {
		t.Fatalf("获取子数据源 %s 失败: %v", styleCode, err)
	}

	// 5 个支持的 ALG_GUID（与 backend/internal/modules/judgerulesync/converter.go
	// 中 algorithmOperatorMap 的 5 条同步；为避免循环引用，此处 inline）
	const supportedALGs = `(
		8154264036143202304,  -- LNSRangeCheck   → in_range
		8154267740036595712,  -- LNSStateCheck   → in_values
		8154265349337841664,  -- LNSModeAddInterrupt → mod_add
		8258218526944329728,  -- LNSRawChangeCheck   → increasing
		8258218820671438848,  -- LNSIncrementInterrupt → mod_add
		8258219891095568384   -- LNSMultiStateCheck → multi_range
	)`

	// ===== A. 已成功落地的 parameterCode：逐条明细 =====
	t.Log("\n[A] 已成功发布的判读规则 VALUE01（明细，按 ALG_GUID 排序）")
	usuRows, err := db.Query(`
		SELECT JUG_CODE, ALG_GUID, VALUE01
		FROM B_USU_JUDGE
		WHERE PARENT_GUID = @p1 AND ALG_GUID IN `+supportedALGs+`
		ORDER BY ALG_GUID, VALUE01, JUG_CODE
	`, satGUID)
	if err != nil {
		t.Logf("  查 B_USU_JUDGE 失败: %v", err)
	} else {
		defer usuRows.Close()
		n := 0
		for usuRows.Next() {
			var code, v01 string
			var alg int64
			usuRows.Scan(&code, &alg, &v01)
			t.Logf("  USU      alg=%d  code=%s  value01=%s", alg, code, v01)
			n++
		}
		t.Logf("  (USU 命中 %d 行)", n)
	}

	nocmdRows, err := db.Query(`
		SELECT JUG_CODE, ALG_GUID, VALUE01
		FROM B_NOCMD_JUDGE
		WHERE PARENT_GUID = @p1 AND ALG_GUID IN `+supportedALGs+`
		ORDER BY ALG_GUID, VALUE01, JUG_CODE
	`, satGUID)
	if err != nil {
		t.Logf("  查 B_NOCMD_JUDGE 失败: %v", err)
	} else {
		defer nocmdRows.Close()
		n := 0
		for nocmdRows.Next() {
			var code, v01 string
			var alg int64
			nocmdRows.Scan(&code, &alg, &v01)
			t.Logf("  NOC      alg=%d  code=%s  value01=%s", alg, code, v01)
			n++
		}
		t.Logf("  (NOCMD 命中 %d 行)", n)
	}

	// ===== A2. VALUE01 去重汇总：白名单锚点 =====
	t.Log("\n[A2] VALUE01 去重汇总（= 判读服务一定接受的 parameterCode 锚点）")
	dupRows, err := db.Query(`
		SELECT DISTINCT VALUE01
		FROM (
			SELECT VALUE01 FROM B_USU_JUDGE
			 WHERE PARENT_GUID = @p1 AND ALG_GUID IN `+supportedALGs+`
			UNION
			SELECT VALUE01 FROM B_NOCMD_JUDGE
			 WHERE PARENT_GUID = @p1 AND ALG_GUID IN `+supportedALGs+`
		) t
		WHERE VALUE01 IS NOT NULL AND LTRIM(RTRIM(VALUE01)) <> ''
		ORDER BY VALUE01
	`, satGUID)
	if err != nil {
		t.Logf("  去重查 VALUE01 失败: %v", err)
	} else {
		defer dupRows.Close()
		var codes []string
		for dupRows.Next() {
			var s string
			dupRows.Scan(&s)
			codes = append(codes, s)
		}
		t.Logf("  去重 parameterCode 总数: %d", len(codes))

		// 按 2 字符前缀分组打印 — 便于看 "JA"/"AD"/"Z_" 这种命名规律
		groups := map[string][]string{}
		for _, c := range codes {
			prefix := c
			if len(c) >= 2 {
				prefix = c[:2]
			} else {
				prefix = c
			}
			groups[prefix] = append(groups[prefix], c)
		}
		var keys []string
		for k := range groups {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			t.Logf("  [%s*] (n=%d) %s", k, len(groups[k]), strings.Join(groups[k], " "))
		}
	}

	// ===== B. PS_* / PI_* 失败的 163 条 xx 来源 =====
	t.Log("\n[B] 子库 B_PARA_CLASS.CLASS_NAME 全集（=PS_*/PI_* 当前失败的 163 条 xx 来源）")
	pkgRows, err := db.Query(`
		SELECT PARA_CLASS_GUID, CLASS_NAME, ISNULL(MODIFY_DESC, '')
		FROM B_PARA_CLASS
		WHERE CLASS_NAME IS NOT NULL AND LTRIM(RTRIM(CLASS_NAME)) <> ''
		ORDER BY CLASS_NAME
	`)
	if err != nil {
		t.Logf("  查 B_PARA_CLASS 失败: %v", err)
	} else {
		defer pkgRows.Close()
		n := 0
		for pkgRows.Next() {
			var guid int64
			var name, desc string
			pkgRows.Scan(&guid, &name, &desc)
			t.Logf("  CLASS_NAME=%-12s  GUID=%d  desc=%s", name, guid, desc)
			n++
		}
		t.Logf("  (B_PARA_CLASS CLASS_NAME 去重前共 %d 条)", n)
	}

	// ===== C. FI_* 帧中断字段来源（主库 B_CODEC） =====
	t.Logf("\n[C] 主库 B_CODEC（PARENT_GUID=%d）— 帧中断 FI_* 字段来源", satGUID)
	codecRows, err := primary.Query(`
		SELECT CODEC_KEY, ISNULL(CODEC_VALUE, '')
		FROM B_CODEC
		WHERE PARENT_GUID = @p1
		ORDER BY CODEC_KEY
	`, satGUID)
	if err != nil {
		t.Logf("  查 B_CODEC 失败: %v", err)
	} else {
		defer codecRows.Close()
		for codecRows.Next() {
			var k, v string
			codecRows.Scan(&k, &v)
			t.Logf("  CODEC_KEY=%-12s  CODEC_VALUE=%s", k, v)
		}
	}

	// ===== D. 子库 B_PARAM 中可能是"帧计数器"的真实参数（用于反推 FI_* 的 left.parameterCode） =====
	t.Log("\n[D] 子库 B_PARAM 中名字疑似帧计数器的参数（用于反推 FI_* 的 left.parameterCode）")
	paramRows, err := db.Query(`
		SELECT TOP 50 PARA_CODE, PARA_NAME, ISNULL(PARA_VALUE_TYPE, ''), ISNULL(PARA_UNIT, '')
		FROM B_PARAM
		WHERE (PARA_CODE LIKE 'KT[_]%' OR PARA_CODE LIKE 'FRM%' OR PARA_CODE LIKE 'FRAME[_]%'
		    OR PARA_CODE LIKE 'VC[_]%' OR PARA_NAME LIKE '%帧计数%' OR PARA_NAME LIKE '%frame%')
		  AND (IS_ENABLE = 1 OR IS_ENABLE IS NULL)
		ORDER BY PARA_CODE
	`)
	if err != nil {
		t.Logf("  查 B_PARAM 失败: %v", err)
	} else {
		defer paramRows.Close()
		n := 0
		for paramRows.Next() {
			var code, name, vt, unit string
			paramRows.Scan(&code, &name, &vt, &unit)
			t.Logf("  PARA_CODE=%-30s  NAME=%-30s  TYPE=%-5s  UNIT=%s", code, name, vt, unit)
			n++
		}
		t.Logf("  (TOP50 命中 %d 条)", n)
	}
}

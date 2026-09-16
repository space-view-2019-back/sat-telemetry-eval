package judge

import (
	"strings"
	"testing"
)

// TestBuildParamRuleWhere 验证参数判读规则 WHERE 子句构造（纯函数，无需 DB）。
// 重点覆盖 2026-08-05 新增的 paraClassGUID 过滤分支及参数占位符递增的正确性。
func TestBuildParamRuleWhere(t *testing.T) {
	t.Run("无条件返回空子句", func(t *testing.T) {
		where, args := buildParamRuleWhere(0, "", 0)
		if where != "" {
			t.Errorf("期望空 WHERE，得到 %q", where)
		}
		if len(args) != 0 {
			t.Errorf("期望 0 个参数，得到 %d", len(args))
		}
	})

	t.Run("仅 parentGUID", func(t *testing.T) {
		where, args := buildParamRuleWhere(123, "", 0)
		if !strings.Contains(where, "j.PARENT_GUID = @p1") {
			t.Errorf("缺少 parentGUID 条件: %q", where)
		}
		if len(args) != 1 || args[0] != int64(123) {
			t.Errorf("参数错误: %v", args)
		}
	})

	t.Run("仅 paraClassGUID", func(t *testing.T) {
		where, args := buildParamRuleWhere(0, "", 456)
		if !strings.Contains(where, "px.PARA_CLASS_GUID = @p1") {
			t.Errorf("缺少 paraClassGUID 条件: %q", where)
		}
		if !strings.Contains(where, "EXISTS (SELECT 1 FROM B_PARAM px") {
			t.Errorf("paraClassGUID 应使用 EXISTS B_PARAM 子查询: %q", where)
		}
		if len(args) != 1 || args[0] != int64(456) {
			t.Errorf("参数错误: %v", args)
		}
	})

	t.Run("三条件组合占位符递增", func(t *testing.T) {
		where, args := buildParamRuleWhere(123, "NS0014", 456)
		// 三个顶层条件应分别使用 @p1/@p2/@p3（EXISTS 子查询内部的 AND 不计入顶层）
		if !strings.Contains(where, "@p1") || !strings.Contains(where, "@p2") || !strings.Contains(where, "@p3") {
			t.Errorf("占位符未正确递增: %q", where)
		}
		if !strings.HasPrefix(where, "WHERE ") {
			t.Errorf("应以 WHERE 开头: %q", where)
		}
		if len(args) != 3 {
			t.Errorf("期望 3 个参数，得到 %d", len(args))
		}
		// keyword 应包裹 % 通配符
		if args[1] != "%NS0014%" {
			t.Errorf("keyword 应包裹通配符，得到 %v", args[1])
		}
	})

	t.Run("paraClassGUID=0 不产生过滤", func(t *testing.T) {
		where, _ := buildParamRuleWhere(123, "", 0)
		if strings.Contains(where, "PARA_CLASS_GUID") {
			t.Errorf("paraClassGUID=0 时不应出现参数包过滤: %q", where)
		}
	})
}

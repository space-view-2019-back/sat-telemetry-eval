package instructionsync

import (
	"strings"
	"testing"
)

// TestBuildInsGroups 校验 B_COMMAND ⋈ B_CMD_CLASS 查询结果到 insGroups 的组装规则
func TestBuildInsGroups(t *testing.T) {
	rows := []CommandRow{
		{GroupCode: "A", GroupName: "测控A机", CmdCode: "A0001", CmdName: "星载机A开B关"},
		{GroupCode: "A", GroupName: "测控A机", CmdCode: "A0002", CmdName: "星载机A关B开"},
		// 组内 insCode 重复：只保留第一条
		{GroupCode: "A", GroupName: "测控A机", CmdCode: "A0002", CmdName: "重复指令"},
		{GroupCode: "H", GroupName: "加热回路指令", CmdCode: "H0001", CmdName: "加热开启"},
		// 缺少业务编码：整行跳过
		{GroupCode: "", GroupName: "空组", CmdCode: "X0001", CmdName: "空组编码"},
		{GroupCode: "K", GroupName: "直接指令", CmdCode: "", CmdName: "空指令编码"},
		// 指令名称缺失：用编码兜底（平台要求 insName 必填）
		{GroupCode: "K", GroupName: "直接指令", CmdCode: "K0001", CmdName: ""},
		// 超长名称：按字符截断到 32
		{GroupCode: "Z", GroupName: strings.Repeat("控制指令", 10), CmdCode: "Z0001", CmdName: strings.Repeat("姿态归零", 10)},
	}

	groups := buildInsGroups(rows)

	if len(groups) != 4 {
		t.Fatalf("指令组数量应为 4，实际 %d: %+v", len(groups), groups)
	}
	// 顺序按首次出现（查询已按 CMD_CLASS_NAME 排序）
	if groups[0].InsGroupCode != "A" || groups[1].InsGroupCode != "H" ||
		groups[2].InsGroupCode != "K" || groups[3].InsGroupCode != "Z" {
		t.Fatalf("指令组顺序不符合预期: %s, %s, %s, %s",
			groups[0].InsGroupCode, groups[1].InsGroupCode, groups[2].InsGroupCode, groups[3].InsGroupCode)
	}

	// A 组：去重后 2 条，名称与标签
	if len(groups[0].Instructions) != 2 {
		t.Fatalf("A 组指令数应为 2，实际 %d", len(groups[0].Instructions))
	}
	if groups[0].InsGroupName != "测控A机" || groups[0].Tags != 0 {
		t.Fatalf("A 组名称/标签不符合预期: %+v", groups[0])
	}
	if groups[0].Instructions[1].InsName != "星载机A关B开" {
		t.Fatalf("A 组重复 insCode 应保留首条，实际 %+v", groups[0].Instructions[1])
	}

	// K 组：名称缺失时用编码兜底
	if groups[2].Instructions[0].InsName != "K0001" {
		t.Fatalf("K 组 insName 应退回编码，实际 %q", groups[2].Instructions[0].InsName)
	}

	// Z 组：超长字段按 32 个字符截断
	if got := len([]rune(groups[3].InsGroupName)); got != maxFieldLen {
		t.Fatalf("Z 组名称应截断到 %d 个字符，实际 %d", maxFieldLen, got)
	}
	if got := len([]rune(groups[3].Instructions[0].InsName)); got != maxFieldLen {
		t.Fatalf("Z 组指令名称应截断到 %d 个字符，实际 %d", maxFieldLen, got)
	}

	// 统计口径
	if n := countInstructions(groups); n != 5 {
		t.Fatalf("指令总数应为 5，实际 %d", n)
	}
}

// TestTruncateRunes 校验中文按字符截断，不产生半个字符
func TestTruncateRunes(t *testing.T) {
	if got := truncateRunes("姿态归零", 2); got != "姿态" {
		t.Fatalf("truncateRunes 结果异常: %q", got)
	}
	if got := truncateRunes("abc", 10); got != "abc" {
		t.Fatalf("truncateRunes 不应改动短字符串: %q", got)
	}
}

// TestFilterCommandsByMount 校验批量查询结果按挂载键归组与"逐卫星单独查询"等价：
//   - 指令可能挂卫星 GUID，也可能挂批次 GUID（同批次多卫星共享，需一对多）
//   - 保持原查询顺序（子序列），不引入/丢失任何行
func TestFilterCommandsByMount(t *testing.T) {
	const (
		sat1 = int64(100)
		sat2 = int64(200)
		bath = int64(300) // sat1、sat2 共享的批次
		other = int64(400)
	)
	// 模拟一次批量查询（已按 CMD_CLASS_NAME, CMD_CODE 排序）返回的全量行
	all := []CommandRow{
		{ParentGUID: sat1, GroupCode: "A", CmdCode: "A1"},
		{ParentGUID: bath, GroupCode: "B", CmdCode: "B1"},
		{ParentGUID: sat2, GroupCode: "C", CmdCode: "C1"},
		{ParentGUID: other, GroupCode: "D", CmdCode: "D1"},
		{ParentGUID: bath, GroupCode: "E", CmdCode: "E1"},
		{ParentGUID: sat1, GroupCode: "F", CmdCode: "F1"},
	}

	// sat1 的挂载键：[sat1, bath] → 命中 A1、B1、E1、F1，顺序与全量一致，且不含 sat2/other
	got1 := filterCommandsByMount(all, []int64{sat1, bath})
	want1 := []string{"A1", "B1", "E1", "F1"}
	if codes := cmdCodes(got1); !equalStrings(codes, want1) {
		t.Fatalf("sat1 归组结果=%v, want %v", codes, want1)
	}

	// sat2 的挂载键：[sat2, bath] → 命中 C1、B1、E1：批次指令需对两颗卫星都可见（一对多）
	got2 := filterCommandsByMount(all, []int64{sat2, bath})
	want2 := []string{"B1", "C1", "E1"}
	if codes := cmdCodes(got2); !equalStrings(codes, want2) {
		t.Fatalf("sat2 归组结果=%v, want %v", codes, want2)
	}

	// 边界：无挂载键 → 空
	if got := filterCommandsByMount(all, nil); got != nil {
		t.Fatalf("空挂载键应返回 nil，实际 %+v", got)
	}
	// 边界：空结果集
	if got := filterCommandsByMount(nil, []int64{sat1}); got != nil {
		t.Fatalf("空结果集应返回 nil，实际 %+v", got)
	}
}

func cmdCodes(rows []CommandRow) []string {
	codes := make([]string, 0, len(rows))
	for _, r := range rows {
		codes = append(codes, r.CmdCode)
	}
	return codes
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

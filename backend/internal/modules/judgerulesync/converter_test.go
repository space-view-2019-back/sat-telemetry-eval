package judgerulesync

import "testing"

// 验证 multi_range 解析能识别区间 + 离散状态两种格式
func TestParseRangeSpec(t *testing.T) {
	cases := []struct {
		in            string
		wantLower     string
		wantUpper     string
		wantKind      string
		wantOk        bool
	}{
		// 数值区间
		{"-50,50", "-50", "50", "range", true},
		{"23.8,29.4", "23.8", "29.4", "range", true},
		{"0,33", "0", "33", "range", true},
		{"-0.2,0.2", "-0.2", "0.2", "range", true},
		// 离散状态
		{"0-断", "0", "0", "enum", true},
		{"1-使能", "1", "1", "enum", true},
		{"0-正常", "0", "0", "enum", true},
		{"1-待机模式", "1", "1", "enum", true},
		{"1-低档", "1", "1", "enum", true},
		{"0-禁止", "0", "0", "enum", true},
		{"1-通", "1", "1", "enum", true},
		// 异常
		{"", "", "", "", false},
		{",", "", "", "", false},
		{"abc", "", "", "", false},
		{"0", "", "", "", false},                // 纯数字不是离散状态
		{"0-", "", "", "", false},               // 状态名缺失
		{"-断", "", "", "", false},              // 无数字前缀
		{"5,abc", "", "", "", false},            // upper 不是数字
		{"abc,5", "", "", "", false},            // lower 不是数字
	}
	for _, c := range cases {
		lower, upper, kind, ok := parseRangeSpec(c.in)
		if lower != c.wantLower || upper != c.wantUpper || kind != c.wantKind || ok != c.wantOk {
			t.Errorf("parseRangeSpec(%q) = (%q,%q,%q,%v), want (%q,%q,%q,%v)",
				c.in, lower, upper, kind, ok,
				c.wantLower, c.wantUpper, c.wantKind, c.wantOk)
		}
	}
}

// 验证 JUG_DESC 超 256 字符按 rune 截断
func TestConvertMonitorJudge_TruncatesRuleName(t *testing.T) {
	longDesc := ""
	for i := 0; i < 300; i++ {
		longDesc += "中"
	}
	row := MonitorJudgeRow{
		JugCode:    "NOC9999",
		JugDesc:    longDesc,
		AlgGUID:    8154265349337841664, // mod_add
		SourceType: "nocmd",
		GUID:       12345,
		Values: [20]string{"P001", "1", "0", "10"},
	}
	req, err := ConvertMonitorJudge(row, "SAT001", nil)
	if err != nil {
		t.Fatalf("ConvertMonitorJudge err: %v", err)
	}
	runes := []rune(req.RuleName)
	if len(runes) != 256 {
		t.Errorf("RuleName len=%d (rune), want 256", len(runes))
	}
}

// ==================== 帧中断 / 包停止 构造测试 ====================

func TestComputeFrameInterruptParams(t *testing.T) {
	cases := []struct {
		name      string
		period    int
		wantStep  string
		wantLower string
		wantUpper string
		wantErr   bool
	}{
		{"标准256", 256, "1", "0", "255", false},
		{"65536", 65536, "1", "0", "65535", false},
		{"最小有效2", 2, "1", "0", "1", false},
		{"非法周期1", 1, "", "", "", true},
		{"非法周期0", 0, "", "", "", true},
		{"非法周期负数", -5, "", "", "", true},
	}
	for _, c := range cases {
		step, lower, upper, err := ComputeFrameInterruptParams(c.period)
		if (err != nil) != c.wantErr {
			t.Errorf("%s: err=%v, wantErr=%v", c.name, err, c.wantErr)
			continue
		}
		if !c.wantErr {
			if step != c.wantStep || lower != c.wantLower || upper != c.wantUpper {
				t.Errorf("%s: got (%s,%s,%s), want (%s,%s,%s)",
					c.name, step, lower, upper, c.wantStep, c.wantLower, c.wantUpper)
			}
		}
	}
}

func TestBuildFrameInterruptRule(t *testing.T) {
	req, err := BuildFrameInterruptRule("1245705", CodecInfo{SatGUID: 100, TMNumPos: 1, TMPeriod: 256})
	if err != nil {
		t.Fatalf("BuildFrameInterruptRule err: %v", err)
	}
	if req.RuleCode != "FI_1245705_FRAME_INTERRUPT" {
		t.Errorf("RuleCode=%s, want FI_1245705_FRAME_INTERRUPT", req.RuleCode)
	}
	if req.RuleName != "1245705_帧中断判定" {
		t.Errorf("RuleName=%s, want 1245705_帧中断判定", req.RuleName)
	}
	if req.SatelliteCode != "1245705" {
		t.Errorf("SatelliteCode=%s, want 1245705", req.SatelliteCode)
	}
	if req.MissingDataPolicy != "ON_ACCESS" {
		t.Errorf("MissingDataPolicy=%s, want ON_ACCESS", req.MissingDataPolicy)
	}
	// 校验 RuleTree 结构：GROUP(ALL) → CONDITION(mod_add, v01=1, v02=0, v03=255)
	if req.RuleTree == nil || req.RuleTree.Type != "GROUP" || req.RuleTree.Group == nil {
		t.Fatalf("RuleTree 顶层应为 GROUP，实际 %+v", req.RuleTree)
	}
	if req.RuleTree.Group.Connector != "ALL" {
		t.Errorf("Connector=%s, want ALL", req.RuleTree.Group.Connector)
	}
	if len(req.RuleTree.Group.Children) != 1 {
		t.Fatalf("Children len=%d, want 1", len(req.RuleTree.Group.Children))
	}
	child := req.RuleTree.Group.Children[0]
	if child.Type != "CONDITION" || child.Condition == nil {
		t.Fatalf("子节点应为 CONDITION，实际 %+v", child)
	}
	if child.Condition.Left.ParameterCode != "1245705" {
		t.Errorf("parameterCode=%s, want 1245705（卫星 code）", child.Condition.Left.ParameterCode)
	}
	if child.Condition.Operator != "mod_add" {
		t.Errorf("operator=%s, want mod_add", child.Condition.Operator)
	}
	if got := child.Condition.Params; got["v01"] != "1" || got["v02"] != "0" || got["v03"] != "255" {
		t.Errorf("params=%v, want {v01:1, v02:0, v03:255}", got)
	}
}

func TestBuildFrameInterruptRule_InvalidPeriod(t *testing.T) {
	_, err := BuildFrameInterruptRule("SAT001", CodecInfo{TMPeriod: 0})
	if err == nil {
		t.Fatalf("TMPeriod=0 应返回错误，实际为 nil")
	}
}

func TestBuildPacketStopRule(t *testing.T) {
	req, err := BuildPacketStopRule(ParaClassRow{
		ParaClassGUID: 42,
		ClassName:     "AD",
		ModifyDesc:    "模拟量遥测包",
	})
	if err != nil {
		t.Fatalf("BuildPacketStopRule err: %v", err)
	}
	if req.RuleCode != "PS_AD_PACKET_STOP" {
		t.Errorf("RuleCode=%s, want PS_AD_PACKET_STOP", req.RuleCode)
	}
	if req.RuleName != "AD_包停止判定" {
		t.Errorf("RuleName=%s, want AD_包停止判定", req.RuleName)
	}
	if req.SatelliteCode != "" {
		t.Errorf("SatelliteCode=%s, want 空（包停止规则不绑卫星）", req.SatelliteCode)
	}
	if req.RuleTree == nil || req.RuleTree.Type != "GROUP" {
		t.Fatalf("RuleTree 顶层应为 GROUP")
	}
	if len(req.RuleTree.Group.Children) != 1 {
		t.Fatalf("Children len=%d, want 1", len(req.RuleTree.Group.Children))
	}
	child := req.RuleTree.Group.Children[0]
	if child.Type != "CONDITION" || child.Condition == nil {
		t.Fatalf("子节点应为 CONDITION")
	}
	if child.Condition.Left.ParameterCode != "AD" {
		t.Errorf("parameterCode=%s, want AD（包的 CLASS_NAME）", child.Condition.Left.ParameterCode)
	}
	if child.Condition.Operator != "skip_update" {
		t.Errorf("operator=%s, want skip_update", child.Condition.Operator)
	}
	// skip_update 不接受任何 params，断言不携带 v01/v02/v03
	if len(child.Condition.Params) != 0 {
		t.Errorf("skip_update 不应携带 params，实际 %v", child.Condition.Params)
	}
}

func TestBuildPacketStopRule_EmptyClassName(t *testing.T) {
	_, err := BuildPacketStopRule(ParaClassRow{ParaClassGUID: 99, ClassName: "   "})
	if err == nil {
		t.Fatalf("空白 CLASS_NAME 应返回错误")
	}
}

// ==================== 包中断 构造测试 ====================

func TestBuildPacketInterruptRule(t *testing.T) {
	req, err := BuildPacketInterruptRule(ParaClassRow{
		ParaClassGUID: 42,
		ClassName:     "AD",
		ModifyDesc:    "模拟量遥测包",
	})
	if err != nil {
		t.Fatalf("BuildPacketInterruptRule err: %v", err)
	}
	if req.RuleCode != "PI_AD_PACKET_INTERRUPT" {
		t.Errorf("RuleCode=%s, want PI_AD_PACKET_INTERRUPT", req.RuleCode)
	}
	if req.RuleName != "AD_包中断判定" {
		t.Errorf("RuleName=%s, want AD_包中断判定", req.RuleName)
	}
	if req.SatelliteCode != "" {
		t.Errorf("SatelliteCode=%s, want 空（包中断规则不绑卫星）", req.SatelliteCode)
	}
	if req.RuleTree == nil || req.RuleTree.Type != "GROUP" {
		t.Fatalf("RuleTree 顶层应为 GROUP")
	}
	if len(req.RuleTree.Group.Children) != 1 {
		t.Fatalf("Children len=%d, want 1", len(req.RuleTree.Group.Children))
	}
	child := req.RuleTree.Group.Children[0]
	if child.Type != "CONDITION" || child.Condition == nil {
		t.Fatalf("子节点应为 CONDITION")
	}
	if child.Condition.Left.ParameterCode != "AD" {
		t.Errorf("parameterCode=%s, want AD（包的 CLASS_NAME）", child.Condition.Left.ParameterCode)
	}
	if child.Condition.Operator != "mod_add" {
		t.Errorf("operator=%s, want mod_add", child.Condition.Operator)
	}
	// 硬编码三参数：步长 1 / 下限 0 / 上限 255
	if got := child.Condition.Params; got["v01"] != "1" || got["v02"] != "0" || got["v03"] != "255" {
		t.Errorf("params=%v, want {v01:1, v02:0, v03:255}", got)
	}
}

func TestBuildPacketInterruptRule_EmptyClassName(t *testing.T) {
	_, err := BuildPacketInterruptRule(ParaClassRow{ParaClassGUID: 99, ClassName: "   "})
	if err == nil {
		t.Fatalf("空白 CLASS_NAME 应返回错误")
	}
}
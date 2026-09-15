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
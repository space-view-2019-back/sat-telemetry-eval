package dailyreport

import (
	"log"
	"os"
	"testing"

	"sat-telemetry-eval/backend/internal/modules/judge"
	"sat-telemetry-eval/backend/internal/modules/ruleengine"
	platformlog "sat-telemetry-eval/backend/internal/platform/log"
)

func TestMain(m *testing.M) {
	platformlog.Logger = log.New(os.Stdout, "", 0)
	os.Exit(m.Run())
}

func TestBuildAlgorithmFunMap(t *testing.T) {
	algorithms := []judge.AlgorithmDTO{
		{AlgorithmGUID: 1, AlgorithmFun: "var result = true;"},
		{AlgorithmGUID: 2, AlgorithmFun: ""},
	}
	m := buildAlgorithmFunMap(algorithms)
	if len(m) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(m))
	}
	if m[1] != "var result = true;" {
		t.Fatalf("unexpected script: %q", m[1])
	}
}

func TestJudgeParamRules_SuccessPath(t *testing.T) {
	runner := ruleengine.NewParamJudgeRunner()
	algoMap := map[int64]string{
		100: "LNSRangeCheck",
		101: "LNSRangeCheck",
	}
	rules := []judge.ParamRuleItem{
		{ItemGUID: 1, AlgorithmGUID: 100, Values: map[string]string{
			"VALUE01": "NS001", "VALUE02": "0.5", "VALUE03": "10",
		}},
		{ItemGUID: 2, AlgorithmGUID: 101, Values: map[string]string{
			"VALUE01": "NS002", "VALUE02": "0", "VALUE03": "100",
		}},
	}
	results, passed, failed := judgeParamRules(rules, algoMap, nil, runner)
	if passed != 2 || failed != 0 || len(results) != 2 {
		t.Fatalf("passed=%d failed=%d len=%d, want 2/0/2", passed, failed, len(results))
	}
	if !results[0].Passed || !results[1].Passed {
		t.Fatal("expected all passed")
	}
}

type seriesFactsStub struct {
	series map[string][]float64
}

func (s seriesFactsStub) HasTelemetry() bool { return true }
func (s seriesFactsStub) GetEngValue(code string) (float64, bool) {
	v := s.series[code]
	if len(v) == 0 {
		return 0, false
	}
	return v[len(v)-1], true
}
func (s seriesFactsStub) GetSeries(code string) []float64 { return s.series[code] }

func TestJudgeParamRules_PeriodSeries(t *testing.T) {
	runner := ruleengine.NewParamJudgeRunner()
	runner.SetTelemetryFactsProvider(seriesFactsStub{series: map[string][]float64{
		"NS001": {1, 2, 9},
		"NS002": {10, 20, 30},
	}})
	algoMap := map[int64]string{100: "LNSRangeCheck", 101: "LNSRangeCheck"}
	rules := []judge.ParamRuleItem{
		{ItemGUID: 1, ParaCode: "NS001", AlgorithmGUID: 100, Values: map[string]string{
			"VALUE01": "NS001", "VALUE02": "0", "VALUE03": "5",
		}},
		{ItemGUID: 2, ParaCode: "NS002", AlgorithmGUID: 101, Values: map[string]string{
			"VALUE01": "NS002", "VALUE02": "0", "VALUE03": "100",
		}},
	}
	results, passed, failed := judgeParamRules(rules, algoMap, nil, runner)
	if passed != 1 || failed != 1 {
		t.Fatalf("passed=%d failed=%d, want 1/1", passed, failed)
	}
	if results[0].Passed {
		t.Fatal("NS001 has 9 out of range, should fail")
	}
	if results[0].ActualValue != "1 ~ 9" {
		t.Fatalf("actual=%q want 1 ~ 9", results[0].ActualValue)
	}
	if !results[1].Passed {
		t.Fatal("NS002 should pass")
	}
	if results[1].ActualValue != "10 ~ 30" {
		t.Fatalf("actual=%q want 10 ~ 30", results[1].ActualValue)
	}
}

func TestJudgeParamRules_FailurePaths(t *testing.T) {
	runner := ruleengine.NewParamJudgeRunner()
	algoMap := map[int64]string{
		200: "LNSStateCheck",
		201: "function {{{",
		202: "throw new Error('run');",
	}
	rules := []judge.ParamRuleItem{
		{ItemGUID: 10, AlgorithmGUID: 200, Values: map[string]string{}},
		{ItemGUID: 11, AlgorithmGUID: 201, Values: map[string]string{}},
		{ItemGUID: 12, AlgorithmGUID: 202, Values: map[string]string{}},
		{ItemGUID: 13, AlgorithmGUID: 999, Values: map[string]string{}},
	}
	results, passed, failed := judgeParamRules(rules, algoMap, nil, runner)
	if passed != 0 || failed != 4 || len(results) != 4 {
		t.Fatalf("passed=%d failed=%d len=%d, want 0/4/4", passed, failed, len(results))
	}
	for _, r := range results {
		if r.Passed {
			t.Fatalf("itemGUID=%d should fail", r.ItemGUID)
		}
		if r.Message == "" {
			t.Fatalf("itemGUID=%d missing message", r.ItemGUID)
		}
	}
}

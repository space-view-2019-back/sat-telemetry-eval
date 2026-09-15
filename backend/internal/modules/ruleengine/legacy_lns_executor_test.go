package ruleengine

import (
	"testing"
	"time"
)

func TestIsLegacyAlgorithmFun(t *testing.T) {
	if !IsLegacyAlgorithmFun("LNSRangeCheck") {
		t.Fatal("LNSRangeCheck should be legacy")
	}
	if IsLegacyAlgorithmFun("var result = true;") {
		t.Fatal("JS source should not be legacy")
	}
}

func TestLegacyLNSParamAlgorithmExecutor_ConfigValidation(t *testing.T) {
	exec := NewLegacyLNSParamAlgorithmExecutor(nil)
	values := map[string]string{
		"VALUE01": "NS001",
		"VALUE02": "0.5",
		"VALUE03": "3.0",
	}
	passed, err := exec.Execute(values, "LNSRangeCheck")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !passed {
		t.Fatal("expected config validation pass")
	}
}

func TestLegacyLNSParamAlgorithmExecutor_UnknownFun(t *testing.T) {
	exec := NewLegacyLNSParamAlgorithmExecutor(nil)
	_, err := exec.Execute(nil, "LNSUnknownAlgo")
	if err == nil {
		t.Fatal("expected error for unknown algorithm")
	}
}

func TestLegacyLNSParamAlgorithmExecutor_WithTelemetry(t *testing.T) {
	provider := &stubTelemetryProvider{values: map[string]float64{"NS001": 1.5}}
	exec := NewLegacyLNSParamAlgorithmExecutor(provider)
	values := map[string]string{
		"VALUE01": "NS001",
		"VALUE02": "0.5",
		"VALUE03": "3.0",
	}
	passed, err := exec.Execute(values, "LNSRangeCheck")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !passed {
		t.Fatal("expected in-range pass")
	}
}

func TestLegacyLNSParamAlgorithmExecutor_AllPointsInRange(t *testing.T) {
	provider := &stubTelemetryProvider{
		series: map[string][]float64{"NS001": {0.6, 1.2, 2.8}},
	}
	exec := NewLegacyLNSParamAlgorithmExecutor(provider)
	values := map[string]string{"VALUE01": "NS001", "VALUE02": "0.5", "VALUE03": "3.0"}
	passed, err := exec.Execute(values, "LNSRangeCheck")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !passed {
		t.Fatal("expected all points in range")
	}
}

func TestLegacyLNSParamAlgorithmExecutor_AnyPointOutOfRangeFails(t *testing.T) {
	provider := &stubTelemetryProvider{
		series: map[string][]float64{"NS001": {1.0, 2.0, 9.9}},
		points: map[string][]SeriesPoint{
			"NS001": {
				{Time: mustParseTime(t, "2026-08-15 10:00:00"), Value: 1.0},
				{Time: mustParseTime(t, "2026-08-15 11:00:00"), Value: 2.0},
				{Time: mustParseTime(t, "2026-08-15 12:00:00"), Value: 9.9},
			},
		},
	}
	exec := NewLegacyLNSParamAlgorithmExecutor(provider)
	values := map[string]string{"VALUE01": "NS001", "VALUE02": "0.5", "VALUE03": "3.0"}
	passed, err := exec.Execute(values, "LNSRangeCheck")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if passed {
		t.Fatal("expected fail when any point out of range")
	}
	failAt := exec.LastFailAt()
	want := mustParseTime(t, "2026-08-15 12:00:00")
	if !failAt.Equal(want) {
		t.Fatalf("LastFailAt=%v want %v", failAt, want)
	}
}

func mustParseTime(t *testing.T, s string) time.Time {
	t.Helper()
	ts, err := time.ParseInLocation("2006-01-02 15:04:05", s, time.Local)
	if err != nil {
		t.Fatal(err)
	}
	return ts
}

func TestLegacyLNSParamAlgorithmExecutor_NoSeries(t *testing.T) {
	provider := &stubTelemetryProvider{}
	exec := NewLegacyLNSParamAlgorithmExecutor(provider)
	values := map[string]string{"VALUE01": "NS001", "VALUE02": "0.5", "VALUE03": "3.0"}
	_, err := exec.Execute(values, "LNSRangeCheck")
	if err == nil {
		t.Fatal("expected error when period has no telemetry")
	}
}

func TestParseStatusExpectedValue(t *testing.T) {
	cases := []struct {
		in   string
		want float64
	}{
		{"1", 1},
		{"1-断开", 1},
		{"0：接入", 0},
		{"2:xxx", 2},
	}
	for _, c := range cases {
		got := parseStatusExpectedValue(c.in)
		f, ok := got.(float64)
		if !ok || f != c.want {
			t.Fatalf("parseStatusExpectedValue(%q)=%v (%T), want %v", c.in, got, got, c.want)
		}
	}
}

func TestLegacyLNSStateCheck_LabeledExpected(t *testing.T) {
	provider := &stubTelemetryProvider{
		series: map[string][]float64{"CP0008": {1, 1, 1}},
	}
	exec := NewLegacyLNSParamAlgorithmExecutor(provider)
	values := map[string]string{"VALUE01": "CP0008", "VALUE02": "1-断开"}
	passed, err := exec.Execute(values, "LNSStateCheck")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !passed {
		t.Fatal("expected pass: telemetry 1 matches labeled expect 1-断开")
	}
}

type stubTelemetryProvider struct {
	values map[string]float64
	series map[string][]float64
	points map[string][]SeriesPoint
}

func (s *stubTelemetryProvider) HasTelemetry() bool { return true }

func (s *stubTelemetryProvider) GetEngValue(code string) (float64, bool) {
	v, ok := s.values[code]
	return v, ok
}

func (s *stubTelemetryProvider) GetSeries(code string) []float64 {
	if s.series != nil {
		if v, ok := s.series[code]; ok {
			return v
		}
	}
	if v, ok := s.values[code]; ok {
		return []float64{v}
	}
	return nil
}

func (s *stubTelemetryProvider) GetSeriesPoints(code string) []SeriesPoint {
	if s.points != nil {
		if v, ok := s.points[code]; ok {
			return v
		}
	}
	return nil
}

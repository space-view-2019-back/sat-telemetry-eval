package dailyreport

import (
	"testing"
	"time"

	"sat-telemetry-eval/backend/internal/modules/ruleengine"
)

func TestBuildVersionRunRows_AllOccurrences(t *testing.T) {
	t1 := time.Date(2026, 8, 20, 10, 0, 0, 0, time.Local)
	t2 := time.Date(2026, 8, 21, 12, 30, 0, 0, time.Local)
	facts := &periodFactsProvider{
		points: map[string][]ruleengine.SeriesPoint{
			"XR0001": {
				{Time: t1, Value: 1.0},
				{Time: t2, Value: 2.0},
			},
		},
	}
	cfgs := []VersionItemDTO{{
		ParaCode: "XR0001",
		ParaName: "引导软件版本号",
	}}
	rows := buildVersionRunRows(cfgs, facts)
	if len(rows) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(rows))
	}
	if rows[0].ActualValue != "1" || rows[1].ActualValue != "2" {
		t.Fatalf("values=%q,%q", rows[0].ActualValue, rows[1].ActualValue)
	}
	if rows[0].EventTime != t1.Format(time.RFC3339) {
		t.Fatalf("event0=%q", rows[0].EventTime)
	}
	if rows[1].EventTime != t2.Format(time.RFC3339) {
		t.Fatalf("event1=%q", rows[1].EventTime)
	}
}

func TestBuildVersionRunRows_NoTelemetry(t *testing.T) {
	facts := &periodFactsProvider{points: map[string][]ruleengine.SeriesPoint{}}
	rows := buildVersionRunRows([]VersionItemDTO{{ParaCode: "XR0002"}}, facts)
	if len(rows) != 1 || rows[0].ActualValue != "" || rows[0].EventTime != "" {
		t.Fatalf("unexpected rows: %+v", rows)
	}
}

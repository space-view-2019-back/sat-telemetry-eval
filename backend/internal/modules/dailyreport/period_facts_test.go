package dailyreport

import (
	"testing"
	"time"
)

func TestReportWindow(t *testing.T) {
	now := time.Date(2026, 8, 14, 15, 0, 0, 0, time.Local)
	start, end := reportWindow(1, now)
	if !end.Equal(now) {
		t.Fatalf("end=%v want %v", end, now)
	}
	if want := now.Add(-24 * time.Hour); !start.Equal(want) {
		t.Fatalf("start=%v want %v", start, want)
	}
	start7, _ := reportWindow(7, now)
	if want := now.Add(-7 * 24 * time.Hour); !start7.Equal(want) {
		t.Fatalf("7d start=%v want %v", start7, want)
	}
}

func TestFormatSeriesRange(t *testing.T) {
	if got := formatSeriesRange(nil); got != "" {
		t.Fatalf("nil = %q", got)
	}
	if got := formatSeriesRange([]float64{1.5, 1.5}); got != "1.5" {
		t.Fatalf("same = %q", got)
	}
	if got := formatSeriesRange([]float64{0.5, 3, 1.2}); got != "0.5 ~ 3" {
		t.Fatalf("range = %q", got)
	}
}

func TestPeriodFactsProviderCacheFallback(t *testing.T) {
	p := newPeriodFactsProvider(nil, nil, "", time.Now().Add(-time.Hour), time.Now())
	if p.HasTelemetry() {
		t.Fatal("expected no telemetry")
	}
	if _, ok := p.GetEngValue("NS001"); ok {
		t.Fatal("expected miss")
	}
}

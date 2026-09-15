package tdengine

import (
	"strings"
	"testing"
	"time"
)

func TestIsSafeIdent(t *testing.T) {
	ok := []string{"NS0014", "cp0001", "JA_01", "393217"}
	for _, s := range ok {
		if !isSafeIdent(s) {
			t.Errorf("isSafeIdent(%q) = false, want true", s)
		}
	}
	bad := []string{"", "a b", "x;drop", "a'b"}
	for _, s := range bad {
		if isSafeIdent(s) {
			t.Errorf("isSafeIdent(%q) = true, want false", s)
		}
	}
}

func TestEscapeSQLString(t *testing.T) {
	if got := escapeSQLString("a'b"); got != "a''b" {
		t.Fatalf("escapeSQLString = %q", got)
	}
}

func TestToFloat(t *testing.T) {
	if toFloat(1.5) != 1.5 {
		t.Fatal("float64")
	}
	if toFloat("2.25") != 2.25 {
		t.Fatal("string")
	}
	if toFloat(int64(3)) != 3 {
		t.Fatal("int64")
	}
}

func TestWhereClauseUsesTimeAndParam(t *testing.T) {
	h := &History{}
	sch := &schema{
		stable:   "s_paradata",
		timeCol:  "stm_stime",
		valueCol: "stm_value",
		paramTag: "stm_paracode",
		satTag:   "stm_satid",
	}
	start := time.Date(2026, 8, 13, 0, 0, 0, 0, time.Local)
	end := time.Date(2026, 8, 14, 0, 0, 0, 0, time.Local)
	where, err := h.whereClause(sch, "CP0001", "393217", start, end)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"stm_stime >=", "stm_paracode='CP0001'", "stm_satid='393217'"} {
		if !strings.Contains(where, part) {
			t.Fatalf("where=%s missing %q", where, part)
		}
	}
}

func TestWhereClauseRejectsInjection(t *testing.T) {
	h := &History{}
	sch := &schema{timeCol: "stm_stime", valueCol: "stm_value"}
	start := time.Date(2026, 8, 13, 0, 0, 0, 0, time.Local)
	end := time.Date(2026, 8, 14, 0, 0, 0, 0, time.Local)
	_, err := h.whereClause(sch, "x'; DROP TABLE t;--", "", start, end)
	if err == nil {
		t.Fatal("expected error")
	}
}

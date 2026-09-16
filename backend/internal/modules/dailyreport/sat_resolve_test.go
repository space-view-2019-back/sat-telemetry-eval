package dailyreport

import (
	"testing"
)

func TestResolveSatIDs_FormatError(t *testing.T) {
	_, err := resolveSatIDs("", "")
	if err == nil {
		t.Fatal("expected error for empty parentGUID")
	}
	_, err = resolveSatIDs("abc", "")
	if err == nil {
		t.Fatal("expected error for non-numeric parentGUID")
	}
}

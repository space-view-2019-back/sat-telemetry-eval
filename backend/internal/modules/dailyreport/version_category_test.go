package dailyreport

import "testing"

func TestInferSoftwareCategory(t *testing.T) {
	cases := []struct {
		name string
		want string
	}{
		{"星载计算机引导软件版本号", SoftwareCategoryCPU},
		{"CPU软件版本号", SoftwareCategoryCPU},
		{"星务接口板软件版本号", SoftwareCategoryCPU},
		{"控制接口板1 FPGA软件版本号", SoftwareCategoryFPGA},
		{"星载机星务接口板FPGA", SoftwareCategoryFPGA},
		{"FPGA软件版本号", SoftwareCategoryFPGA},
		{"工作电压", ""},
		{"", ""},
		{"  ", ""},
	}
	for _, tc := range cases {
		got := InferSoftwareCategory(tc.name)
		if got != tc.want {
			t.Fatalf("InferSoftwareCategory(%q)=%q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestDefaultSoftwareName(t *testing.T) {
	if got := DefaultSoftwareName("XR0005", "引导软件版本号"); got != "引导软件版本号" {
		t.Fatalf("got %q", got)
	}
	if got := DefaultSoftwareName("XR0005", "  "); got != "XR0005" {
		t.Fatalf("got %q", got)
	}
}

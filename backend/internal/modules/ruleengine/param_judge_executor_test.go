package ruleengine

import "testing"

func TestGojaParamAlgorithmExecutor_SuccessTrue(t *testing.T) {
	exec := NewGojaParamAlgorithmExecutor()
	script := "var result = true;"
	passed, err := exec.Execute(map[string]string{"VALUE01": "10"}, script)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !passed {
		t.Fatal("expected passed=true")
	}
}

func TestGojaParamAlgorithmExecutor_SuccessFalse(t *testing.T) {
	exec := NewGojaParamAlgorithmExecutor()
	script := "var result = false;"
	passed, err := exec.Execute(map[string]string{"VALUE01": "10"}, script)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if passed {
		t.Fatal("expected passed=false")
	}
}

func TestGojaParamAlgorithmExecutor_DefaultPassWithoutResult(t *testing.T) {
	exec := NewGojaParamAlgorithmExecutor()
	script := "var x = VALUE01;"
	passed, err := exec.Execute(map[string]string{"VALUE01": "42"}, script)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !passed {
		t.Fatal("expected default pass when result unset")
	}
}

func TestGojaParamAlgorithmExecutor_CompileError(t *testing.T) {
	exec := NewGojaParamAlgorithmExecutor()
	_, err := exec.Execute(nil, "function {{{")
	if err == nil {
		t.Fatal("expected compile error")
	}
}

func TestGojaParamAlgorithmExecutor_RuntimeError(t *testing.T) {
	exec := NewGojaParamAlgorithmExecutor()
	script := "throw new Error('boom');"
	_, err := exec.Execute(nil, script)
	if err == nil {
		t.Fatal("expected runtime error")
	}
}

func TestGojaParamAlgorithmExecutor_UsesInjectedValues(t *testing.T) {
	exec := NewGojaParamAlgorithmExecutor()
	script := "var result = parseFloat(VALUE01) > 5;"
	passed, err := exec.Execute(map[string]string{"VALUE01": "10"}, script)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !passed {
		t.Fatal("expected passed=true for VALUE01=10")
	}
}

func TestParamJudgeRunner_RegisterCustomExecutor(t *testing.T) {
	runner := NewParamJudgeRunner()
	customGUID := int64(99999)
	runner.Register(customGUID, NewGojaParamAlgorithmExecutor())

	passed, err := runner.Execute(customGUID, map[string]string{}, "var result = true;")
	if err != nil || !passed {
		t.Fatalf("custom executor: passed=%v err=%v", passed, err)
	}
}

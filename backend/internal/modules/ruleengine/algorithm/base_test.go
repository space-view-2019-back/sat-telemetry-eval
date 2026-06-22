package algorithm

import (
	"testing"
)

// ==================== BaseExecutor 测试 ====================

func TestBaseExecutor_Code(t *testing.T) {
	base := NewBaseExecutor(AlgorithmCountModAdd, "test", "test desc", "test", nil)
	if base.Code() != AlgorithmCountModAdd {
		t.Errorf("期望 %s，实际 %s", AlgorithmCountModAdd, base.Code())
	}
}

func TestBaseExecutor_Definition(t *testing.T) {
	schema := map[string]interface{}{"type": "object"}
	base := NewBaseExecutor(AlgorithmCountModAdd, "计数模加", "描述", "计数类", schema)
	def := base.Definition()
	if def.Code != AlgorithmCountModAdd {
		t.Errorf("期望 %s，实际 %s", AlgorithmCountModAdd, def.Code)
	}
	if def.Name != "计数模加" {
		t.Errorf("期望 计数模加，实际 %s", def.Name)
	}
	if def.Category != "计数类" {
		t.Errorf("期望 计数类，实际 %s", def.Category)
	}
}

// ==================== 辅助函数测试 ====================

func TestGetFloat64Param(t *testing.T) {
	params := map[string]interface{}{
		"valid":   42.0,
		"int_val": 10,
		"str_val": "hello",
	}

	// 正常获取
	v, err := GetFloat64Param(params, "valid")
	if err != nil || v != 42.0 {
		t.Errorf("期望 42.0，实际 %f, err=%v", v, err)
	}

	// int类型
	v, err = GetFloat64Param(params, "int_val")
	if err != nil || v != 10.0 {
		t.Errorf("期望 10.0，实际 %f, err=%v", v, err)
	}

	// 缺少参数
	_, err = GetFloat64Param(params, "missing")
	if err == nil {
		t.Error("缺少参数应返回错误")
	}

	// 类型错误
	_, err = GetFloat64Param(params, "str_val")
	if err == nil {
		t.Error("类型错误应返回错误")
	}
}

func TestGetStringParam(t *testing.T) {
	params := map[string]interface{}{
		"name": "test",
		"num":  42.0,
	}

	v, err := GetStringParam(params, "name")
	if err != nil || v != "test" {
		t.Errorf("期望 test，实际 %s, err=%v", v, err)
	}

	_, err = GetStringParam(params, "missing")
	if err == nil {
		t.Error("缺少参数应返回错误")
	}

	_, err = GetStringParam(params, "num")
	if err == nil {
		t.Error("类型错误应返回错误")
	}
}

func TestGetInt64Param(t *testing.T) {
	params := map[string]interface{}{
		"float_val": 42.0,
		"int_val":   10,
	}

	v, err := GetInt64Param(params, "float_val")
	if err != nil || v != 42 {
		t.Errorf("期望 42，实际 %d, err=%v", v, err)
	}

	v, err = GetInt64Param(params, "int_val")
	if err != nil || v != 10 {
		t.Errorf("期望 10，实际 %d, err=%v", v, err)
	}
}

func TestGetBoolParam(t *testing.T) {
	params := map[string]interface{}{
		"flag": true,
		"num":  1.0,
	}

	v, err := GetBoolParam(params, "flag")
	if err != nil || !v {
		t.Errorf("期望 true，实际 %v, err=%v", v, err)
	}

	_, err = GetBoolParam(params, "num")
	if err == nil {
		t.Error("类型错误应返回错误")
	}
}

func TestToFloat64(t *testing.T) {
	// float64
	v, ok := ToFloat64(Value{Type: "number", Value: 42.0})
	if !ok || v != 42.0 {
		t.Errorf("期望 42.0，实际 %f, ok=%v", v, ok)
	}

	// int
	v, ok = ToFloat64(Value{Type: "number", Value: 10})
	if !ok || v != 10.0 {
		t.Errorf("期望 10.0，实际 %f, ok=%v", v, ok)
	}

	// string - 应该失败
	_, ok = ToFloat64(Value{Type: "string", Value: "hello"})
	if ok {
		t.Error("字符串类型应返回 false")
	}
}

func TestSimpleMatchResult(t *testing.T) {
	result := SimpleMatchResult("TEST_CODE", "test message")
	if !result.Matched {
		t.Error("SimpleMatchResult 应返回 Matched=true")
	}
	if result.Code != "TEST_CODE" {
		t.Errorf("期望 TEST_CODE，实际 %s", result.Code)
	}
	if result.Message != "test message" {
		t.Errorf("期望 test message，实际 %s", result.Message)
	}
}

func TestNoMatchResult(t *testing.T) {
	result := NoMatchResult("NO_MATCH", "no match")
	if result.Matched {
		t.Error("NoMatchResult 应返回 Matched=false")
	}
	if result.Code != "NO_MATCH" {
		t.Errorf("期望 NO_MATCH，实际 %s", result.Code)
	}
}

func TestGetInputValue(t *testing.T) {
	facts := &Facts{
		Inputs: map[string]Value{
			"temp": {Type: "number", Value: 42.0},
		},
	}

	v, ok := GetInputValue(facts, "temp")
	if !ok || v.Value != 42.0 {
		t.Error("应能获取到 temp 输入")
	}

	_, ok = GetInputValue(facts, "missing")
	if ok {
		t.Error("不存在的输入应返回 false")
	}
}

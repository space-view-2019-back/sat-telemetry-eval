package multiparam

import (
	"testing"

	"sat-telemetry-eval/backend/internal/modules/ruleengine/algorithm"
)

// ==================== MULTI_PARAM_RANGE_CHECK 测试 ====================

func TestRangeCheck_Execute_AllInRange(t *testing.T) {
	exec := NewRangeCheckExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmMultiParamRangeCheck,
		Parameters: map[string]interface{}{
			"params": []interface{}{
				map[string]interface{}{"input_key": "x", "min_value": 0.0, "max_value": 100.0},
				map[string]interface{}{"input_key": "y", "min_value": 0.0, "max_value": 100.0},
			},
			"logic": "and",
		},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	facts := &algorithm.Facts{
		Inputs: map[string]algorithm.Value{
			"x": {Type: "number", Value: 50.0},
			"y": {Type: "number", Value: 75.0},
		},
	}
	result := compiled.Execute(facts)
	if !result.Matched {
		t.Error("两个参数都在范围内应匹配")
	}
}

func TestRangeCheck_Execute_OneOutOfRange_And(t *testing.T) {
	exec := NewRangeCheckExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmMultiParamRangeCheck,
		Parameters: map[string]interface{}{
			"params": []interface{}{
				map[string]interface{}{"input_key": "x", "min_value": 0.0, "max_value": 100.0},
				map[string]interface{}{"input_key": "y", "min_value": 0.0, "max_value": 100.0},
			},
			"logic": "and",
		},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	facts := &algorithm.Facts{
		Inputs: map[string]algorithm.Value{
			"x": {Type: "number", Value: 50.0},
			"y": {Type: "number", Value: 150.0}, // 超出范围
		},
	}
	result := compiled.Execute(facts)
	if result.Matched {
		t.Error("AND逻辑: 一个参数超出范围不应匹配")
	}
}

func TestRangeCheck_Execute_OneInRange_Or(t *testing.T) {
	exec := NewRangeCheckExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmMultiParamRangeCheck,
		Parameters: map[string]interface{}{
			"params": []interface{}{
				map[string]interface{}{"input_key": "x", "min_value": 0.0, "max_value": 100.0},
				map[string]interface{}{"input_key": "y", "min_value": 0.0, "max_value": 100.0},
			},
			"logic": "or",
		},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	facts := &algorithm.Facts{
		Inputs: map[string]algorithm.Value{
			"x": {Type: "number", Value: 50.0},   // 在范围内
			"y": {Type: "number", Value: 150.0}, // 超出范围
		},
	}
	result := compiled.Execute(facts)
	if !result.Matched {
		t.Error("OR逻辑: 一个参数在范围内应匹配")
	}
}

// ==================== MULTI_PARAM_ARITHMETIC_EVAL 测试 ====================

func TestArithmeticEval_Add_GTE(t *testing.T) {
	exec := NewArithmeticEvalExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmMultiParamArithmeticEval,
		Parameters: map[string]interface{}{
			"param_a": "a", "param_b": "b", "operator": "add",
			"threshold": 100.0, "compare": "gte",
		},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 60 + 50 = 110 >= 100 → 匹配
	facts := &algorithm.Facts{
		Inputs: map[string]algorithm.Value{
			"a": {Type: "number", Value: 60.0},
			"b": {Type: "number", Value: 50.0},
		},
	}
	result := compiled.Execute(facts)
	if !result.Matched {
		t.Error("60+50=110 >= 100 应匹配")
	}
}

func TestArithmeticEval_Sub_LT(t *testing.T) {
	exec := NewArithmeticEvalExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmMultiParamArithmeticEval,
		Parameters: map[string]interface{}{
			"param_a": "a", "param_b": "b", "operator": "sub",
			"threshold": 10.0, "compare": "lt",
		},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 100 - 95 = 5 < 10 → 匹配
	facts := &algorithm.Facts{
		Inputs: map[string]algorithm.Value{
			"a": {Type: "number", Value: 100.0},
			"b": {Type: "number", Value: 95.0},
		},
	}
	result := compiled.Execute(facts)
	if !result.Matched {
		t.Error("100-95=5 < 10 应匹配")
	}
}

func TestArithmeticEval_Div_ByZero(t *testing.T) {
	exec := NewArithmeticEvalExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmMultiParamArithmeticEval,
		Parameters: map[string]interface{}{
			"param_a": "a", "param_b": "b", "operator": "div",
			"threshold": 0.0, "compare": "gte",
		},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	facts := &algorithm.Facts{
		Inputs: map[string]algorithm.Value{
			"a": {Type: "number", Value: 100.0},
			"b": {Type: "number", Value: 0.0},
		},
	}
	result := compiled.Execute(facts)
	if result.Code != "DIVISION_BY_ZERO" {
		t.Errorf("期望 DIVISION_BY_ZERO，实际 %s", result.Code)
	}
}

func TestArithmeticEval_Mul_Eq(t *testing.T) {
	exec := NewArithmeticEvalExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmMultiParamArithmeticEval,
		Parameters: map[string]interface{}{
			"param_a": "a", "param_b": "b", "operator": "mul",
			"threshold": 50.0, "compare": "eq",
		},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 10 * 5 = 50 == 50 → 匹配
	facts := &algorithm.Facts{
		Inputs: map[string]algorithm.Value{
			"a": {Type: "number", Value: 10.0},
			"b": {Type: "number", Value: 5.0},
		},
	}
	result := compiled.Execute(facts)
	if !result.Matched {
		t.Error("10*5=50 == 50 应匹配")
	}
}

// ==================== MULTI_PARAM_CONDITION_EVAL 测试 ====================

func TestConditionEval_AllConditionsMet(t *testing.T) {
	exec := NewConditionEvalExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmMultiParamConditionEval,
		Parameters: map[string]interface{}{
			"conditions": []interface{}{
				map[string]interface{}{"input_key": "temp", "operator": "gt", "value": 80.0},
				map[string]interface{}{"input_key": "humidity", "operator": "lt", "value": 30.0},
			},
			"logic": "and",
		},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	facts := &algorithm.Facts{
		Inputs: map[string]algorithm.Value{
			"temp":     {Type: "number", Value: 90.0},
			"humidity": {Type: "number", Value: 20.0},
		},
	}
	result := compiled.Execute(facts)
	if !result.Matched {
		t.Error("所有条件都满足应匹配")
	}
}

func TestConditionEval_OneConditionFails_And(t *testing.T) {
	exec := NewConditionEvalExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmMultiParamConditionEval,
		Parameters: map[string]interface{}{
			"conditions": []interface{}{
				map[string]interface{}{"input_key": "temp", "operator": "gt", "value": 80.0},
				map[string]interface{}{"input_key": "humidity", "operator": "lt", "value": 30.0},
			},
			"logic": "and",
		},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	facts := &algorithm.Facts{
		Inputs: map[string]algorithm.Value{
			"temp":     {Type: "number", Value: 90.0},
			"humidity": {Type: "number", Value: 50.0}, // 不满足 < 30
		},
	}
	result := compiled.Execute(facts)
	if result.Matched {
		t.Error("AND逻辑: 一个条件不满足不应匹配")
	}
}

// ==================== MULTI_PARAM_COMPARE_EVAL 测试 ====================

func TestCompareEval_GTE(t *testing.T) {
	exec := NewCompareEvalExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmMultiParamCompareEval,
		Parameters: map[string]interface{}{
			"param_a": "a", "param_b": "b", "operator": "gte",
		},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 100 >= 80 → 匹配
	facts := &algorithm.Facts{
		Inputs: map[string]algorithm.Value{
			"a": {Type: "number", Value: 100.0},
			"b": {Type: "number", Value: 80.0},
		},
	}
	result := compiled.Execute(facts)
	if !result.Matched {
		t.Error("100 >= 80 应匹配")
	}
}

func TestCompareEval_WithOffset(t *testing.T) {
	exec := NewCompareEvalExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmMultiParamCompareEval,
		Parameters: map[string]interface{}{
			"param_a": "a", "param_b": "b", "operator": "gte", "offset": 20.0,
		},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 100 >= (80 + 20) = 100 → 匹配
	facts := &algorithm.Facts{
		Inputs: map[string]algorithm.Value{
			"a": {Type: "number", Value: 100.0},
			"b": {Type: "number", Value: 80.0},
		},
	}
	result := compiled.Execute(facts)
	if !result.Matched {
		t.Error("100 >= 80+20=100 应匹配")
	}
}

func TestCompareEval_Boundary_Equal(t *testing.T) {
	exec := NewCompareEvalExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmMultiParamCompareEval,
		Parameters: map[string]interface{}{
			"param_a": "a", "param_b": "b", "operator": "eq",
		},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	facts := &algorithm.Facts{
		Inputs: map[string]algorithm.Value{
			"a": {Type: "number", Value: 42.0},
			"b": {Type: "number", Value: 42.0},
		},
	}
	result := compiled.Execute(facts)
	if !result.Matched {
		t.Error("42 == 42 应匹配")
	}
}

func TestCompareEval_Abnormal_MissingInput(t *testing.T) {
	exec := NewCompareEvalExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmMultiParamCompareEval,
		Parameters: map[string]interface{}{
			"param_a": "a", "param_b": "b", "operator": "gte",
		},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	facts := &algorithm.Facts{Inputs: map[string]algorithm.Value{}}
	result := compiled.Execute(facts)
	if result.Matched {
		t.Error("缺少输入不应匹配")
	}
}

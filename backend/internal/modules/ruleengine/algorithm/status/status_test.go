package status

import (
	"testing"

	"sat-telemetry-eval/backend/internal/modules/ruleengine/algorithm"
)

// ==================== STATUS_IN_VALUES 测试 ====================

func TestInValues_Execute_Normal(t *testing.T) {
	exec := NewInValuesExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmStatusInValues,
		Parameters:    map[string]interface{}{"input_key": "status", "values": []interface{}{"A", "B", "C"}},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	facts := &algorithm.Facts{
		Inputs: map[string]algorithm.Value{"status": {Type: "string", Value: "A"}},
	}
	result := compiled.Execute(facts)
	if !result.Matched {
		t.Error("值 A 应命中列表")
	}
}

func TestInValues_Execute_NotMatched(t *testing.T) {
	exec := NewInValuesExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmStatusInValues,
		Parameters:    map[string]interface{}{"input_key": "status", "values": []interface{}{"A", "B", "C"}},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	facts := &algorithm.Facts{
		Inputs: map[string]algorithm.Value{"status": {Type: "string", Value: "D"}},
	}
	result := compiled.Execute(facts)
	if result.Matched {
		t.Error("值 D 不应命中列表")
	}
}

func TestInValues_Execute_NumericValues(t *testing.T) {
	exec := NewInValuesExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmStatusInValues,
		Parameters:    map[string]interface{}{"input_key": "code", "values": []interface{}{1.0, 2.0, 3.0}},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	facts := &algorithm.Facts{
		Inputs: map[string]algorithm.Value{"code": {Type: "number", Value: 2.0}},
	}
	result := compiled.Execute(facts)
	if !result.Matched {
		t.Error("数值 2 应命中列表")
	}
}

func TestInValues_Execute_Abnormal(t *testing.T) {
	exec := NewInValuesExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmStatusInValues,
		Parameters:    map[string]interface{}{"input_key": "status", "values": []interface{}{"A"}},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 输入不存在
	facts := &algorithm.Facts{Inputs: map[string]algorithm.Value{}}
	result := compiled.Execute(facts)
	if result.Matched {
		t.Error("输入不存在不应匹配")
	}
}

// ==================== STATUS_NOT_IN_VALUES 测试 ====================

func TestNotInValues_Execute_Normal(t *testing.T) {
	exec := NewNotInValuesExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmStatusNotInValues,
		Parameters:    map[string]interface{}{"input_key": "status", "values": []interface{}{"ERROR", "FAIL"}},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	facts := &algorithm.Facts{
		Inputs: map[string]algorithm.Value{"status": {Type: "string", Value: "OK"}},
	}
	result := compiled.Execute(facts)
	if !result.Matched {
		t.Error("值 OK 不在排除列表，应匹配")
	}
}

func TestNotInValues_Execute_HitExclusion(t *testing.T) {
	exec := NewNotInValuesExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmStatusNotInValues,
		Parameters:    map[string]interface{}{"input_key": "status", "values": []interface{}{"ERROR", "FAIL"}},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	facts := &algorithm.Facts{
		Inputs: map[string]algorithm.Value{"status": {Type: "string", Value: "ERROR"}},
	}
	result := compiled.Execute(facts)
	if result.Matched {
		t.Error("值 ERROR 在排除列表，不应匹配")
	}
}

func TestStatus_Validate_MissingValues(t *testing.T) {
	exec := NewInValuesExecutor()
	// 空参数应校验失败
	def := algorithm.RuleDefinition{Parameters: map[string]interface{}{}}
	if err := exec.Validate(def); err == nil {
		t.Error("缺少参数应校验失败")
	}
	// 有 input_key 应校验通过
	def2 := algorithm.RuleDefinition{Parameters: map[string]interface{}{"input_key": "status"}}
	if err := exec.Validate(def2); err != nil {
		t.Errorf("有 input_key 应校验通过, got: %v", err)
	}
}

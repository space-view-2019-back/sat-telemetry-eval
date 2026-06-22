package threshold

import (
	"testing"

	"sat-telemetry-eval/backend/internal/modules/ruleengine/algorithm"
)

// ==================== THRESHOLD_GTE 测试 ====================

func TestGTE_Execute_Normal(t *testing.T) {
	exec := NewGTEExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmThresholdGTE,
		Parameters:    map[string]interface{}{"input_key": "temp", "threshold": 100.0},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	facts := &algorithm.Facts{Inputs: map[string]algorithm.Value{"temp": {Type: "number", Value: 105.0}}}
	result := compiled.Execute(facts)
	if !result.Matched {
		t.Error("105 >= 100 应匹配")
	}
}

func TestGTE_Execute_Boundary_Equal(t *testing.T) {
	exec := NewGTEExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmThresholdGTE,
		Parameters:    map[string]interface{}{"input_key": "temp", "threshold": 100.0},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	facts := &algorithm.Facts{Inputs: map[string]algorithm.Value{"temp": {Type: "number", Value: 100.0}}}
	result := compiled.Execute(facts)
	if !result.Matched {
		t.Error("边界值: 100 >= 100 应匹配")
	}
}

func TestGTE_Execute_Boundary_Below(t *testing.T) {
	exec := NewGTEExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmThresholdGTE,
		Parameters:    map[string]interface{}{"input_key": "temp", "threshold": 100.0},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	facts := &algorithm.Facts{Inputs: map[string]algorithm.Value{"temp": {Type: "number", Value: 99.9}}}
	result := compiled.Execute(facts)
	if result.Matched {
		t.Error("99.9 < 100 不应匹配")
	}
}

// ==================== THRESHOLD_LTE 测试 ====================

func TestLTE_Execute_Normal(t *testing.T) {
	exec := NewLTEExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmThresholdLTE,
		Parameters:    map[string]interface{}{"input_key": "pressure", "threshold": 50.0},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	facts := &algorithm.Facts{Inputs: map[string]algorithm.Value{"pressure": {Type: "number", Value: 45.0}}}
	result := compiled.Execute(facts)
	if !result.Matched {
		t.Error("45 <= 50 应匹配")
	}
}

func TestLTE_Execute_Boundary_Equal(t *testing.T) {
	exec := NewLTEExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmThresholdLTE,
		Parameters:    map[string]interface{}{"input_key": "pressure", "threshold": 50.0},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	facts := &algorithm.Facts{Inputs: map[string]algorithm.Value{"pressure": {Type: "number", Value: 50.0}}}
	result := compiled.Execute(facts)
	if !result.Matched {
		t.Error("边界值: 50 <= 50 应匹配")
	}
}

// ==================== THRESHOLD_IN_RANGE 测试 ====================

func TestInRange_Execute_Normal(t *testing.T) {
	exec := NewInRangeExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmThresholdInRange,
		Parameters:    map[string]interface{}{"input_key": "val", "min_value": 10.0, "max_value": 20.0},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	facts := &algorithm.Facts{Inputs: map[string]algorithm.Value{"val": {Type: "number", Value: 15.0}}}
	result := compiled.Execute(facts)
	if !result.Matched {
		t.Error("15 在 [10,20] 内应匹配")
	}
}

func TestInRange_Execute_Boundary_Min(t *testing.T) {
	exec := NewInRangeExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmThresholdInRange,
		Parameters:    map[string]interface{}{"input_key": "val", "min_value": 10.0, "max_value": 20.0},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	facts := &algorithm.Facts{Inputs: map[string]algorithm.Value{"val": {Type: "number", Value: 10.0}}}
	result := compiled.Execute(facts)
	if !result.Matched {
		t.Error("边界值: 10 在 [10,20] 内应匹配")
	}
}

func TestInRange_Execute_OutOfRange(t *testing.T) {
	exec := NewInRangeExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmThresholdInRange,
		Parameters:    map[string]interface{}{"input_key": "val", "min_value": 10.0, "max_value": 20.0},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	facts := &algorithm.Facts{Inputs: map[string]algorithm.Value{"val": {Type: "number", Value: 25.0}}}
	result := compiled.Execute(facts)
	if result.Matched {
		t.Error("25 不在 [10,20] 内不应匹配")
	}
}

func TestInRange_Execute_Exclusive(t *testing.T) {
	exec := NewInRangeExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmThresholdInRange,
		Parameters:    map[string]interface{}{"input_key": "val", "min_value": 10.0, "max_value": 20.0, "inclusive": false},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 边界值 10，不包含边界
	facts := &algorithm.Facts{Inputs: map[string]algorithm.Value{"val": {Type: "number", Value: 10.0}}}
	result := compiled.Execute(facts)
	if result.Matched {
		t.Error("排他模式: 边界值 10 不应在范围内")
	}
}

// ==================== THRESHOLD_OUT_OF_RANGE 测试 ====================

func TestOutOfRange_Execute_Normal(t *testing.T) {
	exec := NewOutOfRangeExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmThresholdOutOfRange,
		Parameters:    map[string]interface{}{"input_key": "val", "min_value": 10.0, "max_value": 20.0},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	facts := &algorithm.Facts{Inputs: map[string]algorithm.Value{"val": {Type: "number", Value: 25.0}}}
	result := compiled.Execute(facts)
	if !result.Matched {
		t.Error("25 在 [10,20] 外应匹配")
	}
}

func TestOutOfRange_Execute_Inside(t *testing.T) {
	exec := NewOutOfRangeExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmThresholdOutOfRange,
		Parameters:    map[string]interface{}{"input_key": "val", "min_value": 10.0, "max_value": 20.0},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	facts := &algorithm.Facts{Inputs: map[string]algorithm.Value{"val": {Type: "number", Value: 15.0}}}
	result := compiled.Execute(facts)
	if result.Matched {
		t.Error("15 在 [10,20] 内不应匹配")
	}
}

func TestThreshold_Abnormal_MissingInput(t *testing.T) {
	exec := NewGTEExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmThresholdGTE,
		Parameters:    map[string]interface{}{"input_key": "temp", "threshold": 100.0},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	facts := &algorithm.Facts{Inputs: map[string]algorithm.Value{}}
	result := compiled.Execute(facts)
	if result.Matched {
		t.Error("缺少输入不应匹配")
	}
}

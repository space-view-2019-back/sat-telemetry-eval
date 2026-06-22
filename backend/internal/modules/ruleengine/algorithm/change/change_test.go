package change

import (
	"testing"

	"sat-telemetry-eval/backend/internal/modules/ruleengine/algorithm"
)

// ==================== CHANGE_DELTA 测试 ====================

func TestDelta_Execute_Normal(t *testing.T) {
	exec := NewDeltaExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmChangeDelta,
		Parameters:    map[string]interface{}{"input_key": "val", "threshold": 10.0},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 变化量: 10→25, delta=15 > 10 → 匹配
	facts := &algorithm.Facts{
		Series: map[string][]algorithm.Value{
			"val": {{Type: "number", Value: 10.0}, {Type: "number", Value: 25.0}},
		},
	}
	result := compiled.Execute(facts)
	if !result.Matched {
		t.Error("期望检测到变化量超阈值")
	}
}

func TestDelta_Execute_Boundary(t *testing.T) {
	exec := NewDeltaExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmChangeDelta,
		Parameters:    map[string]interface{}{"input_key": "val", "threshold": 10.0},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 变化量: 10→20, delta=10, 不超过阈值
	facts := &algorithm.Facts{
		Series: map[string][]algorithm.Value{
			"val": {{Type: "number", Value: 10.0}, {Type: "number", Value: 20.0}},
		},
	}
	result := compiled.Execute(facts)
	if result.Matched {
		t.Error("边界值: delta=10 不应超过阈值10")
	}
}

func TestDelta_Execute_Abnormal(t *testing.T) {
	exec := NewDeltaExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmChangeDelta,
		Parameters:    map[string]interface{}{"input_key": "val", "threshold": 10.0},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 数据不足
	facts := &algorithm.Facts{
		Series: map[string][]algorithm.Value{
			"val": {{Type: "number", Value: 10.0}},
		},
	}
	result := compiled.Execute(facts)
	if result.Matched {
		t.Error("数据不足不应匹配")
	}
}

func TestDelta_Validate_MissingParam(t *testing.T) {
	exec := NewDeltaExecutor()
	// 空参数应校验失败
	def := algorithm.RuleDefinition{Parameters: map[string]interface{}{}}
	if err := exec.Validate(def); err == nil {
		t.Error("缺少参数应校验失败")
	}
	// 有 input_key 应校验通过
	def2 := algorithm.RuleDefinition{Parameters: map[string]interface{}{"input_key": "val"}}
	if err := exec.Validate(def2); err != nil {
		t.Errorf("有 input_key 应校验通过, got: %v", err)
	}
}

// ==================== CHANGE_DIGITAL_VALUE 测试 ====================

func TestDigitalValue_Execute_Normal(t *testing.T) {
	exec := NewDigitalValueExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmChangeDigitalValue,
		Parameters:    map[string]interface{}{"input_key": "switch"},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 值从 0 变为 1
	facts := &algorithm.Facts{
		Series: map[string][]algorithm.Value{
			"switch": {{Type: "number", Value: 0.0}, {Type: "number", Value: 1.0}},
		},
	}
	result := compiled.Execute(facts)
	if !result.Matched {
		t.Error("期望检测到数字量变化")
	}
}

func TestDigitalValue_Execute_NoChange(t *testing.T) {
	exec := NewDigitalValueExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmChangeDigitalValue,
		Parameters:    map[string]interface{}{"input_key": "switch"},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 值未变化
	facts := &algorithm.Facts{
		Series: map[string][]algorithm.Value{
			"switch": {{Type: "number", Value: 1.0}, {Type: "number", Value: 1.0}},
		},
	}
	result := compiled.Execute(facts)
	if result.Matched {
		t.Error("值未变化不应匹配")
	}
}

func TestDigitalValue_Execute_WithTarget(t *testing.T) {
	exec := NewDigitalValueExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmChangeDigitalValue,
		Parameters:    map[string]interface{}{"input_key": "switch", "target_value": 1.0},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 值从 0 变为 1，目标值是 1 → 匹配
	facts := &algorithm.Facts{
		Series: map[string][]algorithm.Value{
			"switch": {{Type: "number", Value: 0.0}, {Type: "number", Value: 1.0}},
		},
	}
	result := compiled.Execute(facts)
	if !result.Matched {
		t.Error("变化到目标值应匹配")
	}
}

// ==================== CHANGE_CYCLIC 测试 ====================

func TestCyclic_Execute_Normal(t *testing.T) {
	exec := NewCyclicExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmChangeCyclic,
		Parameters:    map[string]interface{}{"input_key": "val", "cycle_length": 3.0, "tolerance": 0.1},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 循环模式: 1,2,3,1,2,3
	facts := &algorithm.Facts{
		Series: map[string][]algorithm.Value{
			"val": {
				{Type: "number", Value: 1.0}, {Type: "number", Value: 2.0}, {Type: "number", Value: 3.0},
				{Type: "number", Value: 1.0}, {Type: "number", Value: 2.0}, {Type: "number", Value: 3.0},
			},
		},
	}
	result := compiled.Execute(facts)
	if !result.Matched {
		t.Error("期望检测到循环模式")
	}
}

func TestCyclic_Execute_NoCycle(t *testing.T) {
	exec := NewCyclicExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmChangeCyclic,
		Parameters:    map[string]interface{}{"input_key": "val", "cycle_length": 3.0, "tolerance": 0.1},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 非循环: 1,2,3,4,5,6
	facts := &algorithm.Facts{
		Series: map[string][]algorithm.Value{
			"val": {
				{Type: "number", Value: 1.0}, {Type: "number", Value: 2.0}, {Type: "number", Value: 3.0},
				{Type: "number", Value: 4.0}, {Type: "number", Value: 5.0}, {Type: "number", Value: 6.0},
			},
		},
	}
	result := compiled.Execute(facts)
	if result.Matched {
		t.Error("非循环模式不应匹配")
	}
}

// ==================== CHANGE_PACKET_STOP 测试 ====================

func TestPacketStop_Execute_Normal(t *testing.T) {
	exec := NewPacketStopExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmChangePacketStop,
		Parameters:    map[string]interface{}{"timestamp_key": "ts", "max_idle_ms": 5000.0},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 最后更新时间 1000，当前时间 7000，空闲 6000 > 5000 → 包停止
	facts := &algorithm.Facts{
		Series: map[string][]algorithm.Value{
			"ts": {{Type: "number", Value: 500.0}, {Type: "number", Value: 1000.0}},
		},
		Timestamp: 7000,
	}
	result := compiled.Execute(facts)
	if !result.Matched {
		t.Error("期望检测到包停止")
	}
}

func TestPacketStop_Execute_Active(t *testing.T) {
	exec := NewPacketStopExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmChangePacketStop,
		Parameters:    map[string]interface{}{"timestamp_key": "ts", "max_idle_ms": 5000.0},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 最后更新时间 1000，当前时间 3000，空闲 2000 < 5000 → 活跃
	facts := &algorithm.Facts{
		Series: map[string][]algorithm.Value{
			"ts": {{Type: "number", Value: 500.0}, {Type: "number", Value: 1000.0}},
		},
		Timestamp: 3000,
	}
	result := compiled.Execute(facts)
	if result.Matched {
		t.Error("包仍在活跃不应匹配")
	}
}

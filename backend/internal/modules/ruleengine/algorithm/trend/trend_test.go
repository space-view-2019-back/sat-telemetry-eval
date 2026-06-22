package trend

import (
	"testing"

	"sat-telemetry-eval/backend/internal/modules/ruleengine/algorithm"
)

// ==================== TREND_INCREASING 测试 ====================

func TestIncreasing_Execute_Normal(t *testing.T) {
	exec := NewIncreasingExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmTrendIncreasing,
		Parameters:    map[string]interface{}{"input_key": "val", "window_size": 4.0},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 持续递增: 1,2,3,4
	facts := &algorithm.Facts{
		Series: map[string][]algorithm.Value{
			"val": {
				{Type: "number", Value: 1.0}, {Type: "number", Value: 2.0},
				{Type: "number", Value: 3.0}, {Type: "number", Value: 4.0},
			},
		},
	}
	result := compiled.Execute(facts)
	if !result.Matched {
		t.Error("期望检测到递增趋势")
	}
}

func TestIncreasing_Execute_NotMonotonic(t *testing.T) {
	exec := NewIncreasingExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmTrendIncreasing,
		Parameters:    map[string]interface{}{"input_key": "val", "window_size": 4.0},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 非单调递增: 1,3,2,4
	facts := &algorithm.Facts{
		Series: map[string][]algorithm.Value{
			"val": {
				{Type: "number", Value: 1.0}, {Type: "number", Value: 3.0},
				{Type: "number", Value: 2.0}, {Type: "number", Value: 4.0},
			},
		},
	}
	result := compiled.Execute(facts)
	if result.Matched {
		t.Error("非单调递增不应匹配")
	}
}

func TestIncreasing_Execute_WithMinSlope(t *testing.T) {
	exec := NewIncreasingExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmTrendIncreasing,
		Parameters:    map[string]interface{}{"input_key": "val", "window_size": 3.0, "min_slope": 2.0},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 斜率: (3-1)/2 = 1.0 < 2.0 → 不满足最小斜率
	facts := &algorithm.Facts{
		Series: map[string][]algorithm.Value{
			"val": {
				{Type: "number", Value: 1.0}, {Type: "number", Value: 2.0}, {Type: "number", Value: 3.0},
			},
		},
	}
	result := compiled.Execute(facts)
	if result.Matched {
		t.Error("斜率不足不应匹配")
	}
}

// ==================== TREND_DECREASING 测试 ====================

func TestDecreasing_Execute_Normal(t *testing.T) {
	exec := NewDecreasingExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmTrendDecreasing,
		Parameters:    map[string]interface{}{"input_key": "val", "window_size": 4.0},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 持续递减: 4,3,2,1
	facts := &algorithm.Facts{
		Series: map[string][]algorithm.Value{
			"val": {
				{Type: "number", Value: 4.0}, {Type: "number", Value: 3.0},
				{Type: "number", Value: 2.0}, {Type: "number", Value: 1.0},
			},
		},
	}
	result := compiled.Execute(facts)
	if !result.Matched {
		t.Error("期望检测到递减趋势")
	}
}

func TestDecreasing_Execute_NotMonotonic(t *testing.T) {
	exec := NewDecreasingExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmTrendDecreasing,
		Parameters:    map[string]interface{}{"input_key": "val", "window_size": 4.0},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 非单调递减: 4,2,3,1
	facts := &algorithm.Facts{
		Series: map[string][]algorithm.Value{
			"val": {
				{Type: "number", Value: 4.0}, {Type: "number", Value: 2.0},
				{Type: "number", Value: 3.0}, {Type: "number", Value: 1.0},
			},
		},
	}
	result := compiled.Execute(facts)
	if result.Matched {
		t.Error("非单调递减不应匹配")
	}
}

// ==================== TREND_UNCHANGED 测试 ====================

func TestUnchanged_Execute_Normal(t *testing.T) {
	exec := NewUnchangedExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmTrendUnchanged,
		Parameters:    map[string]interface{}{"input_key": "val", "window_size": 4.0, "tolerance": 0.5},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 值保持不变: 5.0, 5.1, 5.0, 5.2
	facts := &algorithm.Facts{
		Series: map[string][]algorithm.Value{
			"val": {
				{Type: "number", Value: 5.0}, {Type: "number", Value: 5.1},
				{Type: "number", Value: 5.0}, {Type: "number", Value: 5.2},
			},
		},
	}
	result := compiled.Execute(facts)
	if !result.Matched {
		t.Error("期望检测到趋势不变")
	}
}

func TestUnchanged_Execute_Changed(t *testing.T) {
	exec := NewUnchangedExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmTrendUnchanged,
		Parameters:    map[string]interface{}{"input_key": "val", "window_size": 4.0, "tolerance": 0.5},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 值变化超出容差: 5.0, 5.0, 5.0, 6.0
	facts := &algorithm.Facts{
		Series: map[string][]algorithm.Value{
			"val": {
				{Type: "number", Value: 5.0}, {Type: "number", Value: 5.0},
				{Type: "number", Value: 5.0}, {Type: "number", Value: 6.0},
			},
		},
	}
	result := compiled.Execute(facts)
	if result.Matched {
		t.Error("值变化超出容差不应匹配")
	}
}

func TestTrend_Abnormal_InsufficientData(t *testing.T) {
	exec := NewIncreasingExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmTrendIncreasing,
		Parameters:    map[string]interface{}{"input_key": "val", "window_size": 5.0},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 数据不足
	facts := &algorithm.Facts{
		Series: map[string][]algorithm.Value{
			"val": {{Type: "number", Value: 1.0}, {Type: "number", Value: 2.0}},
		},
	}
	result := compiled.Execute(facts)
	if result.Matched {
		t.Error("数据不足不应匹配")
	}
}

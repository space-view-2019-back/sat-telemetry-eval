package stat

import (
	"testing"

	"sat-telemetry-eval/backend/internal/modules/ruleengine/algorithm"
)

// ==================== STAT_SLOPE_CHANGE 测试 ====================

func TestSlopeChange_Execute_Normal(t *testing.T) {
	exec := NewSlopeChangeExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmStatSlopeChange,
		Parameters:    map[string]interface{}{"input_key": "val", "window_size": 3.0, "slope_threshold": 1.0},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 前半段斜率平缓，后半段斜率陡峭
	// 前: 1,2,3 → slope=1; 后: 3,7,11 → slope=4; diff=3 > 1 → 匹配
	facts := &algorithm.Facts{
		Series: map[string][]algorithm.Value{
			"val": {
				{Type: "number", Value: 1.0}, {Type: "number", Value: 2.0}, {Type: "number", Value: 3.0},
				{Type: "number", Value: 7.0}, {Type: "number", Value: 11.0}, {Type: "number", Value: 15.0},
			},
		},
	}
	result := compiled.Execute(facts)
	if !result.Matched {
		t.Error("期望检测到斜率变化")
	}
}

func TestSlopeChange_Execute_Stable(t *testing.T) {
	exec := NewSlopeChangeExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmStatSlopeChange,
		Parameters:    map[string]interface{}{"input_key": "val", "window_size": 3.0, "slope_threshold": 2.0},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 斜率稳定: 1,2,3,4,5,6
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
		t.Error("斜率稳定不应触发")
	}
}

func TestSlopeChange_Execute_Abnormal(t *testing.T) {
	exec := NewSlopeChangeExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmStatSlopeChange,
		Parameters:    map[string]interface{}{"input_key": "val", "window_size": 3.0, "slope_threshold": 1.0},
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

// ==================== STAT_PARAMETER_AGGREGATION 测试 ====================

func TestParamAggregation_Mean_GTE(t *testing.T) {
	exec := NewParameterAggregationExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmStatParameterAggregation,
		Parameters:    map[string]interface{}{"input_key": "val", "aggregation": "mean", "threshold": 50.0, "operator": "gte"},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 均值: (40+50+60)/3 = 50 >= 50 → 匹配
	facts := &algorithm.Facts{
		Series: map[string][]algorithm.Value{
			"val": {
				{Type: "number", Value: 40.0}, {Type: "number", Value: 50.0}, {Type: "number", Value: 60.0},
			},
		},
	}
	result := compiled.Execute(facts)
	if !result.Matched {
		t.Error("均值 50 >= 50 应匹配")
	}
}

func TestParamAggregation_Max_GT(t *testing.T) {
	exec := NewParameterAggregationExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmStatParameterAggregation,
		Parameters:    map[string]interface{}{"input_key": "val", "aggregation": "max", "threshold": 100.0, "operator": "gt"},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 最大值: 120 > 100 → 匹配
	facts := &algorithm.Facts{
		Series: map[string][]algorithm.Value{
			"val": {
				{Type: "number", Value: 10.0}, {Type: "number", Value: 120.0}, {Type: "number", Value: 50.0},
			},
		},
	}
	result := compiled.Execute(facts)
	if !result.Matched {
		t.Error("最大值 120 > 100 应匹配")
	}
}

func TestParamAggregation_Min_LTE(t *testing.T) {
	exec := NewParameterAggregationExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmStatParameterAggregation,
		Parameters:    map[string]interface{}{"input_key": "val", "aggregation": "min", "threshold": 10.0, "operator": "lte"},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 最小值: 5 <= 10 → 匹配
	facts := &algorithm.Facts{
		Series: map[string][]algorithm.Value{
			"val": {
				{Type: "number", Value: 5.0}, {Type: "number", Value: 50.0}, {Type: "number", Value: 100.0},
			},
		},
	}
	result := compiled.Execute(facts)
	if !result.Matched {
		t.Error("最小值 5 <= 10 应匹配")
	}
}

func TestParamAggregation_NotTriggered(t *testing.T) {
	exec := NewParameterAggregationExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmStatParameterAggregation,
		Parameters:    map[string]interface{}{"input_key": "val", "aggregation": "mean", "threshold": 100.0, "operator": "gte"},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 均值: (10+20+30)/3 = 20 < 100 → 不匹配
	facts := &algorithm.Facts{
		Series: map[string][]algorithm.Value{
			"val": {
				{Type: "number", Value: 10.0}, {Type: "number", Value: 20.0}, {Type: "number", Value: 30.0},
			},
		},
	}
	result := compiled.Execute(facts)
	if result.Matched {
		t.Error("均值 20 < 100 不应匹配")
	}
}

func TestParamAggregation_Abnormal_EmptyData(t *testing.T) {
	exec := NewParameterAggregationExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmStatParameterAggregation,
		Parameters:    map[string]interface{}{"input_key": "val", "aggregation": "mean", "threshold": 50.0, "operator": "gte"},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	facts := &algorithm.Facts{Series: map[string][]algorithm.Value{}}
	result := compiled.Execute(facts)
	if result.Matched {
		t.Error("空数据不应匹配")
	}
}

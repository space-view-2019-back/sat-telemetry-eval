package algorithm_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"testing"

	"sat-telemetry-eval/backend/internal/modules/ruleengine/algorithm"
	"sat-telemetry-eval/backend/internal/modules/ruleengine/algorithm/change"
	"sat-telemetry-eval/backend/internal/modules/ruleengine/algorithm/count"
	"sat-telemetry-eval/backend/internal/modules/ruleengine/algorithm/multiparam"
	"sat-telemetry-eval/backend/internal/modules/ruleengine/algorithm/stat"
	"sat-telemetry-eval/backend/internal/modules/ruleengine/algorithm/status"
	"sat-telemetry-eval/backend/internal/modules/ruleengine/algorithm/threshold"
	"sat-telemetry-eval/backend/internal/modules/ruleengine/algorithm/trend"
)

// ConsistencyTest 一致性测试用例
type ConsistencyTest struct {
	Name     string
	Executor algorithm.AlgorithmExecutor
	Def      algorithm.RuleDefinition
	Facts    *algorithm.Facts
}

// JSFacts JS兼容的Facts格式（值是原始类型而非Value对象）
type JSFacts struct {
	Inputs        map[string]interface{}   `json:"inputs"`
	Variables     map[string]interface{}   `json:"variables"`
	DynamicValues map[string]interface{}   `json:"dynamic_values"`
	Series        map[string][]interface{} `json:"series"`
	Timestamp     int64                    `json:"timestamp"`
}

// toJSFacts 将Go Facts转换为JS兼容格式
func toJSFacts(facts *algorithm.Facts) *JSFacts {
	jsFacts := &JSFacts{
		Inputs:        make(map[string]interface{}),
		Variables:     make(map[string]interface{}),
		DynamicValues: make(map[string]interface{}),
		Series:        make(map[string][]interface{}),
		Timestamp:     facts.Timestamp,
	}
	for k, v := range facts.Inputs {
		jsFacts.Inputs[k] = v.Value
	}
	for k, v := range facts.Variables {
		jsFacts.Variables[k] = v.Value
	}
	for k, v := range facts.DynamicValues {
		jsFacts.DynamicValues[k] = v.Value
	}
	for k, series := range facts.Series {
		arr := make([]interface{}, len(series))
		for i, v := range series {
			arr[i] = v.Value
		}
		jsFacts.Series[k] = arr
	}
	return jsFacts
}

// runJS 通过Node.js执行JavaScript代码
func runJS(jsFunc string, factsJSON string) (map[string]interface{}, error) {
	// 包装JS代码：定义函数，传入facts，输出JSON结果
	wrapper := fmt.Sprintf(`
%s;
var facts = %s;
var result = evaluate(facts);
console.log(JSON.stringify(result));
`, jsFunc, factsJSON)

	cmd := exec.Command("node", "-e", wrapper)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("JS执行失败: %v, output: %s", err, string(out))
	}

	var result map[string]interface{}
	trimmed := bytes.TrimSpace(out)
	if err := json.Unmarshal(trimmed, &result); err != nil {
		return nil, fmt.Errorf("解析JS输出失败: %v, output: %s", err, string(out))
	}
	return result, nil
}

// compareResults 对比Go和JS的执行结果
func compareResults(t *testing.T, testName string, goResult algorithm.EvalResult, jsResult map[string]interface{}) {
	t.Helper()

	// 对比 matched
	jsMatched, ok := jsResult["matched"].(bool)
	if !ok {
		t.Errorf("[%s] JS结果缺少 matched 字段", testName)
		return
	}
	if goResult.Matched != jsMatched {
		t.Errorf("[%s] matched 不一致: Go=%v, JS=%v", testName, goResult.Matched, jsMatched)
	}

	// 对比 code
	jsCode, ok := jsResult["code"].(string)
	if !ok {
		t.Errorf("[%s] JS结果缺少 code 字段", testName)
		return
	}
	if goResult.Code != jsCode {
		t.Errorf("[%s] code 不一致: Go=%s, JS=%s", testName, goResult.Code, jsCode)
	}
}

// runConsistencyTest 执行单个一致性测试
func runConsistencyTest(t *testing.T, tc ConsistencyTest) {
	t.Helper()

	// 1. 编译并执行Go版本
	compiled, err := tc.Executor.Compile(tc.Def, &algorithm.SlotTable{Slots: make(map[string]interface{})})
	if err != nil {
		t.Fatalf("[%s] Go编译失败: %v", tc.Name, err)
	}
	goResult := compiled.Execute(tc.Facts)

	// 2. 生成JavaScript代码
	jsCode, err := tc.Executor.EmitJavaScript(compiled)
	if err != nil {
		t.Fatalf("[%s] JS生成失败: %v", tc.Name, err)
	}

	// 3. 准备JS兼容的facts JSON（值是原始类型而非Value对象）
	jsFacts := toJSFacts(tc.Facts)
	factsJSON, err := json.Marshal(jsFacts)
	if err != nil {
		t.Fatalf("[%s] Facts序列化失败: %v", tc.Name, err)
	}

	// 4. 执行JS版本
	jsResult, err := runJS(jsCode, string(factsJSON))
	if err != nil {
		t.Fatalf("[%s] JS执行失败: %v", tc.Name, err)
	}

	// 5. 对比结果
	compareResults(t, tc.Name, goResult, jsResult)
}

// ==================== 一致性测试用例 ====================

func TestGoJSConsistency(t *testing.T) {
	tests := []ConsistencyTest{
		// ===== 计数类 =====
		{
			Name:     "COUNT_MOD_ADD_触发",
			Executor: count.NewModAddExecutor(),
			Def: algorithm.RuleDefinition{
				Code:          "test",
				AlgorithmCode: algorithm.AlgorithmCountModAdd,
				Parameters:    map[string]interface{}{"input_key": "counter", "modulus": 10.0, "threshold": 5.0},
			},
			Facts: &algorithm.Facts{
				Inputs: map[string]algorithm.Value{"counter": {Type: "number", Value: 15.0}},
			},
		},
		{
			Name:     "COUNT_MOD_ADD_未触发",
			Executor: count.NewModAddExecutor(),
			Def: algorithm.RuleDefinition{
				Code:          "test",
				AlgorithmCode: algorithm.AlgorithmCountModAdd,
				Parameters:    map[string]interface{}{"input_key": "counter", "modulus": 10.0, "threshold": 5.0},
			},
			Facts: &algorithm.Facts{
				Inputs: map[string]algorithm.Value{"counter": {Type: "number", Value: 10.0}},
			},
		},
		{
			Name:     "COUNT_SECOND_PULSE_异常",
			Executor: count.NewSecondPulseExecutor(),
			Def: algorithm.RuleDefinition{
				Code:          "test",
				AlgorithmCode: algorithm.AlgorithmCountSecondPulse,
				Parameters:    map[string]interface{}{"input_key": "pulse", "expected_bps": 100.0, "tolerance": 5.0},
			},
			Facts: &algorithm.Facts{
				Inputs: map[string]algorithm.Value{"pulse": {Type: "number", Value: 120.0}},
			},
		},
		{
			Name:     "COUNT_SECOND_PULSE_正常",
			Executor: count.NewSecondPulseExecutor(),
			Def: algorithm.RuleDefinition{
				Code:          "test",
				AlgorithmCode: algorithm.AlgorithmCountSecondPulse,
				Parameters:    map[string]interface{}{"input_key": "pulse", "expected_bps": 100.0, "tolerance": 5.0},
			},
			Facts: &algorithm.Facts{
				Inputs: map[string]algorithm.Value{"pulse": {Type: "number", Value: 102.0}},
			},
		},

		// ===== 变化类 =====
		{
			Name:     "CHANGE_DELTA_触发",
			Executor: change.NewDeltaExecutor(),
			Def: algorithm.RuleDefinition{
				Code:          "test",
				AlgorithmCode: algorithm.AlgorithmChangeDelta,
				Parameters:    map[string]interface{}{"input_key": "val", "threshold": 10.0},
			},
			Facts: &algorithm.Facts{
				Series: map[string][]algorithm.Value{
					"val": {{Type: "number", Value: 10.0}, {Type: "number", Value: 25.0}},
				},
			},
		},
		{
			Name:     "CHANGE_DELTA_未触发",
			Executor: change.NewDeltaExecutor(),
			Def: algorithm.RuleDefinition{
				Code:          "test",
				AlgorithmCode: algorithm.AlgorithmChangeDelta,
				Parameters:    map[string]interface{}{"input_key": "val", "threshold": 10.0},
			},
			Facts: &algorithm.Facts{
				Series: map[string][]algorithm.Value{
					"val": {{Type: "number", Value: 10.0}, {Type: "number", Value: 15.0}},
				},
			},
		},
		{
			Name:     "CHANGE_PACKET_STOP_停止",
			Executor: change.NewPacketStopExecutor(),
			Def: algorithm.RuleDefinition{
				Code:          "test",
				AlgorithmCode: algorithm.AlgorithmChangePacketStop,
				Parameters:    map[string]interface{}{"timestamp_key": "ts", "max_idle_ms": 5000.0},
			},
			Facts: &algorithm.Facts{
				Series:    map[string][]algorithm.Value{"ts": {{Type: "number", Value: 1000.0}}},
				Timestamp: 7000,
			},
		},

		// ===== 趋势类 =====
		{
			Name:     "TREND_INCREASING_触发",
			Executor: trend.NewIncreasingExecutor(),
			Def: algorithm.RuleDefinition{
				Code:          "test",
				AlgorithmCode: algorithm.AlgorithmTrendIncreasing,
				Parameters:    map[string]interface{}{"input_key": "val", "window_size": 4.0},
			},
			Facts: &algorithm.Facts{
				Series: map[string][]algorithm.Value{
					"val": {
						{Type: "number", Value: 1.0}, {Type: "number", Value: 2.0},
						{Type: "number", Value: 3.0}, {Type: "number", Value: 4.0},
					},
				},
			},
		},
		{
			Name:     "TREND_DECREASING_触发",
			Executor: trend.NewDecreasingExecutor(),
			Def: algorithm.RuleDefinition{
				Code:          "test",
				AlgorithmCode: algorithm.AlgorithmTrendDecreasing,
				Parameters:    map[string]interface{}{"input_key": "val", "window_size": 4.0},
			},
			Facts: &algorithm.Facts{
				Series: map[string][]algorithm.Value{
					"val": {
						{Type: "number", Value: 4.0}, {Type: "number", Value: 3.0},
						{Type: "number", Value: 2.0}, {Type: "number", Value: 1.0},
					},
				},
			},
		},
		{
			Name:     "TREND_UNCHANGED_触发",
			Executor: trend.NewUnchangedExecutor(),
			Def: algorithm.RuleDefinition{
				Code:          "test",
				AlgorithmCode: algorithm.AlgorithmTrendUnchanged,
				Parameters:    map[string]interface{}{"input_key": "val", "window_size": 3.0, "tolerance": 0.5},
			},
			Facts: &algorithm.Facts{
				Series: map[string][]algorithm.Value{
					"val": {
						{Type: "number", Value: 5.0}, {Type: "number", Value: 5.1}, {Type: "number", Value: 5.2},
					},
				},
			},
		},

		// ===== 状态类 =====
		{
			Name:     "STATUS_IN_VALUES_命中",
			Executor: status.NewInValuesExecutor(),
			Def: algorithm.RuleDefinition{
				Code:          "test",
				AlgorithmCode: algorithm.AlgorithmStatusInValues,
				Parameters:    map[string]interface{}{"input_key": "status", "values": []interface{}{"A", "B", "C"}},
			},
			Facts: &algorithm.Facts{
				Inputs: map[string]algorithm.Value{"status": {Type: "string", Value: "A"}},
			},
		},
		{
			Name:     "STATUS_IN_VALUES_未命中",
			Executor: status.NewInValuesExecutor(),
			Def: algorithm.RuleDefinition{
				Code:          "test",
				AlgorithmCode: algorithm.AlgorithmStatusInValues,
				Parameters:    map[string]interface{}{"input_key": "status", "values": []interface{}{"A", "B", "C"}},
			},
			Facts: &algorithm.Facts{
				Inputs: map[string]algorithm.Value{"status": {Type: "string", Value: "D"}},
			},
		},

		// ===== 阈值类 =====
		{
			Name:     "THRESHOLD_GTE_触发",
			Executor: threshold.NewGTEExecutor(),
			Def: algorithm.RuleDefinition{
				Code:          "test",
				AlgorithmCode: algorithm.AlgorithmThresholdGTE,
				Parameters:    map[string]interface{}{"input_key": "temp", "threshold": 100.0},
			},
			Facts: &algorithm.Facts{
				Inputs: map[string]algorithm.Value{"temp": {Type: "number", Value: 105.0}},
			},
		},
		{
			Name:     "THRESHOLD_LTE_触发",
			Executor: threshold.NewLTEExecutor(),
			Def: algorithm.RuleDefinition{
				Code:          "test",
				AlgorithmCode: algorithm.AlgorithmThresholdLTE,
				Parameters:    map[string]interface{}{"input_key": "pressure", "threshold": 50.0},
			},
			Facts: &algorithm.Facts{
				Inputs: map[string]algorithm.Value{"pressure": {Type: "number", Value: 45.0}},
			},
		},
		{
			Name:     "THRESHOLD_IN_RANGE_范围内",
			Executor: threshold.NewInRangeExecutor(),
			Def: algorithm.RuleDefinition{
				Code:          "test",
				AlgorithmCode: algorithm.AlgorithmThresholdInRange,
				Parameters:    map[string]interface{}{"input_key": "val", "min_value": 10.0, "max_value": 20.0},
			},
			Facts: &algorithm.Facts{
				Inputs: map[string]algorithm.Value{"val": {Type: "number", Value: 15.0}},
			},
		},
		{
			Name:     "THRESHOLD_IN_RANGE_范围外",
			Executor: threshold.NewInRangeExecutor(),
			Def: algorithm.RuleDefinition{
				Code:          "test",
				AlgorithmCode: algorithm.AlgorithmThresholdInRange,
				Parameters:    map[string]interface{}{"input_key": "val", "min_value": 10.0, "max_value": 20.0},
			},
			Facts: &algorithm.Facts{
				Inputs: map[string]algorithm.Value{"val": {Type: "number", Value: 25.0}},
			},
		},
		{
			Name:     "THRESHOLD_OUT_OF_RANGE_范围外",
			Executor: threshold.NewOutOfRangeExecutor(),
			Def: algorithm.RuleDefinition{
				Code:          "test",
				AlgorithmCode: algorithm.AlgorithmThresholdOutOfRange,
				Parameters:    map[string]interface{}{"input_key": "val", "min_value": 10.0, "max_value": 20.0},
			},
			Facts: &algorithm.Facts{
				Inputs: map[string]algorithm.Value{"val": {Type: "number", Value: 25.0}},
			},
		},

		// ===== 统计类 =====
		{
			Name:     "STAT_SLOPE_CHANGE_触发",
			Executor: stat.NewSlopeChangeExecutor(),
			Def: algorithm.RuleDefinition{
				Code:          "test",
				AlgorithmCode: algorithm.AlgorithmStatSlopeChange,
				Parameters:    map[string]interface{}{"input_key": "val", "window_size": 3.0, "slope_threshold": 1.0},
			},
			Facts: &algorithm.Facts{
				Series: map[string][]algorithm.Value{
					"val": {
						{Type: "number", Value: 1.0}, {Type: "number", Value: 2.0}, {Type: "number", Value: 3.0},
						{Type: "number", Value: 7.0}, {Type: "number", Value: 11.0}, {Type: "number", Value: 15.0},
					},
				},
			},
		},

		// ===== 多参数类 =====
		{
			Name:     "MULTI_PARAM_ARITHMETIC_加法触发",
			Executor: multiparam.NewArithmeticEvalExecutor(),
			Def: algorithm.RuleDefinition{
				Code:          "test",
				AlgorithmCode: algorithm.AlgorithmMultiParamArithmeticEval,
				Parameters: map[string]interface{}{
					"param_a": "a", "param_b": "b", "operator": "add",
					"threshold": 100.0, "compare": "gte",
				},
			},
			Facts: &algorithm.Facts{
				Inputs: map[string]algorithm.Value{
					"a": {Type: "number", Value: 60.0},
					"b": {Type: "number", Value: 50.0},
				},
			},
		},
		{
			Name:     "MULTI_PARAM_COMPARE_GTE",
			Executor: multiparam.NewCompareEvalExecutor(),
			Def: algorithm.RuleDefinition{
				Code:          "test",
				AlgorithmCode: algorithm.AlgorithmMultiParamCompareEval,
				Parameters: map[string]interface{}{
					"param_a": "a", "param_b": "b", "operator": "gte",
				},
			},
			Facts: &algorithm.Facts{
				Inputs: map[string]algorithm.Value{
					"a": {Type: "number", Value: 100.0},
					"b": {Type: "number", Value: 80.0},
				},
			},
		},
	}

	// 执行所有一致性测试
	for _, tc := range tests {
		t.Run(tc.Name, func(t *testing.T) {
			runConsistencyTest(t, tc)
		})
	}
}

// TestGoJSConsistency_EdgeCases 边界情况一致性测试
func TestGoJSConsistency_EdgeCases(t *testing.T) {
	tests := []ConsistencyTest{
		{
			Name:     "GTE_边界值_等于",
			Executor: threshold.NewGTEExecutor(),
			Def: algorithm.RuleDefinition{
				Code:          "test",
				AlgorithmCode: algorithm.AlgorithmThresholdGTE,
				Parameters:    map[string]interface{}{"input_key": "val", "threshold": 100.0},
			},
			Facts: &algorithm.Facts{
				Inputs: map[string]algorithm.Value{"val": {Type: "number", Value: 100.0}},
			},
		},
		{
			Name:     "GTE_边界值_略低于",
			Executor: threshold.NewGTEExecutor(),
			Def: algorithm.RuleDefinition{
				Code:          "test",
				AlgorithmCode: algorithm.AlgorithmThresholdGTE,
				Parameters:    map[string]interface{}{"input_key": "val", "threshold": 100.0},
			},
			Facts: &algorithm.Facts{
				Inputs: map[string]algorithm.Value{"val": {Type: "number", Value: 99.999}},
			},
		},
		{
			Name:     "IN_RANGE_边界_最小值",
			Executor: threshold.NewInRangeExecutor(),
			Def: algorithm.RuleDefinition{
				Code:          "test",
				AlgorithmCode: algorithm.AlgorithmThresholdInRange,
				Parameters:    map[string]interface{}{"input_key": "val", "min_value": 10.0, "max_value": 20.0},
			},
			Facts: &algorithm.Facts{
				Inputs: map[string]algorithm.Value{"val": {Type: "number", Value: 10.0}},
			},
		},
		{
			Name:     "IN_RANGE_边界_最大值",
			Executor: threshold.NewInRangeExecutor(),
			Def: algorithm.RuleDefinition{
				Code:          "test",
				AlgorithmCode: algorithm.AlgorithmThresholdInRange,
				Parameters:    map[string]interface{}{"input_key": "val", "min_value": 10.0, "max_value": 20.0},
			},
			Facts: &algorithm.Facts{
				Inputs: map[string]algorithm.Value{"val": {Type: "number", Value: 20.0}},
			},
		},
		{
			Name:     "COMPARE_EQ_相等",
			Executor: multiparam.NewCompareEvalExecutor(),
			Def: algorithm.RuleDefinition{
				Code:          "test",
				AlgorithmCode: algorithm.AlgorithmMultiParamCompareEval,
				Parameters: map[string]interface{}{
					"param_a": "a", "param_b": "b", "operator": "eq",
				},
			},
			Facts: &algorithm.Facts{
				Inputs: map[string]algorithm.Value{
					"a": {Type: "number", Value: 42.0},
					"b": {Type: "number", Value: 42.0},
				},
			},
		},
		{
			Name:     "MOD_ADD_边界_模数倍数",
			Executor: count.NewModAddExecutor(),
			Def: algorithm.RuleDefinition{
				Code:          "test",
				AlgorithmCode: algorithm.AlgorithmCountModAdd,
				Parameters:    map[string]interface{}{"input_key": "val", "modulus": 10.0, "threshold": 0.1},
			},
			Facts: &algorithm.Facts{
				Inputs: map[string]algorithm.Value{"val": {Type: "number", Value: 20.0}},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.Name, func(t *testing.T) {
			runConsistencyTest(t, tc)
		})
	}
}

// TestGoJSConsistency_Abnormal 异常情况一致性测试
func TestGoJSConsistency_Abnormal(t *testing.T) {
	tests := []ConsistencyTest{
		{
			Name:     "GTE_缺少输入",
			Executor: threshold.NewGTEExecutor(),
			Def: algorithm.RuleDefinition{
				Code:          "test",
				AlgorithmCode: algorithm.AlgorithmThresholdGTE,
				Parameters:    map[string]interface{}{"input_key": "temp", "threshold": 100.0},
			},
			Facts: &algorithm.Facts{
				Inputs: map[string]algorithm.Value{},
			},
		},
		{
			Name:     "DELTA_数据不足",
			Executor: change.NewDeltaExecutor(),
			Def: algorithm.RuleDefinition{
				Code:          "test",
				AlgorithmCode: algorithm.AlgorithmChangeDelta,
				Parameters:    map[string]interface{}{"input_key": "val", "threshold": 10.0},
			},
			Facts: &algorithm.Facts{
				Series: map[string][]algorithm.Value{
					"val": {{Type: "number", Value: 10.0}},
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.Name, func(t *testing.T) {
			runConsistencyTest(t, tc)
		})
	}
}

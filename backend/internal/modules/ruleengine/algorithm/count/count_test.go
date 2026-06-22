package count

import (
	"testing"

	"sat-telemetry-eval/backend/internal/modules/ruleengine/algorithm"
)

// ==================== COUNT_MOD_ADD 测试 ====================

func TestModAdd_Validate(t *testing.T) {
	exec := NewModAddExecutor()

	// 正常校验
	validDef := algorithm.RuleDefinition{
		Code:          "test_mod_add",
		AlgorithmCode: algorithm.AlgorithmCountModAdd,
		Parameters:    map[string]interface{}{"input_key": "counter", "modulus": 10.0, "threshold": 5.0},
	}
	if err := exec.Validate(validDef); err != nil {
		t.Errorf("期望校验通过，实际报错: %v", err)
	}

	// 异常：缺少参数
	invalidDef := algorithm.RuleDefinition{Parameters: map[string]interface{}{"input_key": "counter"}}
	if err := exec.Validate(invalidDef); err == nil {
		t.Error("期望校验失败，缺少 modulus 和 threshold")
	}
}

func TestModAdd_Execute_Normal(t *testing.T) {
	exec := NewModAddExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmCountModAdd,
		Parameters:    map[string]interface{}{"input_key": "counter", "modulus": 10.0, "threshold": 5.0},
	}
	compiled, err := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})
	if err != nil {
		t.Fatalf("编译失败: %v", err)
	}

	// val=15, modResult=15%10=5, 5>=5 → matched
	facts := &algorithm.Facts{
		Inputs: map[string]algorithm.Value{
			"counter": {Type: "number", Value: 15.0},
		},
	}
	result := compiled.Execute(facts)
	if !result.Matched {
		t.Error("期望匹配，实际未匹配")
	}
	if result.Code != "COUNT_MOD_ADD_TRIGGERED" {
		t.Errorf("期望代码 COUNT_MOD_ADD_TRIGGERED，实际 %s", result.Code)
	}
}

func TestModAdd_Execute_Boundary(t *testing.T) {
	exec := NewModAddExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmCountModAdd,
		Parameters:    map[string]interface{}{"input_key": "counter", "modulus": 10.0, "threshold": 5.0},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// val=10, modResult=0, 0<5 → not matched
	facts := &algorithm.Facts{
		Inputs: map[string]algorithm.Value{"counter": {Type: "number", Value: 10.0}},
	}
	result := compiled.Execute(facts)
	if result.Matched {
		t.Error("边界值: 10%10=0 不应匹配")
	}
}

func TestModAdd_Execute_Abnormal(t *testing.T) {
	exec := NewModAddExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmCountModAdd,
		Parameters:    map[string]interface{}{"input_key": "counter", "modulus": 10.0, "threshold": 5.0},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 缺少输入
	facts := &algorithm.Facts{Inputs: map[string]algorithm.Value{}}
	result := compiled.Execute(facts)
	if result.Matched {
		t.Error("缺少输入不应匹配")
	}
	if result.Code != "INPUT_NOT_FOUND" {
		t.Errorf("期望 INPUT_NOT_FOUND，实际 %s", result.Code)
	}
}

// ==================== COUNT_FRAME_INTERRUPT 测试 ====================

func TestFrameInterrupt_Execute_Normal(t *testing.T) {
	exec := NewFrameInterruptExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmCountFrameInterrupt,
		Parameters:    map[string]interface{}{"input_key": "frames", "max_gap": 2.0, "interrupt_count": 1.0},
	}
	compiled, err := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})
	if err != nil {
		t.Fatalf("编译失败: %v", err)
	}

	// 帧序列: 1,2,5 → gap=3 > 2 → 中断
	facts := &algorithm.Facts{
		Series: map[string][]algorithm.Value{
			"frames": {
				{Type: "number", Value: 1.0},
				{Type: "number", Value: 2.0},
				{Type: "number", Value: 5.0},
			},
		},
	}
	result := compiled.Execute(facts)
	if !result.Matched {
		t.Error("期望检测到帧中断")
	}
}

func TestFrameInterrupt_Execute_Normal_NoInterrupt(t *testing.T) {
	exec := NewFrameInterruptExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmCountFrameInterrupt,
		Parameters:    map[string]interface{}{"input_key": "frames", "max_gap": 2.0, "interrupt_count": 1.0},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 帧序列: 1,2,3 → 无中断
	facts := &algorithm.Facts{
		Series: map[string][]algorithm.Value{
			"frames": {
				{Type: "number", Value: 1.0},
				{Type: "number", Value: 2.0},
				{Type: "number", Value: 3.0},
			},
		},
	}
	result := compiled.Execute(facts)
	if result.Matched {
		t.Error("正常帧序列不应触发中断")
	}
}

func TestFrameInterrupt_Execute_Abnormal(t *testing.T) {
	exec := NewFrameInterruptExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmCountFrameInterrupt,
		Parameters:    map[string]interface{}{"input_key": "frames", "max_gap": 2.0},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 数据不足
	facts := &algorithm.Facts{
		Series: map[string][]algorithm.Value{
			"frames": {{Type: "number", Value: 1.0}},
		},
	}
	result := compiled.Execute(facts)
	if result.Matched {
		t.Error("数据不足不应匹配")
	}
}

// ==================== COUNT_PACKET_INTERRUPT 测试 ====================

func TestPacketInterrupt_Execute_Normal(t *testing.T) {
	exec := NewPacketInterruptExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmCountPacketInterrupt,
		Parameters:    map[string]interface{}{"input_key": "packets", "max_gap": 1.0},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 包序号: 1,2,5 → gap=3 > 1 → 中断
	facts := &algorithm.Facts{
		Series: map[string][]algorithm.Value{
			"packets": {
				{Type: "number", Value: 1.0},
				{Type: "number", Value: 2.0},
				{Type: "number", Value: 5.0},
			},
		},
	}
	result := compiled.Execute(facts)
	if !result.Matched {
		t.Error("期望检测到包中断")
	}
}

func TestPacketInterrupt_Execute_Boundary_Reverse(t *testing.T) {
	exec := NewPacketInterruptExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmCountPacketInterrupt,
		Parameters:    map[string]interface{}{"input_key": "packets", "max_gap": 1.0},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 包序号回退: 1,3,2 → 2<3 → 中断
	facts := &algorithm.Facts{
		Series: map[string][]algorithm.Value{
			"packets": {
				{Type: "number", Value: 1.0},
				{Type: "number", Value: 3.0},
				{Type: "number", Value: 2.0},
			},
		},
	}
	result := compiled.Execute(facts)
	if !result.Matched {
		t.Error("包序号回退应检测到中断")
	}
}

// ==================== COUNT_ACCUMULATED_INTERRUPT 测试 ====================

func TestAccumulatedInterrupt_Execute_Normal(t *testing.T) {
	exec := NewAccumulatedInterruptExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmCountAccumulatedInterrupt,
		Parameters:    map[string]interface{}{"input_key": "accum", "max_increment": 100.0},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 累加值: 10, 20, 200 → 增量 180 > 100 → 异常
	facts := &algorithm.Facts{
		Series: map[string][]algorithm.Value{
			"accum": {
				{Type: "number", Value: 10.0},
				{Type: "number", Value: 20.0},
				{Type: "number", Value: 200.0},
			},
		},
	}
	result := compiled.Execute(facts)
	if !result.Matched {
		t.Error("期望检测到累加值异常跳变")
	}
}

func TestAccumulatedInterrupt_Execute_Normal_Steady(t *testing.T) {
	exec := NewAccumulatedInterruptExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmCountAccumulatedInterrupt,
		Parameters:    map[string]interface{}{"input_key": "accum", "max_increment": 100.0},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 累加值: 10, 20, 30 → 增量均 < 100 → 正常
	facts := &algorithm.Facts{
		Series: map[string][]algorithm.Value{
			"accum": {
				{Type: "number", Value: 10.0},
				{Type: "number", Value: 20.0},
				{Type: "number", Value: 30.0},
			},
		},
	}
	result := compiled.Execute(facts)
	if result.Matched {
		t.Error("正常累加不应触发")
	}
}

// ==================== COUNT_SECOND_PULSE 测试 ====================

func TestSecondPulse_Execute_Normal(t *testing.T) {
	exec := NewSecondPulseExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmCountSecondPulse,
		Parameters:    map[string]interface{}{"input_key": "pulse", "expected_bps": 100.0, "tolerance": 5.0},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 脉冲值 120，期望 100，容差 5% → 偏离 20% > 5% → 异常
	facts := &algorithm.Facts{
		Inputs: map[string]algorithm.Value{"pulse": {Type: "number", Value: 120.0}},
	}
	result := compiled.Execute(facts)
	if !result.Matched {
		t.Error("期望检测到秒脉冲异常")
	}
}

func TestSecondPulse_Execute_Boundary(t *testing.T) {
	exec := NewSecondPulseExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmCountSecondPulse,
		Parameters:    map[string]interface{}{"input_key": "pulse", "expected_bps": 100.0, "tolerance": 5.0},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 脉冲值 104，期望 100，容差 5% → 偏离 4% < 5% → 正常
	facts := &algorithm.Facts{
		Inputs: map[string]algorithm.Value{"pulse": {Type: "number", Value: 104.0}},
	}
	result := compiled.Execute(facts)
	if result.Matched {
		t.Error("边界值: 4%偏离不应触发")
	}
}

func TestSecondPulse_Execute_Abnormal(t *testing.T) {
	exec := NewSecondPulseExecutor()
	def := algorithm.RuleDefinition{
		Code:          "test",
		AlgorithmCode: algorithm.AlgorithmCountSecondPulse,
		Parameters:    map[string]interface{}{"input_key": "pulse", "expected_bps": 100.0, "tolerance": 5.0},
	}
	compiled, _ := exec.Compile(def, &algorithm.SlotTable{Slots: make(map[string]interface{})})

	// 缺少输入
	facts := &algorithm.Facts{Inputs: map[string]algorithm.Value{}}
	result := compiled.Execute(facts)
	if result.Matched {
		t.Error("缺少输入不应匹配")
	}
}

package algorithm

import (
	"testing"
)

// TestLoadBuiltinJS 测试加载内置 JS 算法
func TestLoadBuiltinJS(t *testing.T) {
	executors, err := LoadBuiltinJS()
	if err != nil {
		t.Fatalf("加载内置 JS 算法失败: %v", err)
	}

	if len(executors) == 0 {
		t.Fatal("至少应加载一个 JS 算法")
	}

	t.Logf("加载了 %d 个 JS 算法", len(executors))
	for _, e := range executors {
		def := e.Definition()
		t.Logf("  - %s: %s (%s)", def.Code, def.Name, def.Category)
	}
}

// TestJSExecutor_Validate 测试 JS 算法校验
func TestJSExecutor_Validate(t *testing.T) {
	executors, err := LoadBuiltinJS()
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}

	executor := executors[0]

	tests := []struct {
		name    string
		params  map[string]interface{}
		wantErr bool
	}{
		{
			name: "缺少 K01",
			params: map[string]interface{}{
				"K02": "param2",
				"V01": 100.0,
			},
			wantErr: true,
		},
		{
			name: "缺少 K02",
			params: map[string]interface{}{
				"K01": "param1",
				"V01": 100.0,
			},
			wantErr: true,
		},
		{
			name: "缺少 V01",
			params: map[string]interface{}{
				"K01": "param1",
				"K02": "param2",
			},
			wantErr: true,
		},
		{
			name: "参数齐全",
			params: map[string]interface{}{
				"K01": "param1",
				"K02": "param2",
				"V01": 100.0,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			def := RuleDefinition{
				Code:          "TEST_RULE",
				AlgorithmCode: executor.Code(),
				Parameters:    tt.params,
			}
			err := executor.Validate(def)
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr = %v", err, tt.wantErr)
			}
		})
	}
}

// TestJSExecutor_CompileAndExecute 测试 JS 算法编译和执行
func TestJSExecutor_CompileAndExecute(t *testing.T) {
	executors, err := LoadBuiltinJS()
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}

	executor := executors[0]

	tests := []struct {
		name      string
		params    map[string]interface{}
		facts     *Facts
		wantMatch bool
	}{
		{
			name: "比值达到阈值",
			params: map[string]interface{}{
				"K01": "param_a",
				"K02": "param_b",
				"V01": 2.0,
			},
			facts: &Facts{
				Inputs: map[string]Value{
					"param_a": {Type: "float64", Value: 10.0},
					"param_b": {Type: "float64", Value: 4.0},
				},
			},
			wantMatch: true,
		},
		{
			name: "比值未达阈值",
			params: map[string]interface{}{
				"K01": "param_a",
				"K02": "param_b",
				"V01": 5.0,
			},
			facts: &Facts{
				Inputs: map[string]Value{
					"param_a": {Type: "float64", Value: 10.0},
					"param_b": {Type: "float64", Value: 4.0},
				},
			},
			wantMatch: false,
		},
		{
			name: "参数不存在",
			params: map[string]interface{}{
				"K01": "param_x",
				"K02": "param_b",
				"V01": 2.0,
			},
			facts: &Facts{
				Inputs: map[string]Value{
					"param_a": {Type: "float64", Value: 10.0},
					"param_b": {Type: "float64", Value: 4.0},
				},
			},
			wantMatch: false,
		},
		{
			name: "直接数值输入",
			params: map[string]interface{}{
				"K01": "param_a",
				"K02": "param_b",
				"V01": 2.0,
			},
			facts: &Facts{
				Inputs: map[string]Value{
					"param_a": {Type: "number", Value: 8.0},
					"param_b": {Type: "number", Value: 2.0},
				},
			},
			wantMatch: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			def := RuleDefinition{
				Code:          "TEST_RATIO",
				AlgorithmCode: executor.Code(),
				Parameters:    tt.params,
			}

			slots := &SlotTable{Slots: make(map[string]interface{})}
			compiled, err := executor.Compile(def, slots)
			if err != nil {
				t.Fatalf("Compile() 失败: %v", err)
			}

			result := compiled.Execute(tt.facts)
			if result.Matched != tt.wantMatch {
				t.Errorf("Execute() matched = %v, want = %v, message = %s",
					result.Matched, tt.wantMatch, result.Message)
			}
			t.Logf("结果: matched=%v, code=%s, message=%s", result.Matched, result.Code, result.Message)
		})
	}
}

// TestJSExecutor_EmitJavaScript 测试 JS 代码生成
func TestJSExecutor_EmitJavaScript(t *testing.T) {
	executors, err := LoadBuiltinJS()
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}

	executor := executors[0]

	def := RuleDefinition{
		Code:          "TEST_RULE",
		AlgorithmCode: executor.Code(),
		Parameters: map[string]interface{}{
			"K01": "param_a",
			"K02": "param_b",
			"V01": 2.0,
		},
	}

	slots := &SlotTable{Slots: make(map[string]interface{})}
	compiled, err := executor.Compile(def, slots)
	if err != nil {
		t.Fatalf("Compile() 失败: %v", err)
	}

	jsCode, err := executor.EmitJavaScript(compiled)
	if err != nil {
		t.Fatalf("EmitJavaScript() 失败: %v", err)
	}

	if jsCode == "" {
		t.Fatal("生成的 JS 代码为空")
	}

	t.Logf("生成的 JS 代码:\n%s", jsCode)
}

// TestJSExecutor_ConcurrentExecution 测试并发执行
func TestJSExecutor_ConcurrentExecution(t *testing.T) {
	executors, err := LoadBuiltinJS()
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}

	executor := executors[0]

	def := RuleDefinition{
		Code:          "CONCURRENT_TEST",
		AlgorithmCode: executor.Code(),
		Parameters: map[string]interface{}{
			"K01": "value",
			"K02": "base",
			"V01": 1.5,
		},
	}

	slots := &SlotTable{Slots: make(map[string]interface{})}
	compiled, err := executor.Compile(def, slots)
	if err != nil {
		t.Fatalf("Compile() 失败: %v", err)
	}

	// 并发执行 50 次
	concurrency := 50
	errCh := make(chan error, concurrency)

	for i := 0; i < concurrency; i++ {
		go func(idx int) {
			facts := &Facts{
				Inputs: map[string]Value{
					"value": {Type: "float64", Value: float64(idx)},
					"base":  {Type: "float64", Value: 10.0},
				},
			}
			result := compiled.Execute(facts)
			// 验证没有 panic
			if result.Code == "JS_EVAL_ERROR" || result.Code == "JS_RUNTIME_ERROR" {
				errCh <- err
				return
			}
			errCh <- nil
		}(i)
	}

	for i := 0; i < concurrency; i++ {
		if e := <-errCh; e != nil {
			t.Errorf("并发执行 %d 失败", i)
		}
	}
}

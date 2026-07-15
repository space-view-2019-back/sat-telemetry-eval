package algorithm

import (
	"encoding/json"
	"fmt"
	"sync"

	"github.com/dop251/goja"
)

// jsRuntimePool 复用 goja 运行时实例，减少 GC 压力
var jsRuntimePool = sync.Pool{
	New: func() interface{} {
		return goja.New()
	},
}

// JSExecutor 基于 JavaScript 的算法执行器
// 通过 goja 嵌入 JS 引擎，实现算法的脚本化定义和执行
type JSExecutor struct {
	BaseExecutor
	sourceCode string        // JS 源码
	program    *goja.Program // 预编译的 JS 程序（可跨 Runtime 复用）
}

// NewJSExecutor 创建 JS 算法执行器
// base: 算法元数据（code, name, description 等）
// sourceCode: JS 算法脚本源码
func NewJSExecutor(base BaseExecutor, sourceCode string) (*JSExecutor, error) {
	program, err := goja.Compile("algorithm.js", sourceCode, false)
	if err != nil {
		return nil, fmt.Errorf("编译 JS 算法 %s 失败: %w", base.Code(), err)
	}

	return &JSExecutor{
		BaseExecutor: base,
		sourceCode:   sourceCode,
		program:      program,
	}, nil
}

// Validate 校验规则参数
func (e *JSExecutor) Validate(def RuleDefinition) error {
	vm := jsRuntimePool.Get().(*goja.Runtime)
	defer func() {
		cleanupVM(vm)
		jsRuntimePool.Put(vm)
	}()

	if _, err := vm.RunProgram(e.program); err != nil {
		return fmt.Errorf("JS 运行时错误: %w", err)
	}

	validateFn, ok := goja.AssertFunction(vm.Get("validate"))
	if !ok {
		// 没有 validate 函数，跳过校验
		return nil
	}

	result, err := validateFn(goja.Undefined(), vm.ToValue(def.Parameters))
	if err != nil {
		return fmt.Errorf("校验执行错误: %w", err)
	}

	if result != nil && !goja.IsUndefined(result) && !goja.IsNull(result) {
		if errStr := result.String(); errStr != "" {
			return fmt.Errorf("%s", errStr)
		}
	}

	return nil
}

// Compile 将规则定义编译为可执行算法
func (e *JSExecutor) Compile(def RuleDefinition, slots *SlotTable) (CompiledAlgorithm, error) {
	return &JSCompiledAlgorithm{
		executor:   e,
		params:     def.Parameters,
	}, nil
}

// Evaluate 执行已编译的算法
func (e *JSExecutor) Evaluate(compiled CompiledAlgorithm, facts *Facts) EvalResult {
	return compiled.Execute(facts)
}

// EmitJavaScript 生成可独立运行的 JavaScript 代码
func (e *JSExecutor) EmitJavaScript(compiled CompiledAlgorithm) (string, error) {
	jsCompiled, ok := compiled.(*JSCompiledAlgorithm)
	if !ok {
		return "", fmt.Errorf("类型断言失败: expected *JSCompiledAlgorithm")
	}
	return jsCompiled.EmitStandaloneJS(), nil
}

// ==================== JSCompiledAlgorithm ====================

// JSCompiledAlgorithm 已编译的 JS 算法（绑定参数后的可执行实例）
type JSCompiledAlgorithm struct {
	executor *JSExecutor
	params   map[string]interface{}
}

// Execute 执行 JS 算法评估
func (c *JSCompiledAlgorithm) Execute(facts *Facts) EvalResult {
	vm := jsRuntimePool.Get().(*goja.Runtime)
	defer func() {
		cleanupVM(vm)
		jsRuntimePool.Put(vm)
	}()

	// 运行预编译的 JS 程序（定义 evaluate 和 validate 函数）
	if _, err := vm.RunProgram(c.executor.program); err != nil {
		return EvalResult{Matched: false, Code: "JS_RUNTIME_ERROR", Message: err.Error()}
	}

	// 获取 evaluate 函数
	evalFn, ok := goja.AssertFunction(vm.Get("evaluate"))
	if !ok {
		return EvalResult{Matched: false, Code: "JS_ERROR", Message: "evaluate 函数未定义"}
	}

	// 将 Facts 转为纯 JS 对象（goja 对 Go struct 嵌套访问支持有限，转为 map 更可靠）
	factsMap := factsToMap(facts)

	// 调用 evaluate(params, facts)
	result, err := evalFn(goja.Undefined(), vm.ToValue(c.params), vm.ToValue(factsMap))
	if err != nil {
		return EvalResult{Matched: false, Code: "JS_EVAL_ERROR", Message: err.Error()}
	}

	return jsValueToEvalResult(result)
}

// EmitStandaloneJS 生成可独立运行的 JS 代码（参数已内联）
func (c *JSCompiledAlgorithm) EmitStandaloneJS() string {
	paramsJSON, _ := json.Marshal(c.params)
	return fmt.Sprintf(`(function() {
var params = %s;
%s
if (typeof evaluate !== 'function') throw new Error('evaluate function not found');
return function(facts) { return evaluate(params, facts); };
})()`, string(paramsJSON), c.executor.sourceCode)
}

// ==================== 辅助函数 ====================

// cleanupVM 清理 VM 中的全局变量，避免污染下次使用
func cleanupVM(vm *goja.Runtime) {
	vm.Set("validate", goja.Undefined())
	vm.Set("evaluate", goja.Undefined())
	vm.Set("params", goja.Undefined())
	vm.Set("facts", goja.Undefined())
	vm.Set("getInputValue", goja.Undefined())
}

// factsToMap 将 Facts 结构体转为纯 map，确保在 JS 中可靠访问
func factsToMap(facts *Facts) map[string]interface{} {
	if facts == nil {
		return map[string]interface{}{}
	}

	m := map[string]interface{}{
		"timestamp": facts.Timestamp,
	}

	// 转换 Inputs
	inputs := make(map[string]interface{}, len(facts.Inputs))
	for k, v := range facts.Inputs {
		inputs[k] = valueToMap(v)
	}
	m["inputs"] = inputs

	// 转换 Variables
	variables := make(map[string]interface{}, len(facts.Variables))
	for k, v := range facts.Variables {
		variables[k] = valueToMap(v)
	}
	m["variables"] = variables

	// 转换 DynamicValues
	dynamicValues := make(map[string]interface{}, len(facts.DynamicValues))
	for k, v := range facts.DynamicValues {
		dynamicValues[k] = valueToMap(v)
	}
	m["dynamic_values"] = dynamicValues

	// 转换 Series
	series := make(map[string][]interface{}, len(facts.Series))
	for k, vals := range facts.Series {
		arr := make([]interface{}, len(vals))
		for i, v := range vals {
			arr[i] = valueToMap(v)
		}
		series[k] = arr
	}
	m["series"] = series

	return m
}

// valueToMap 将 Value 转为 map
func valueToMap(v Value) map[string]interface{} {
	return map[string]interface{}{
		"type":  v.Type,
		"value": v.Value,
	}
}

// jsValueToEvalResult 将 goja.Value 转为 EvalResult
func jsValueToEvalResult(v goja.Value) EvalResult {
	if v == nil || goja.IsUndefined(v) || goja.IsNull(v) {
		return EvalResult{Matched: false, Code: "JS_ERROR", Message: "evaluate 返回了空值"}
	}

	// 先导出为 Go 对象，再通过 JSON 映射，确保类型正确
	exported := v.Export()
	data, err := json.Marshal(exported)
	if err != nil {
		return EvalResult{Matched: false, Code: "JS_ERROR", Message: fmt.Sprintf("结果序列化失败: %v", err)}
	}

	var result EvalResult
	if err := json.Unmarshal(data, &result); err != nil {
		return EvalResult{Matched: false, Code: "JS_ERROR", Message: fmt.Sprintf("结果解析失败: %v", err)}
	}

	return result
}

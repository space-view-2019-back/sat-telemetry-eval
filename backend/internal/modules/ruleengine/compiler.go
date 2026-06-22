package ruleengine

import (
	"encoding/json"
	"fmt"

	"sat-telemetry-eval/backend/internal/modules/ruleengine/algorithm"
)

// Compiler 规则编译器
type Compiler struct {
	registry *algorithm.Registry
}

// NewCompiler 创建规则编译器
func NewCompiler(registry *algorithm.Registry) *Compiler {
	return &Compiler{registry: registry}
}

// CompileResult 编译结果
type CompileResult struct {
	Algorithm algorithm.CompiledAlgorithm `json:"-"`
	JSCode    string                      `json:"js_code"`
	Checksum  string                      `json:"checksum"`
}

// CompileRule 编译规则集和版本为可执行规则
func (c *Compiler) CompileRule(rs *RuleSet, rv *RuleVersion) (*algorithm.CompiledRule, error) {
	var def interface{}
	if err := json.Unmarshal([]byte(rv.Definition), &def); err != nil {
		return nil, fmt.Errorf("解析规则定义失败: %w", err)
	}

	params := extractParameters(def)
	ruleDef := algorithm.RuleDefinition{
		Code:          rs.Code,
		Name:          rs.Name,
		AlgorithmCode: rs.AlgorithmCode,
		Parameters:    params,
	}

	executor, err := c.registry.Get(rs.AlgorithmCode)
	if err != nil {
		return nil, err
	}

	// 校验
	if err := executor.Validate(ruleDef); err != nil {
		return nil, fmt.Errorf("规则校验失败: %w", err)
	}

	// 编译
	slots := &algorithm.SlotTable{Slots: make(map[string]interface{})}
	compiled, err := executor.Compile(ruleDef, slots)
	if err != nil {
		return nil, fmt.Errorf("编译规则失败: %w", err)
	}

	return &algorithm.CompiledRule{
		Code:          rs.Code,
		AlgorithmCode: rs.AlgorithmCode,
		Version:       rv.Version,
		Algorithm:     compiled,
	}, nil
}

// CompileRuleDef 从规则定义直接编译
func (c *Compiler) CompileRuleDef(ruleDef algorithm.RuleDefinition) (*algorithm.CompiledRule, error) {
	executor, err := c.registry.Get(ruleDef.AlgorithmCode)
	if err != nil {
		return nil, err
	}

	// 校验
	if err := executor.Validate(ruleDef); err != nil {
		return nil, fmt.Errorf("规则校验失败: %w", err)
	}

	// 编译
	slots := &algorithm.SlotTable{Slots: make(map[string]interface{})}
	compiled, err := executor.Compile(ruleDef, slots)
	if err != nil {
		return nil, fmt.Errorf("编译规则失败: %w", err)
	}

	return &algorithm.CompiledRule{
		Code:          ruleDef.Code,
		AlgorithmCode: ruleDef.AlgorithmCode,
		Algorithm:     compiled,
	}, nil
}

// EmitJavaScript 生成JavaScript代码
func (c *Compiler) EmitJavaScript(ruleDef algorithm.RuleDefinition) (string, error) {
	executor, err := c.registry.Get(ruleDef.AlgorithmCode)
	if err != nil {
		return "", err
	}

	slots := &algorithm.SlotTable{Slots: make(map[string]interface{})}
	compiled, err := executor.Compile(ruleDef, slots)
	if err != nil {
		return "", err
	}

	return executor.EmitJavaScript(compiled)
}

// ValidateAndCompile 校验并编译（用于发布前检查）
func (c *Compiler) ValidateAndCompile(rs *RuleSet, rv *RuleVersion) (*CompileResult, error) {
	var def interface{}
	if err := json.Unmarshal([]byte(rv.Definition), &def); err != nil {
		return nil, fmt.Errorf("解析规则定义失败: %w", err)
	}

	params := extractParameters(def)
	ruleDef := algorithm.RuleDefinition{
		Code:          rs.Code,
		Name:          rs.Name,
		AlgorithmCode: rs.AlgorithmCode,
		Parameters:    params,
	}

	executor, err := c.registry.Get(rs.AlgorithmCode)
	if err != nil {
		return nil, err
	}

	if err := executor.Validate(ruleDef); err != nil {
		return nil, fmt.Errorf("规则校验失败: %w", err)
	}

	slots := &algorithm.SlotTable{Slots: make(map[string]interface{})}
	compiled, err := executor.Compile(ruleDef, slots)
	if err != nil {
		return nil, fmt.Errorf("编译规则失败: %w", err)
	}

	jsCode, _ := executor.EmitJavaScript(compiled)

	return &CompileResult{
		Algorithm: compiled,
		JSCode:    jsCode,
	}, nil
}

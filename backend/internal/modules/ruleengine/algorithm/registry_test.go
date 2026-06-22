package algorithm

import (
	"testing"
)

func TestRegistry_RegisterAndGet(t *testing.T) {
	registry := NewRegistry()

	// 创建一个简单的mock执行器
	executor := &mockExecutor{code: AlgorithmCountModAdd}
	registry.Register(executor)

	// 获取已注册的执行器
	got, err := registry.Get(AlgorithmCountModAdd)
	if err != nil {
		t.Errorf("获取执行器失败: %v", err)
	}
	if got.Code() != AlgorithmCountModAdd {
		t.Errorf("期望 %s，实际 %s", AlgorithmCountModAdd, got.Code())
	}
}

func TestRegistry_GetNotFound(t *testing.T) {
	registry := NewRegistry()

	_, err := registry.Get(AlgorithmCountModAdd)
	if err == nil {
		t.Error("获取不存在的执行器应返回错误")
	}
}

func TestRegistry_GetAll(t *testing.T) {
	registry := NewRegistry()
	registry.Register(&mockExecutor{code: AlgorithmCountModAdd})
	registry.Register(&mockExecutor{code: AlgorithmChangeDelta})

	all := registry.GetAll()
	if len(all) != 2 {
		t.Errorf("期望2个执行器，实际 %d", len(all))
	}
}

func TestRegistry_GetAllDefinitions(t *testing.T) {
	registry := NewRegistry()
	registry.Register(&mockExecutor{code: AlgorithmCountModAdd})

	defs := registry.GetAllDefinitions()
	if len(defs) != 1 {
		t.Errorf("期望1个定义，实际 %d", len(defs))
	}
	if defs[0].Code != AlgorithmCountModAdd {
		t.Errorf("期望 %s，实际 %s", AlgorithmCountModAdd, defs[0].Code)
	}
}

func TestRegistry_ValidateAll_Missing(t *testing.T) {
	registry := NewRegistry()
	// 只注册一个，应该校验失败
	registry.Register(&mockExecutor{code: AlgorithmCountModAdd})

	err := registry.ValidateAll()
	if err == nil {
		t.Error("缺少执行器应校验失败")
	}
}

func TestAllAlgorithmCodes_Count(t *testing.T) {
	if len(AllAlgorithmCodes) != 24 {
		t.Errorf("期望24个算法代码，实际 %d", len(AllAlgorithmCodes))
	}
}

func TestValidateAllAlgorithmCodes(t *testing.T) {
	if err := ValidateAllAlgorithmCodes(); err != nil {
		t.Errorf("算法代码校验失败: %v", err)
	}
}

// mock 执行器
type mockExecutor struct {
	code AlgorithmCode
}

func (m *mockExecutor) Code() AlgorithmCode { return m.code }
func (m *mockExecutor) Validate(def RuleDefinition) error { return nil }
func (m *mockExecutor) Compile(def RuleDefinition, slots *SlotTable) (CompiledAlgorithm, error) {
	return &mockCompiled{}, nil
}
func (m *mockExecutor) Evaluate(compiled CompiledAlgorithm, facts *Facts) EvalResult {
	return NoMatchResult("MOCK", "mock")
}
func (m *mockExecutor) EmitJavaScript(compiled CompiledAlgorithm) (string, error) {
	return "function(){}", nil
}
func (m *mockExecutor) Definition() AlgorithmDefinition {
	return AlgorithmDefinition{Code: m.code, Name: "mock", Description: "mock executor", Category: "test"}
}

type mockCompiled struct{}

func (m *mockCompiled) Execute(facts *Facts) EvalResult {
	return NoMatchResult("MOCK", "mock")
}

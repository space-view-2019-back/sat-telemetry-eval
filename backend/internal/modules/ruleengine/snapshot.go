package ruleengine

import (
	"sync"

	"sat-telemetry-eval/backend/internal/modules/ruleengine/algorithm"
)

// Snapshot 运行时快照管理器
type Snapshot struct {
	mu       sync.RWMutex
	snapshot *algorithm.EngineSnapshot
}

// NewSnapshot 创建快照管理器
func NewSnapshot() *Snapshot {
	return &Snapshot{
		snapshot: &algorithm.EngineSnapshot{
			Version: 0,
			Rules:   make(map[string]*algorithm.CompiledRule),
		},
	}
}

// Get 获取当前快照（只读）
func (s *Snapshot) Get() *algorithm.EngineSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.snapshot
}

// Store 存储新快照
func (s *Snapshot) Store(snap *algorithm.EngineSnapshot) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.snapshot = snap
}

// SetRule 设置单条规则
func (s *Snapshot) SetRule(code string, rule *algorithm.CompiledRule) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.snapshot.Rules[code] = rule
}

// RemoveRule 移除单条规则
func (s *Snapshot) RemoveRule(code string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.snapshot.Rules, code)
}

// RuleCount 获取已加载规则数
func (s *Snapshot) RuleCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.snapshot.Rules)
}

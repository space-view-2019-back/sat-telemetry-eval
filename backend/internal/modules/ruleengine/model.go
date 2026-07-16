package ruleengine

import (
	"time"

	"sat-telemetry-eval/backend/internal/modules/ruleengine/algorithm"
)

// ==================== 数据库模型 ====================

// RuleSet 规则集
type RuleSet struct {
	ID               int64                  `json:"id" db:"id"`
	Code             string                 `json:"code" db:"code"`
	Name             string                 `json:"name" db:"name"`
	AlgorithmCode    algorithm.AlgorithmCode `json:"algorithm_code" db:"algorithm_code"`
	RuleType         string                 `json:"rule_type" db:"rule_type"`
	TargetObject     string                 `json:"target_object" db:"target_object"`
	ConsecutiveCount int                    `json:"consecutive_count" db:"consecutive_count"`
	CurrentVersion   int64                  `json:"current_version" db:"current_version"`
	Status           string                 `json:"status" db:"status"`
	CreatedAt        time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time              `json:"updated_at" db:"updated_at"`
}

// RuleVersion 规则版本
type RuleVersion struct {
	ID          int64     `json:"id" db:"id"`
	RuleSetID   int64     `json:"rule_set_id" db:"rule_set_id"`
	Version     int64     `json:"version" db:"version"`
	Definition  string    `json:"definition" db:"definition"`
	GeneratedJS string    `json:"generated_js" db:"generated_js"`
	Checksum    string    `json:"checksum" db:"checksum"`
	Status      string    `json:"status" db:"status"`
	CreatedBy   string    `json:"created_by" db:"created_by"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

// RuleSetStatus 规则集状态
type RuleSetStatus string

const (
	RuleSetStatusDisabled RuleSetStatus = "DISABLED"
	RuleSetStatusEnabled  RuleSetStatus = "ENABLED"
)

// RuleVersionStatus 规则版本状态
type RuleVersionStatus string

const (
	RuleVersionStatusDraft     RuleVersionStatus = "DRAFT"
	RuleVersionStatusValidated RuleVersionStatus = "VALIDATED"
	RuleVersionStatusPublished RuleVersionStatus = "PUBLISHED"
	RuleVersionStatusArchived  RuleVersionStatus = "ARCHIVED"
)

// ConditionGroup 条件组合
type ConditionGroup struct {
	ID           int64     `json:"id" db:"id"`
	Code         string    `json:"code" db:"code"`
	Name         string    `json:"name" db:"name"`
	RuleType     string    `json:"rule_type" db:"rule_type"`
	TargetObject string    `json:"target_object" db:"target_object"`
	Expression   string    `json:"expression" db:"expression"` // JSONB
	Status       string    `json:"status" db:"status"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

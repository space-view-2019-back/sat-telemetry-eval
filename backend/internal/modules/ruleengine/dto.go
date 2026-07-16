package ruleengine

import (
	"sat-telemetry-eval/backend/internal/modules/ruleengine/algorithm"
)

// ==================== API 数据传输对象 ====================

// RuleSetResponse 规则集响应
type RuleSetResponse struct {
	ID               int64                  `json:"id"`
	Code             string                 `json:"code"`
	Name             string                 `json:"name"`
	AlgorithmCode    algorithm.AlgorithmCode `json:"algorithm_code"`
	RuleType         string                 `json:"rule_type"`
	TargetObject     string                 `json:"target_object"`
	ConsecutiveCount int                    `json:"consecutive_count"`
	CurrentVersion   int64                  `json:"current_version"`
	Status           string                 `json:"status"`
	CreatedAt        int64                  `json:"created_at"`
	UpdatedAt        int64                  `json:"updated_at"`
	ParamCodes       string                 `json:"param_codes"`    // 关联参数代号
	VersionCount     int64                  `json:"version_count"`  // 版本总数
}

// RuleSetListRequest 规则集列表请求
type RuleSetListRequest struct {
	AlgorithmCode string `form:"algorithm_code" binding:"omitempty"`
	Status        string `form:"status" binding:"omitempty,oneof=DISABLED ENABLED"`
	Page          int    `form:"page" binding:"omitempty,min=1" default:"1"`
	PageSize      int    `form:"page_size" binding:"omitempty,min=1,max=100" default:"20"`
}

// RuleSetListResponse 规则集列表响应
type RuleSetListResponse struct {
	List  []*RuleSetResponse `json:"list"`
	Total int64              `json:"total"`
	Page  int                `json:"page"`
	Limit int                `json:"limit"`
}

// RuleSetDetailResponse 规则集详情响应
type RuleSetDetailResponse struct {
	*RuleSetResponse
	Definition  interface{} `json:"definition,omitempty"`
	GeneratedJS string      `json:"generated_js,omitempty"`
}

// SaveDraftRequest 保存草稿请求
type SaveDraftRequest struct {
	Definition       interface{} `json:"definition" binding:"required"`
	RuleType         string      `json:"rule_type"`
	TargetObject     string      `json:"target_object"`
	Name             string      `json:"name"`
	ConsecutiveCount *int        `json:"consecutive_count"`
}

// ValidateRuleResponse 校验规则响应
type ValidateRuleResponse struct {
	Valid  bool     `json:"valid"`
	Errors []string `json:"errors,omitempty"`
}

// TestRuleRequest 测试规则请求
type TestRuleRequest struct {
	Definition interface{}        `json:"definition" binding:"required"`
	TestData   *algorithm.Facts   `json:"test_data" binding:"required"`
}

// TestRuleResponse 测试规则响应
type TestRuleResponse struct {
	Result *algorithm.EvalResult `json:"result"`
}

// PublishRuleRequest 发布规则请求
type PublishRuleRequest struct {
	Version int64 `json:"version"`
}

// RollbackRuleRequest 回滚规则请求
type RollbackRuleRequest struct {
	TargetVersion int64 `json:"target_version" binding:"required"`
}

// RuleVersionResponse 规则版本响应
type RuleVersionResponse struct {
	ID          int64       `json:"id"`
	RuleSetID   int64       `json:"rule_set_id"`
	Version     int64       `json:"version"`
	Definition  interface{} `json:"definition"`
	GeneratedJS string      `json:"generated_js"`
	Checksum    string      `json:"checksum"`
	Status      string      `json:"status"`
	CreatedBy   string      `json:"created_by"`
	CreatedAt   int64       `json:"created_at"`
}

// RuleVersionListRequest 规则版本列表请求
type RuleVersionListRequest struct {
	Page     int `form:"page" binding:"omitempty,min=1" default:"1"`
	PageSize int `form:"page_size" binding:"omitempty,min=1,max=100" default:"20"`
}

// RuleVersionListResponse 规则版本列表响应
type RuleVersionListResponse struct {
	List  []*RuleVersionResponse `json:"list"`
	Total int64                  `json:"total"`
	Page  int                    `json:"page"`
	Limit int                    `json:"limit"`
}

// EvaluateRuleRequest 执行单个规则请求
type EvaluateRuleRequest struct {
	RuleSetCode string          `json:"rule_set_code" binding:"required"`
	Facts       *algorithm.Facts `json:"facts" binding:"required"`
}

// EvaluateRuleResponse 执行单个规则响应
type EvaluateRuleResponse struct {
	Result *algorithm.EvalResult `json:"result"`
}

// EvaluateBatchRequest 批量执行规则请求
type EvaluateBatchRequest struct {
	RuleSetCodes []string        `json:"rule_set_codes" binding:"required,min=1"`
	Facts        *algorithm.Facts `json:"facts" binding:"required"`
}

// EvaluateBatchResponse 批量执行规则响应
type EvaluateBatchResponse struct {
	Results map[string]*algorithm.EvalResult `json:"results"`
}

// ==================== 条件组合 DTO ====================

// ConditionGroupResponse 条件组合响应
type ConditionGroupResponse struct {
	ID           int64                  `json:"id"`
	Code         string                 `json:"code"`
	Name         string                 `json:"name"`
	RuleType     string                 `json:"rule_type"`
	TargetObject string                 `json:"target_object"`
	Expression   interface{}            `json:"expression"`
	Status       string                 `json:"status"`
	CreatedAt    int64                  `json:"created_at"`
	UpdatedAt    int64                  `json:"updated_at"`
}

// ConditionGroupListRequest 条件组合列表请求
type ConditionGroupListRequest struct {
	Status   string `form:"status"`
	Page     int    `form:"page" binding:"omitempty,min=1" default:"1"`
	PageSize int    `form:"page_size" binding:"omitempty,min=1,max=100" default:"20"`
}

// ConditionGroupListResponse 条件组合列表响应
type ConditionGroupListResponse struct {
	List  []*ConditionGroupResponse `json:"list"`
	Total int64                     `json:"total"`
	Page  int                       `json:"page"`
	Limit int                       `json:"limit"`
}

// SaveConditionGroupRequest 保存条件组合请求
type SaveConditionGroupRequest struct {
	Name         string      `json:"name"`
	RuleType     string      `json:"rule_type"`
	TargetObject string      `json:"target_object"`
	Expression   interface{} `json:"expression" binding:"required"`
}

// EvaluateConditionGroupRequest 评估条件组合请求
type EvaluateConditionGroupRequest struct {
	ConditionGroupCode string          `json:"condition_group_code" binding:"required"`
	Facts              *algorithm.Facts `json:"facts" binding:"required"`
}

// EvaluateConditionGroupResponse 评估条件组合响应
type EvaluateConditionGroupResponse struct {
	Result *algorithm.EvalResult `json:"result"`
}

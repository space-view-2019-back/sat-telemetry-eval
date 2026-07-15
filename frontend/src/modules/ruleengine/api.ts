// api.ts - 规则引擎 API 封装

import { request } from '@/platform/request';
import type {
  AlgorithmDefinition,
  RuleSetListRequest,
  RuleSetListResponse,
  RuleSetDetailResponse,
  RuleVersionListRequest,
  RuleVersionListResponse,
  ValidateRuleResponse,
  TestRuleRequest,
  TestRuleResponse,
  EvaluateRuleRequest,
  EvaluateRuleResponse,
  EvaluateBatchRequest,
  EvaluateBatchResponse,
  ConditionGroupListRequest,
  ConditionGroupListResponse,
  ConditionGroupResponse,
  SaveConditionGroupRequest,
  EvaluateConditionGroupRequest,
  EvaluateConditionGroupResponse,
} from './types';

// ==================== 管理接口 ====================

// 获取全部算法定义
export async function getDefinitions() {
  return request<{ data: AlgorithmDefinition[] }>('/api/rule-engine/definitions', {
    method: 'GET',
  });
}

// 获取规则集列表
export async function listRuleSets(params: RuleSetListRequest) {
  return request<RuleSetListResponse>('/api/rule-engine/rule-sets', {
    method: 'GET',
    params,
  });
}

// 获取规则集详情
export async function getRuleSetDetail(code: string) {
  return request<RuleSetDetailResponse>(`/api/rule-engine/rule-sets/${code}`, {
    method: 'GET',
  });
}

// 保存草稿
export async function saveDraft(code: string, data: any) {
  return request<void>(`/api/rule-engine/rule-sets/${code}/draft`, {
    method: 'PUT',
    data,
  });
}

// 校验规则
export async function validateRule(code: string, definition: any) {
  return request<ValidateRuleResponse>(`/api/rule-engine/rule-sets/${code}/validate`, {
    method: 'POST',
    data: { definition },
  });
}

// 测试规则
export async function testRule(code: string, data: TestRuleRequest) {
  return request<TestRuleResponse>(`/api/rule-engine/rule-sets/${code}/test`, {
    method: 'POST',
    data,
  });
}

// 发布规则
export async function publishRule(code: string, version?: number) {
  return request<void>(`/api/rule-engine/rule-sets/${code}/publish`, {
    method: 'POST',
    data: { version },
  });
}

// 回滚规则
export async function rollbackRule(code: string, targetVersion: number) {
  return request<void>(`/api/rule-engine/rule-sets/${code}/rollback`, {
    method: 'POST',
    data: { target_version: targetVersion },
  });
}

// 删除规则集
export async function deleteRuleSet(code: string) {
  return request<void>(`/api/rule-engine/rule-sets/${code}`, {
    method: 'DELETE',
  });
}

// 切换规则集启用/禁用状态
export async function toggleRuleSetStatus(code: string) {
  return request<void>(`/api/rule-engine/rule-sets/${code}/toggle-status`, {
    method: 'POST',
  });
}

// 应用指定版本
export async function applyVersion(code: string, version: number) {
  return request<void>(`/api/rule-engine/rule-sets/${code}/apply-version`, {
    method: 'POST',
    data: { version },
  });
}

// 获取版本历史
export async function listRuleVersions(code: string, params: RuleVersionListRequest) {
  return request<RuleVersionListResponse>(`/api/rule-engine/rule-sets/${code}/versions`, {
    method: 'GET',
    params,
  });
}

// 删除规则版本（仅草稿状态）
export async function deleteRuleVersion(code: string, version: number) {
  return request<void>(`/api/rule-engine/rule-sets/${code}/versions/${version}`, {
    method: 'DELETE',
  });
}

// ==================== 执行接口 ====================

// 执行单个规则
export async function evaluateRule(data: EvaluateRuleRequest) {
  return request<EvaluateRuleResponse>('/api/rule-engine/evaluate', {
    method: 'POST',
    data,
  });
}

// 批量执行规则
export async function evaluateBatch(data: EvaluateBatchRequest) {
  return request<EvaluateBatchResponse>('/api/rule-engine/evaluate/batch', {
    method: 'POST',
    data,
  });
}

// ==================== 条件组合接口 ====================

// 获取条件组合列表
export async function listConditionGroups(params: ConditionGroupListRequest) {
  return request<ConditionGroupListResponse>('/api/rule-engine/condition-groups', {
    method: 'GET',
    params,
  });
}

// 获取条件组合详情
export async function getConditionGroup(code: string) {
  return request<ConditionGroupResponse>(`/api/rule-engine/condition-groups/${code}`, {
    method: 'GET',
  });
}

// 保存条件组合
export async function saveConditionGroup(code: string, data: SaveConditionGroupRequest) {
  return request<void>(`/api/rule-engine/condition-groups/${code}`, {
    method: 'PUT',
    data,
  });
}

// 删除条件组合
export async function deleteConditionGroup(code: string) {
  return request<void>(`/api/rule-engine/condition-groups/${code}`, {
    method: 'DELETE',
  });
}

// 切换条件组合启用/禁用
export async function toggleConditionGroupStatus(code: string) {
  return request<void>(`/api/rule-engine/condition-groups/${code}/toggle-status`, {
    method: 'POST',
  });
}

// 评估条件组合
export async function evaluateConditionGroup(data: EvaluateConditionGroupRequest) {
  return request<EvaluateConditionGroupResponse>('/api/rule-engine/evaluate/condition-group', {
    method: 'POST',
    data,
  });
}

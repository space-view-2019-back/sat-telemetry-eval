// types.ts - 规则引擎类型定义

export interface KVParamMapping {
  param_code: string; // K01, V01 等
  label: string;      // 参数含义说明
  required: boolean;  // 是否必填
}

export interface OutputFormat {
  success: string;
  failure: string;
}

export interface AlgorithmDefinition {
  code: string;
  name: string;
  description: string;
  category: string;
  param_schema: any;
  kv_params?: KVParamMapping[];
  outputFormat?: OutputFormat;
}

export interface RuleSetResponse {
  id: number;
  code: string;
  name: string;
  algorithm_code: string;
  rule_type: string;
  target_object: string;
  current_version: number;
  status: string;
  created_at: number;
  updated_at: number;
}

export interface RuleSetListRequest {
  algorithm_code?: string;
  status?: string;
  page?: number;
  page_size?: number;
}

export interface RuleSetListResponse {
  list: RuleSetResponse[];
  total: number;
  page: number;
  limit: number;
}

export interface RuleSetDetailResponse extends RuleSetResponse {
  definition?: any;
  generated_js?: string;
}

export interface RuleVersionResponse {
  id: number;
  rule_set_id: number;
  version: number;
  definition: any;
  generated_js: string;
  checksum: string;
  status: string;
  created_by: string;
  created_at: number;
}

export interface RuleVersionListRequest {
  page?: number;
  page_size?: number;
}

export interface RuleVersionListResponse {
  list: RuleVersionResponse[];
  total: number;
  page: number;
  limit: number;
}

export interface ValidateRuleResponse {
  valid: boolean;
  errors?: string[];
}

export interface TestRuleRequest {
  definition: any;
  test_data: {
    inputs?: Record<string, any>;
    variables?: Record<string, any>;
    dynamic_values?: Record<string, any>;
    series?: Record<string, any[]>;
    timestamp?: number;
  };
}

export interface TestRuleResponse {
  result: {
    matched: boolean;
    code: string;
    message: string;
    details?: Record<string, any>;
  };
}

export interface EvaluateRuleRequest {
  rule_set_code: string;
  facts: {
    inputs?: Record<string, any>;
    variables?: Record<string, any>;
    dynamic_values?: Record<string, any>;
    series?: Record<string, any[]>;
    timestamp?: number;
  };
}

export interface EvaluateRuleResponse {
  result: {
    matched: boolean;
    code: string;
    message: string;
    details?: Record<string, any>;
  };
}

export interface EvaluateBatchRequest {
  rule_set_codes: string[];
  facts: {
    inputs?: Record<string, any>;
    variables?: Record<string, any>;
    dynamic_values?: Record<string, any>;
    series?: Record<string, any[]>;
    timestamp?: number;
  };
}

export interface EvaluateBatchResponse {
  results: Record<string, {
    matched: boolean;
    code: string;
    message: string;
    details?: Record<string, any>;
  }>;
}

// 算法类别枚举
export enum AlgorithmCategory {
  Count = '计数类',
  Change = '变化类',
  Trend = '趋势类',
  Status = '状态类',
  Threshold = '阈值类',
  Stat = '统计类',
  MultiParam = '多参数计算类',
}

// 规则集状态枚举
export enum RuleSetStatus {
  Disabled = 'DISABLED',
  Enabled = 'ENABLED',
}

// 规则版本状态枚举
export enum RuleVersionStatus {
  Draft = 'DRAFT',
  Validated = 'VALIDATED',
  Published = 'PUBLISHED',
  Archived = 'ARCHIVED',
}

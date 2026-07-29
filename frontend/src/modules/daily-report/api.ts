import { request } from '@/platform/request';
import type { PaginatedResponse } from '../judge/types';
import type { ParamRuleItem } from './types';

// 复用 judge 模块已有的型号/数据版本 API（单一来源，避免重复封装）
export { fetchStyles, fetchDataVersions } from '../judge/api';

/** 参数判读规则列表请求参数 */
export interface ParamRuleListParams {
  /** 型号编码，如 KT_4_B_JD（定位子数据源） */
  styleCode: string;
  /** 数据版本（卫星/型号级 GUID），强烈建议传，否则双份数据翻倍 */
  parentGUID?: string;
  page: number;
  pageSize: number;
  /** 匹配参数代号/参数名/指令代号/指令名/判据号 */
  keyword?: string;
}

/** 获取参数视角判读规则列表（B_JUDGE_ITEM 按参数维度聚合） */
export async function fetchParamRules(params: ParamRuleListParams) {
  return request<PaginatedResponse<ParamRuleItem>>('/api/judge/param-rules', {
    method: 'GET',
    params,
  });
}

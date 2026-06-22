// api.ts - 模块所有 HTTP 请求封装
// 调用 platform 提供的请求层

import { request } from '@/platform/request';
import type { AuditLogDTO, AuditLogQueryDTO } from './types';

// 查询审计日志列表
export async function queryAuditLogs(params: AuditLogQueryDTO) {
  return request<{
    items: AuditLogDTO[];
    total: number;
    page: number;
    pageSize: number;
  }>('/api/audit/logs', {
    method: 'GET',
    params,
  });
}

// 获取审计日志详情
export async function getAuditLog(id: string) {
  return request<AuditLogDTO>(`/api/audit/logs/${id}`, {
    method: 'GET',
  });
}

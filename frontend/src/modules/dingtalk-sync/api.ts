// api.ts - 钉钉同步模块 HTTP 请求封装

import { request } from '@/platform/request';

// 部门类型
export interface Department {
  id: number;
  ding_dept_id: number;
  name: string;
  parent_ding_dept_id: number;
  parent_id?: number;
  level: number;
  order_num: number;
  status: number;
  created_at: number;
  updated_at: number;
}

// 同步日志类型
export interface SyncLog {
  id: number;
  sync_type: string;
  status: string;
  start_at: number;
  end_at?: number;
  total_departments: number;
  synced_departments: number;
  failed_departments: number;
  total_users: number;
  synced_users: number;
  failed_users: number;
  deactivated_users: number;
  error_message?: string;
  details?: string;
  created_at: number;
}

// 同步状态类型
export interface SyncStatus {
  is_running: boolean;
  last_sync_at?: number;
  last_sync_status: string;
}

// 同步日志列表请求
export interface SyncLogListRequest {
  sync_type?: string;
  status?: string;
  page?: number;
  page_size?: number;
}

// 同步日志列表响应
export interface SyncLogListResponse {
  list: SyncLog[];
  total: number;
  page: number;
  limit: number;
}

// 手动触发同步
export async function triggerSync() {
  return request<SyncLog>('/api/dingtalk-sync/trigger', {
    method: 'POST',
  });
}

// 获取同步状态
export async function getSyncStatus() {
  return request<SyncStatus>('/api/dingtalk-sync/status', {
    method: 'GET',
  });
}

// 获取同步日志列表
export async function getSyncLogs(params: SyncLogListRequest) {
  return request<SyncLogListResponse>('/api/dingtalk-sync/logs', {
    method: 'GET',
    params,
  });
}

// 获取部门列表
export async function getDepartments() {
  return request<Department[]>('/api/dingtalk-sync/departments', {
    method: 'GET',
  });
}

// 获取用户所属部门
export async function getUserDepartments(userId: number) {
  return request<Department[]>(`/api/dingtalk-sync/users/${userId}/departments`, {
    method: 'GET',
  });
}

// 手动触发离职用户处理
export async function deactivateInactiveUsers() {
  return request<{ message: string }>('/api/dingtalk-sync/deactivate-inactive', {
    method: 'POST',
  });
}

// api.ts - 模块所有 HTTP 请求封装
// 调用 platform 提供的请求层

import { request } from '@/platform/request';
import type { UserResponse, UserListRequest, UserListResponse, CreateUserRequest, UpdateUserRequest, ResetPasswordRequest } from './types';

// 查询用户列表
export async function queryUsers(params: UserListRequest) {
  return request<UserListResponse>('/api/users', {
    method: 'GET',
    params,
  });
}

// 获取用户详情
export async function getUser(id: number) {
  return request<UserResponse>(`/api/users/${id}`, {
    method: 'GET',
  });
}

// 创建用户
export async function createUser(data: CreateUserRequest) {
  return request<UserResponse>('/api/users', {
    method: 'POST',
    data,
  });
}

// 更新用户
export async function updateUser(id: number, data: UpdateUserRequest) {
  return request<UserResponse>(`/api/users/${id}`, {
    method: 'PUT',
    data,
  });
}

// 删除用户
export async function deleteUser(id: number) {
  return request<void>(`/api/users/${id}`, {
    method: 'DELETE',
  });
}

// 重置密码
export async function resetPassword(id: number, data: ResetPasswordRequest) {
  return request<void>(`/api/users/${id}/reset-password`, {
    method: 'POST',
    data,
  });
}

// 切换用户状态（启用/禁用）
export async function toggleUserStatus(id: number, status: number) {
  return request<UserResponse>(`/api/users/${id}/status`, {
    method: 'PATCH',
    data: { status },
  });
}

// 同步用户的钉钉信息
export async function syncDingInfo(id: number) {
  return request<UserResponse>(`/api/users/${id}/sync-dinginfo`, {
    method: 'POST',
  });
}

// 修改手机号并同步钉钉信息
export async function updatePhone(id: number, phone: string) {
  return request<UserResponse>(`/api/users/${id}/phone`, {
    method: 'PATCH',
    data: { phone },
  });
}

// api.ts - 模块所有 HTTP 请求封装
// 调用 platform 提供的请求层

import { request } from '@/platform/request';
import type { ArchiveDTO, ArchiveQueryDTO } from './types';

// 查询归档列表
export async function queryArchives(params: ArchiveQueryDTO) {
  return request<{
    items: ArchiveDTO[];
    total: number;
    page: number;
    pageSize: number;
  }>('/api/archive/archives', {
    method: 'GET',
    params,
  });
}

// 获取归档详情
export async function getArchive(id: string) {
  return request<ArchiveDTO>(`/api/archive/archives/${id}`, {
    method: 'GET',
  });
}

// 创建归档
export async function createArchive(data: CreateArchiveDTO) {
  return request<ArchiveDTO>('/api/archive/archives', {
    method: 'POST',
    data,
  });
}

// 删除归档
export async function deleteArchive(id: string) {
  return request<void>(`/api/archive/archives/${id}`, {
    method: 'DELETE',
  });
}

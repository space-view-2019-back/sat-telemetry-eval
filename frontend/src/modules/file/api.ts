// api.ts - 模块所有 HTTP 请求封装
// 调用 platform 提供的请求层

import { request } from '@/platform/request';
import type { FileDTO, FileQueryDTO } from './types';

// 查询文件列表
export async function queryFiles(params: FileQueryDTO) {
  return request<{
    items: FileDTO[];
    total: number;
    page: number;
    pageSize: number;
  }>('/api/file/files', {
    method: 'GET',
    params,
  });
}

// 上传文件
export async function uploadFile(data: FormData) {
  return request<FileDTO>('/api/file/files/upload', {
    method: 'POST',
    data,
    requestType: 'form',
  });
}

// 下载文件
export async function downloadFile(id: string) {
  return request<Blob>(`/api/file/files/${id}/download`, {
    method: 'GET',
    responseType: 'blob',
  });
}

// 预览文件
export async function previewFile(id: string) {
  return request<{ url: string }>(`/api/file/files/${id}/preview`, {
    method: 'GET',
  });
}

// 删除文件
export async function deleteFile(id: string) {
  return request<void>(`/api/file/files/${id}`, {
    method: 'DELETE',
  });
}

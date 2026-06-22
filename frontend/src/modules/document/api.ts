// api.ts - 模块所有 HTTP 请求封装
// 调用 platform 提供的请求层

import { request } from '@/platform/request';
import type {
  DocumentDTO,
  DocumentQueryDTO,
  CreateDocumentDTO,
  UpdateDocumentDTO,
} from './types';

// 查询文档列表
export async function queryDocuments(params: DocumentQueryDTO) {
  return request<{
    items: DocumentDTO[];
    total: number;
    page: number;
    pageSize: number;
  }>('/api/document/documents', {
    method: 'GET',
    params,
  });
}

// 获取文档详情
export async function getDocument(id: string) {
  return request<DocumentDTO>(`/api/document/documents/${id}`, {
    method: 'GET',
  });
}

// 创建文档
export async function createDocument(data: CreateDocumentDTO) {
  return request<DocumentDTO>('/api/document/documents', {
    method: 'POST',
    data,
  });
}

// 更新文档
export async function updateDocument(id: string, data: UpdateDocumentDTO) {
  return request<DocumentDTO>(`/api/document/documents/${id}`, {
    method: 'PATCH',
    data,
  });
}

// 删除文档
export async function deleteDocument(id: string) {
  return request<void>(`/api/document/documents/${id}`, {
    method: 'DELETE',
  });
}

// 生成文档
export async function generateDocument(id: string) {
  return request<void>(`/api/document/documents/${id}/generate`, {
    method: 'POST',
  });
}

// 归档文档
export async function archiveDocument(id: string) {
  return request<void>(`/api/document/documents/${id}/archive`, {
    method: 'POST',
  });
}

// 获取文档版本列表
export async function getDocumentVersions(id: string) {
  return request<DocumentVersionDTO[]>(`/api/document/documents/${id}/versions`, {
    method: 'GET',
  });
}

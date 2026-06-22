// api.ts - 模块所有 HTTP 请求封装
// 调用 platform 提供的请求层

import { request } from '@/platform/request';
import type { TemplateDTO, TemplateQueryDTO, CreateTemplateDTO, UpdateTemplateDTO } from './types';

// 查询模板列表
export async function queryTemplates(params: TemplateQueryDTO) {
  return request<{
    items: TemplateDTO[];
    total: number;
    page: number;
    pageSize: number;
  }>('/api/template/document-templates', {
    method: 'GET',
    params,
  });
}

// 创建模板
export async function createTemplate(data: CreateTemplateDTO) {
  return request<TemplateDTO>('/api/template/document-templates', {
    method: 'POST',
    data,
  });
}

// 更新模板
export async function updateTemplate(id: string, data: UpdateTemplateDTO) {
  return request<TemplateDTO>(`/api/template/document-templates/${id}`, {
    method: 'PATCH',
    data,
  });
}

// 删除模板
export async function deleteTemplate(id: string) {
  return request<void>(`/api/template/document-templates/${id}`, {
    method: 'DELETE',
  });
}

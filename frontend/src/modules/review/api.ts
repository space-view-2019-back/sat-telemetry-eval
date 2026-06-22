// api.ts - 模块所有 HTTP 请求封装
// 调用 platform 提供的请求层

import { request } from '@/platform/request';
import type { ReviewDTO, ReviewQueryDTO, SubmitReviewDTO } from './types';

// 查询审核列表
export async function queryReviews(params: ReviewQueryDTO) {
  return request<{
    items: ReviewDTO[];
    total: number;
    page: number;
    pageSize: number;
  }>('/api/review/reviews', {
    method: 'GET',
    params,
  });
}

// 获取审核详情
export async function getReview(id: string) {
  return request<ReviewDTO>(`/api/review/reviews/${id}`, {
    method: 'GET',
  });
}

// 提交审核
export async function submitReview(id: string, data: SubmitReviewDTO) {
  return request<ReviewDTO>(`/api/review/reviews/${id}/submit`, {
    method: 'POST',
    data,
  });
}

// 审核通过
export async function approveReview(id: string) {
  return request<void>(`/api/review/reviews/${id}/approve`, {
    method: 'POST',
  });
}

// 审核驳回
export async function rejectReview(id: string, reason: string) {
  return request<void>(`/api/review/reviews/${id}/reject`, {
    method: 'POST',
    data: { reason },
  });
}

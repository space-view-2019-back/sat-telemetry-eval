// api.ts - 消息中心模块 HTTP 请求封装

import { request } from '@/platform/request';

// 机器人类型
export interface DingTalkRobot {
  id: number;
  name: string;
  webhook_url: string;
  sign_key: string;
  status: number; // 1:启用 0:禁用
  created_at: number;
  updated_at: number;
}

// 消息类型
export interface DingTalkMessage {
  id: number;
  robot_id: number;
  robot_name: string;
  title: string;
  content: string;
  status: string; // pending/sending/sent/failed
  send_at?: number;
  error_message?: string;
  created_at: number;
}

// 创建/更新机器人请求
export interface RobotRequest {
  name: string;
  webhook_url: string;
  sign_key: string;
}

// 更新状态请求
export interface RobotStatusRequest {
  status: number;
}

// 消息列表请求
export interface MessageListRequest {
  robot_id?: number;
  status?: string;
  page?: number;
  page_size?: number;
}

// 消息列表响应
export interface MessageListResponse {
  list: DingTalkMessage[];
  total: number;
  page: number;
  limit: number;
}

// 批量模拟响应
export interface BulkSimulateResponse {
  total: number;
  queued_count: number;
  message: string;
}

// --- 机器人 API ---

export async function getRobots() {
  return request<DingTalkRobot[]>('/api/message-center/robots', {
    method: 'GET',
  });
}

export async function getRobot(id: number) {
  return request<DingTalkRobot>(`/api/message-center/robots/${id}`, {
    method: 'GET',
  });
}

export async function createRobot(data: RobotRequest) {
  return request<DingTalkRobot>('/api/message-center/robots', {
    method: 'POST',
    data,
  });
}

export async function updateRobot(id: number, data: RobotRequest) {
  return request<DingTalkRobot>(`/api/message-center/robots/${id}`, {
    method: 'PUT',
    data,
  });
}

export async function updateRobotStatus(id: number, data: RobotStatusRequest) {
  return request<void>(`/api/message-center/robots/${id}/status`, {
    method: 'PUT',
    data,
  });
}

export async function deleteRobot(id: number) {
  return request<void>(`/api/message-center/robots/${id}`, {
    method: 'DELETE',
  });
}

export async function testRobot(id: number) {
  return request<void>(`/api/message-center/robots/${id}/test`, {
    method: 'POST',
  });
}

// --- 消息 API ---

export async function getMessages(params: MessageListRequest) {
  return request<MessageListResponse>('/api/message-center/messages', {
    method: 'GET',
    params,
  });
}

// --- 批量模拟 ---

export async function bulkSimulate(count: number = 300) {
  return request<BulkSimulateResponse>(`/api/message-center/simulate?count=${count}`, {
    method: 'POST',
  });
}

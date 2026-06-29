import { request } from '@/platform/request';
import type { SatelliteGroupNode } from './types';

// 获取授权卫星分组
export async function fetchAuthedSatellites() {
  return request<SatelliteGroupNode[]>('/api/satellite/authed-satellites');
}

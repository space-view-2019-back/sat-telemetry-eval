import { request } from '@/platform/request';
import type { ParamGroupRes } from './types';

// 获取参数包分组
export async function fetchParamGroups(satelliteIds: string[], pkg: boolean = true) {
  return request<ParamGroupRes[]>('/api/telemetry/param-groups', {
    method: 'POST',
    data: { satelliteIds, pkg },
  });
}

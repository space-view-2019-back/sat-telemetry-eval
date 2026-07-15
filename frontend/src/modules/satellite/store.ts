import { create } from 'zustand';
import { devtools } from 'zustand/middleware';
import type { SatelliteGroupNode } from './types';
import { fetchAuthedSatellites } from './api';

// localStorage 缓存 key
const CACHE_KEY_IDS = 'ait_selected_sat_ids';
const CACHE_KEY_GROUPS = 'ait_satellite_groups';

function readCache<T>(key: string, fallback: T): T {
  try {
    const raw = localStorage.getItem(key);
    return raw ? JSON.parse(raw) : fallback;
  } catch {
    return fallback;
  }
}

function writeCache(key: string, value: unknown): void {
  try {
    localStorage.setItem(key, JSON.stringify(value));
  } catch {
    // localStorage 满或不可用，静默忽略
  }
}

interface SatelliteState {
  satelliteGroups: SatelliteGroupNode[];
  selectedSatelliteIds: string[][];
  satelliteNameMap: Record<string, string>;
  loading: boolean;
  error: string | null;
  fetchSatelliteGroups: () => Promise<void>;
  setSelectedSatelliteIds: (ids: string[][]) => void;
}

// 从树形结构构建 ID -> 名称映射
const buildSatelliteNameMap = (nodes: SatelliteGroupNode[]): Record<string, string> => {
  const map: Record<string, string> = {};
  const traverse = (nodeList: SatelliteGroupNode[]) => {
    nodeList.forEach(node => {
      map[node.value] = node.label;
      if (node.children) {
        traverse(node.children);
      }
    });
  };
  traverse(nodes);
  return map;
};

// 从 localStorage 恢复初始值
const cachedIds = readCache<string[][]>(CACHE_KEY_IDS, []);
const cachedGroups = readCache<SatelliteGroupNode[]>(CACHE_KEY_GROUPS, []);
const cachedNameMap = cachedGroups.length > 0 ? buildSatelliteNameMap(cachedGroups) : {};

export const useSatelliteStore = create<SatelliteState>()(
  devtools(
    (set) => ({
      satelliteGroups: cachedGroups,
      selectedSatelliteIds: cachedIds,
      satelliteNameMap: cachedNameMap,
      loading: false,
      error: null,
      fetchSatelliteGroups: async () => {
        set({ loading: true, error: null });
        try {
          const data = await fetchAuthedSatellites();
          const nameMap = buildSatelliteNameMap(data);
          set({ satelliteGroups: data, satelliteNameMap: nameMap, loading: false });
          writeCache(CACHE_KEY_GROUPS, data);
        } catch (error) {
          const message = error instanceof Error ? error.message : '加载卫星数据失败';
          set({ loading: false, error: message });
        }
      },
      setSelectedSatelliteIds: (ids) => {
        writeCache(CACHE_KEY_IDS, ids);
        set({ selectedSatelliteIds: ids });
      },
    }),
    { name: 'SatelliteStore' },
  ),
);

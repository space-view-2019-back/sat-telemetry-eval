import { create } from 'zustand';
import { devtools } from 'zustand/middleware';
import type { SatelliteGroupNode } from './types';
import { fetchAuthedSatellites } from './api';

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

export const useSatelliteStore = create<SatelliteState>()(
  devtools(
    (set) => ({
      satelliteGroups: [],
      selectedSatelliteIds: [],
      satelliteNameMap: {},
      loading: false,
      error: null,
      fetchSatelliteGroups: async () => {
        set({ loading: true, error: null });
        try {
          const data = await fetchAuthedSatellites();
          const nameMap = buildSatelliteNameMap(data);
          set({ satelliteGroups: data, satelliteNameMap: nameMap, loading: false });
        } catch (error) {
          const message = error instanceof Error ? error.message : '加载卫星数据失败';
          set({ loading: false, error: message });
        }
      },
      setSelectedSatelliteIds: (ids) => set({ selectedSatelliteIds: ids }),
    }),
    { name: 'SatelliteStore' },
  ),
);

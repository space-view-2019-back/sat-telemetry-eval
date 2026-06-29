import { create } from 'zustand';
import type { SatelliteGroupNode } from './types';
import { fetchAuthedSatellites } from './api';

interface SatelliteState {
  satelliteGroups: SatelliteGroupNode[];
  selectedSatelliteIds: string[][];
  loading: boolean;
  error: string | null;
  fetchSatelliteGroups: () => Promise<void>;
  setSelectedSatelliteIds: (ids: string[][]) => void;
}

export const useSatelliteStore = create<SatelliteState>((set) => ({
  satelliteGroups: [],
  selectedSatelliteIds: [],
  loading: false,
  error: null,
  fetchSatelliteGroups: async () => {
    set({ loading: true, error: null });
    try {
      const data = await fetchAuthedSatellites();
      set({ satelliteGroups: data, loading: false });
    } catch (error) {
      const message = error instanceof Error ? error.message : '加载卫星数据失败';
      set({ loading: false, error: message });
    }
  },
  setSelectedSatelliteIds: (ids) => set({ selectedSatelliteIds: ids }),
}));

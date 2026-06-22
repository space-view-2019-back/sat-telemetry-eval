// store.ts - 模块状态管理

import { create } from 'zustand';

interface ArchiveState {
  selectedArchiveId: string | null;
  setSelectedArchiveId: (id: string | null) => void;
}

export const useArchiveStore = create<ArchiveState>((set) => ({
  selectedArchiveId: null,
  setSelectedArchiveId: (id) => set({ selectedArchiveId: id }),
}));

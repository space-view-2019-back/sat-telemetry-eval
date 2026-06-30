// store.ts - 模块状态管理

import { create } from 'zustand';
import { devtools } from 'zustand/middleware';

interface ArchiveState {
  selectedArchiveId: string | null;
  setSelectedArchiveId: (id: string | null) => void;
}

export const useArchiveStore = create<ArchiveState>()(
  devtools(
    (set) => ({
      selectedArchiveId: null,
      setSelectedArchiveId: (id) => set({ selectedArchiveId: id }),
    }),
    { name: 'ArchiveStore' },
  ),
);

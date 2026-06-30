// store.ts - 模块状态管理

import { create } from 'zustand';
import { devtools } from 'zustand/middleware';

interface AuditState {
  selectedLogId: string | null;
  setSelectedLogId: (id: string | null) => void;
}

export const useAuditStore = create<AuditState>()(
  devtools(
    (set) => ({
      selectedLogId: null,
      setSelectedLogId: (id) => set({ selectedLogId: id }),
    }),
    { name: 'AuditStore' },
  ),
);

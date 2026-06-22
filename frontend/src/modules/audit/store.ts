// store.ts - 模块状态管理

import { create } from 'zustand';

interface AuditState {
  selectedLogId: string | null;
  setSelectedLogId: (id: string | null) => void;
}

export const useAuditStore = create<AuditState>((set) => ({
  selectedLogId: null,
  setSelectedLogId: (id) => set({ selectedLogId: id }),
}));

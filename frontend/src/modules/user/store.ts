// store.ts - 模块状态管理

import { create } from 'zustand';
import { devtools } from 'zustand/middleware';

interface UserState {
  selectedUserIds: string[];
  setSelectedUserIds: (ids: string[]) => void;
  clearSelection: () => void;
}

export const useUserStore = create<UserState>()(
  devtools(
    (set) => ({
      selectedUserIds: [],
      setSelectedUserIds: (ids) => set({ selectedUserIds: ids }),
      clearSelection: () => set({ selectedUserIds: [] }),
    }),
    { name: 'UserStore' },
  ),
);

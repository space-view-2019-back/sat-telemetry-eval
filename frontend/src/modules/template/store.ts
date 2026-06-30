// store.ts - 模块状态管理

import { create } from 'zustand';
import { devtools } from 'zustand/middleware';

interface TemplateState {
  selectedTemplateId: string | null;
  setSelectedTemplateId: (id: string | null) => void;
}

export const useTemplateStore = create<TemplateState>()(
  devtools(
    (set) => ({
      selectedTemplateId: null,
      setSelectedTemplateId: (id) => set({ selectedTemplateId: id }),
    }),
    { name: 'TemplateStore' },
  ),
);

// store.ts - 模块状态管理

import { create } from 'zustand';
import { devtools } from 'zustand/middleware';

interface ReviewState {
  selectedReviewId: string | null;
  setSelectedReviewId: (id: string | null) => void;
}

export const useReviewStore = create<ReviewState>()(
  devtools(
    (set) => ({
      selectedReviewId: null,
      setSelectedReviewId: (id) => set({ selectedReviewId: id }),
    }),
    { name: 'ReviewStore' },
  ),
);

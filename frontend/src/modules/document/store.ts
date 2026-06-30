// store.ts - 模块状态管理

import { create } from 'zustand';
import { devtools } from 'zustand/middleware';

interface DocumentState {
  selectedDocumentId: string | null;
  setSelectedDocumentId: (id: string | null) => void;
  documentListRefreshKey: number;
  refreshDocumentList: () => void;
}

export const useDocumentStore = create<DocumentState>()(
  devtools(
    (set) => ({
      selectedDocumentId: null,
      setSelectedDocumentId: (id) => set({ selectedDocumentId: id }),
      documentListRefreshKey: 0,
      refreshDocumentList: () =>
        set((state) => ({ documentListRefreshKey: state.documentListRefreshKey + 1 })),
    }),
    { name: 'DocumentStore' },
  ),
);

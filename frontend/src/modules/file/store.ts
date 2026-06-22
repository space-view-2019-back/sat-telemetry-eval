// store.ts - 模块状态管理

import { create } from 'zustand';

interface FileState {
  uploadProgress: Record<string, number>;
  setUploadProgress: (fileId: string, progress: number) => void;
  clearProgress: (fileId: string) => void;
}

export const useFileStore = create<FileState>((set) => ({
  uploadProgress: {},
  setUploadProgress: (fileId, progress) =>
    set((state) => ({
      uploadProgress: { ...state.uploadProgress, [fileId]: progress },
    })),
  clearProgress: (fileId) =>
    set((state) => {
      const newProgress = { ...state.uploadProgress };
      delete newProgress[fileId];
      return { uploadProgress: newProgress };
    }),
}));

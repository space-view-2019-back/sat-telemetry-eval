// types.ts - DTO、领域模型、枚举

export enum FileStatus {
  Uploading = 'uploading',
  Ready = 'ready',
  Processing = 'processing',
  Error = 'error',
}

export interface FileDTO {
  id: string;
  name: string;
  size: number;
  type: string;
  status: FileStatus;
  url: string;
  createdAt: string;
  updatedAt: string;
}

export interface FileQueryDTO {
  page: number;
  pageSize: number;
  name?: string;
  status?: FileStatus;
}

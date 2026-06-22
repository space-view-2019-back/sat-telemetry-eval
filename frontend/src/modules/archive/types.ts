// types.ts - DTO、领域模型、枚举

export enum ArchiveStatus {
  Active = 'active',
  Closed = 'closed',
}

export interface ArchiveDTO {
  id: string;
  name: string;
  documentCount: number;
  status: ArchiveStatus;
  createdAt: string;
  updatedAt: string;
}

export interface ArchiveQueryDTO {
  page: number;
  pageSize: number;
  name?: string;
  status?: ArchiveStatus;
}

export interface CreateArchiveDTO {
  name: string;
  documentIds: string[];
}

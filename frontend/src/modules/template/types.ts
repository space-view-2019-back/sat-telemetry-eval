// types.ts - DTO、领域模型、枚举

export enum TemplateStatus {
  Draft = 'draft',
  Active = 'active',
  Archived = 'archived',
}

export interface TemplateDTO {
  id: string;
  name: string;
  content: string;
  status: TemplateStatus;
  createdAt: string;
  updatedAt: string;
}

export interface TemplateQueryDTO {
  page: number;
  pageSize: number;
  name?: string;
  status?: TemplateStatus;
}

export interface CreateTemplateDTO {
  name: string;
  content: string;
}

export interface UpdateTemplateDTO {
  name?: string;
  content?: string;
  status?: TemplateStatus;
}

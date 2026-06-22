// types.ts - DTO、领域模型、枚举

export enum DocumentStatus {
  Draft = 'draft',
  Generated = 'generated',
  Reviewing = 'reviewing',
  Approved = 'approved',
  Archived = 'archived',
}

export interface DocumentDTO {
  id: string;
  title: string;
  status: DocumentStatus;
  templateId: string;
  createdAt: string;
  updatedAt: string;
}

export interface DocumentVersionDTO {
  id: string;
  documentId: string;
  version: number;
  content: string;
  createdAt: string;
}

export interface DocumentQueryDTO {
  page: number;
  pageSize: number;
  title?: string;
  status?: DocumentStatus;
  templateId?: string;
}

export interface CreateDocumentDTO {
  title: string;
  templateId: string;
}

export interface UpdateDocumentDTO {
  title?: string;
  status?: DocumentStatus;
}

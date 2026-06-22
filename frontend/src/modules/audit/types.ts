// types.ts - DTO、领域模型、枚举

export enum AuditAction {
  Login = 'login',
  Logout = 'logout',
  Create = 'create',
  Update = 'update',
  Delete = 'delete',
  Archive = 'archive',
  Review = 'review',
}

export interface AuditLogDTO {
  id: string;
  userId: string;
  username: string;
  action: AuditAction;
  module: string;
  resourceId: string;
  resourceName: string;
  details: string;
  ip: string;
  createdAt: string;
}

export interface AuditLogQueryDTO {
  page: number;
  pageSize: number;
  userId?: string;
  action?: AuditAction;
  module?: string;
  startDate?: string;
  endDate?: string;
}

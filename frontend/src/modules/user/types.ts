// types.ts - DTO、领域模型、枚举

export enum UserStatus {
  Active = 1, // 正常
  Inactive = 0, // 禁用
}

export interface UserResponse {
  id: number;
  username: string;
  email?: string;
  phone?: string;
  real_name?: string;
  avatar?: string;
  ding_id?: string;
  status: number;
  last_login_at?: number;
  last_login_ip?: string;
  created_at: number;
  updated_at: number;
  departments?: string[]; // 用户所属部门名称列表
}

export interface UserListRequest {
  keyword?: string;
  status?: number;
  page?: number;
  page_size?: number;
}

export interface UserListResponse {
  list: UserResponse[];
  total: number;
  page: number;
  limit: number;
}

export interface CreateUserRequest {
  username: string;
  password: string;
  email?: string;
  phone?: string;
  real_name?: string;
  avatar?: string;
  status?: number;
}

export interface UpdateUserRequest {
  email?: string;
  phone?: string;
  real_name?: string;
  avatar?: string;
  status?: number;
}

export interface ResetPasswordRequest {
  new_password: string;
}

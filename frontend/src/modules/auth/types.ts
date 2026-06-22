// types.ts - DTO、领域模型、枚举

export interface LoginDTO {
  username: string;
  password: string;
}

export interface RefreshTokenDTO {
  refreshToken: string;
}

export interface LoginResult {
  accessToken: string;
  refreshToken: string;
  user: UserInfo;
}

export interface UserInfo {
  id: string;
  username: string;
  name: string;
  role: string;
}

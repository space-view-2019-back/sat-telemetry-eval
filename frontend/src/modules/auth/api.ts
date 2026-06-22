// 登录请求参数
export interface LoginParams {
  username: string;
  password: string;
  captcha_id: string;
  captcha_code: string;
}

// 登录响应
export interface LoginResult {
  token: string;
  user: {
    id: number;
    username: string;
    real_name: string;
    avatar: string;
    status: number;
  };
  expires_in: number;
}

// 验证码响应
export interface CaptchaResult {
  captcha_id: string;
  captcha_image: string;
}

// 钉钉登录请求
export interface DingTalkLoginParams {
  code: string;
  state?: string;
}

// 基础请求函数
async function fetchAPI<T>(url: string, options: RequestInit = {}): Promise<T> {
  const response = await fetch(url, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      ...options.headers,
    },
  });

  if (!response.ok) {
    const errorData = await response.json().catch(() => ({}));
    throw new Error(errorData.error || `HTTP error! status: ${response.status}`);
  }

  return response.json();
}

/**
 * 账号密码登录
 */
export async function login(params: LoginParams): Promise<LoginResult> {
  return fetchAPI<LoginResult>('/api/auth/login', {
    method: 'POST',
    body: JSON.stringify(params),
  });
}

/**
 * 获取验证码
 */
export async function getCaptcha(): Promise<CaptchaResult> {
  return fetchAPI<CaptchaResult>('/api/auth/captcha', {
    method: 'GET',
  });
}

/**
 * 钉钉登录
 */
export async function dingtalkLogin(params: DingTalkLoginParams): Promise<LoginResult> {
  return fetchAPI<LoginResult>('/api/auth/dingtalk/login', {
    method: 'POST',
    body: JSON.stringify(params),
  });
}

/**
 * 退出登录
 */
export async function logout(): Promise<void> {
  return fetchAPI<void>('/api/auth/logout', {
    method: 'POST',
  });
}

/**
 * 游客登录
 */
export async function guestLogin(): Promise<LoginResult> {
  return fetchAPI<LoginResult>('/api/auth/guest-login', {
    method: 'POST',
  });
}

/**
 * 获取钉钉登录URL
 */
export async function getDingTalkLoginURL(): Promise<{ login_url: string }> {
  // 获取当前页面的完整URL作为state参数（后端会将其放入钉钉授权URL的state中）
  const state = window.location.href;
  return fetchAPI<{ login_url: string }>(`/api/auth/dingtalk/login-url?state=${encodeURIComponent(state)}`, {
    method: 'GET',
  });
}

/**
 * 获取当前登录用户信息
 */
export async function getCurrentUser(): Promise<{ user: LoginResult['user'] }> {
  const token = localStorage.getItem('token');
  return fetchAPI<{ user: LoginResult['user'] }>('/api/auth/me', {
    method: 'GET',
    headers: {
      'Authorization': `Bearer ${token}`,
    },
  });
}

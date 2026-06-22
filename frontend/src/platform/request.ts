/**
 * platform/request - 统一请求封装
 * 基于原生 fetch 封装，供各模块 API 调用
 */

export interface RequestOptions {
  method?: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE';
  params?: Record<string, any>;
  data?: Record<string, any>;
  headers?: Record<string, string>;
}

function buildUrl(url: string, params?: Record<string, any>): string {
  if (!params) return url;
  const searchParams = new URLSearchParams();
  Object.entries(params).forEach(([key, value]) => {
    if (value !== undefined && value !== null) {
      searchParams.append(key, String(value));
    }
  });
  const qs = searchParams.toString();
  return qs ? `${url}?${qs}` : url;
}

export async function request<T = any>(url: string, options: RequestOptions = {}): Promise<T> {
  const { method = 'GET', params, data, headers = {} } = options;

  const token = localStorage.getItem('token');
  const fetchUrl = buildUrl(url, method === 'GET' ? params : undefined);

  const fetchOptions: RequestInit = {
    method,
    headers: {
      'Content-Type': 'application/json',
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
      ...headers,
    },
  };

  if (data && method !== 'GET') {
    fetchOptions.body = JSON.stringify(data);
  }

  const response = await fetch(fetchUrl, fetchOptions);

  if (!response.ok) {
    // 401 未授权：token 失效或被禁用，自动跳转登录
    if (response.status === 401) {
      localStorage.removeItem('token');
      localStorage.removeItem('user');
      window.location.href = '/login';
      throw new Error('认证已失效，请重新登录');
    }
    const errorBody = await response.text();
    let errorMsg = `请求失败: ${response.status}`;
    try {
      const errJson = JSON.parse(errorBody);
      errorMsg = errJson.message || errJson.error || errorMsg;
    } catch {}
    throw new Error(errorMsg);
  }

  const contentType = response.headers.get('content-type');
  if (contentType && contentType.includes('application/json')) {
    const json = await response.json();
    // 后端统一返回 { code, message, data } 格式，自动提取 data
    if (json && typeof json === 'object' && 'code' in json && 'data' in json) {
      if (json.code !== 0 && json.code !== 200) {
        throw new Error(json.message || '请求失败');
      }
      return json.data as T;
    }
    return json as T;
  }
  return response.text() as unknown as T;
}

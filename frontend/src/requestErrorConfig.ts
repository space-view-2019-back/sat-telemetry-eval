// requestErrorConfig.ts - 请求错误处理

import type { RequestConfig } from '@umijs/max';

export const requestErrorConfig: RequestConfig = {
  errorConfig: {
    errorHandler(error: any) {
      const { response } = error;

      if (response && response.status) {
        const { status, data } = response;

        switch (status) {
          case 401:
            // 未登录或登录过期
            localStorage.removeItem('accessToken');
            localStorage.removeItem('refreshToken');
            window.location.href = '/login';
            break;
          case 403:
            // 无权限
            console.error('无权限访问:', data.message);
            break;
          case 500:
            // 服务器错误
            console.error('服务器错误:', data.message);
            break;
          default:
            console.error('请求错误:', data.message);
        }
      } else {
        // 网络错误
        console.error('网络错误，请检查网络连接');
      }

      throw error;
    },
    errorThrower(error: any) {
      throw error;
    },
  },
};

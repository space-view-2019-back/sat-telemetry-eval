// WebSocket URL 构造
export function getWebSocketUrl(path: string): string {
  // 开发环境直接连接后端，避免代理问题
  if (process.env.NODE_ENV === 'development') {
    return `ws://localhost:8001${path}`;
  }
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
  return `${protocol}//${window.location.host}${path}`;
}

export const WS_AIT_INFO_PATH = '/api/socket/ait-info';

// config.ts - Umi 全局配置

import { defineConfig } from '@umijs/max';
import routes from './routes';

export default defineConfig({
  title: '文档管理系统',
  routes: routes,
  mfsu: false,
  esbuildMinifyIIFE: true,

  // 代理配置 - 解决跨域问题
  proxy: {
    '/api': {
      target: 'http://localhost:8002', // 后端服务器地址
      changeOrigin: true,
      ws: true, // 启用 WebSocket 代理
      // 不重写路径，保持 /api 前缀
    },
  },
});

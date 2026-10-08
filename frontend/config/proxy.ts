// proxy.ts - 本地开发代理

export default {
  dev: {
    '/api': {
      target: 'http://localhost:8002',
      changeOrigin: true,
    },
  },
};

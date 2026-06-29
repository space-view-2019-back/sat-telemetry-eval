// 全局共享类型定义

// 路由配置项（供各模块 routes.tsx 使用）
export interface Route {
  path: string;
  component?: string;
  redirect?: string;
  name?: string;
  hideInMenu?: boolean;
  routes?: Route[];
}

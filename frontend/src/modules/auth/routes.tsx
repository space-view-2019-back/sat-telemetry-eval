// routes.tsx - 模块路由片段
// 由 config/routes.ts 或 app/ 统一装配

import { Route } from '@/types';

const authRoutes: Route[] = [
  {
    path: '/login',
    component: '@/modules/auth/pages/LoginPage',
  },
];

export default authRoutes;

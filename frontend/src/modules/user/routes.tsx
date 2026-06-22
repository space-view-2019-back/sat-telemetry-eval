// routes.tsx - 模块路由片段
// 由 config/routes.ts 或 app/ 统一装配

import { Route } from '@/types';

const userRoutes: Route[] = [
  {
    path: '/user/list',
    component: '@/modules/user/pages/UserListPage',
  },
  {
    path: '/user/detail/:id',
    component: '@/modules/user/pages/UserDetailPage',
  },
];

export default userRoutes;

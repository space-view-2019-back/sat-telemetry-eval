// routes.tsx - 模块路由片段
// 由 config/routes.ts 或 app/ 统一装配

import { Route } from '@/types';

const reviewRoutes: Route[] = [
  {
    path: '/review/list',
    component: '@/modules/review/pages/ReviewListPage',
  },
  {
    path: '/review/detail/:id',
    component: '@/modules/review/pages/ReviewDetailPage',
  },
];

export default reviewRoutes;

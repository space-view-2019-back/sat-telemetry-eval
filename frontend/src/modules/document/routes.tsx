// routes.tsx - 模块路由片段
// 由 config/routes.ts 或 app/ 统一装配

import { Route } from '@/types';

const documentRoutes: Route[] = [
  {
    path: '/document/list',
    component: '@/modules/document/pages/DocumentListPage',
  },
  {
    path: '/document/detail/:id',
    component: '@/modules/document/pages/DocumentDetailPage',
  },
  {
    path: '/document/create',
    component: '@/modules/document/pages/DocumentCreatePage',
  },
  {
    path: '/document/archive/:id',
    component: '@/modules/document/pages/DocumentArchivePage',
  },
];

export default documentRoutes;

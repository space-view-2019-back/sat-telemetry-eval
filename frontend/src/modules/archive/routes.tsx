// routes.tsx - 模块路由片段
// 由 config/routes.ts 或 app/ 统一装配

import { Route } from '@/types';

const archiveRoutes: Route[] = [
  {
    path: '/archive/list',
    component: '@/modules/archive/pages/ArchiveListPage',
  },
  {
    path: '/archive/detail/:id',
    component: '@/modules/archive/pages/ArchiveDetailPage',
  },
];

export default archiveRoutes;

// routes.tsx - 模块路由片段
// 由 config/routes.ts 或 app/ 统一装配

import { Route } from '@/types';

const fileRoutes: Route[] = [
  {
    path: '/file/list',
    component: '@/modules/file/pages/FileListPage',
  },
  {
    path: '/file/preview/:id',
    component: '@/modules/file/pages/FilePreviewPage',
  },
];

export default fileRoutes;

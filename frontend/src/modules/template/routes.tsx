// routes.tsx - 模块路由片段
// 由 config/routes.ts 或 app/ 统一装配

import { Route } from '@/types';

const templateRoutes: Route[] = [
  {
    path: '/template/list',
    component: '@/modules/template/pages/TemplateListPage',
  },
  {
    path: '/template/edit/:id',
    component: '@/modules/template/pages/TemplateEditPage',
  },
];

export default templateRoutes;

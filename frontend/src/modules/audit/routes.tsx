// routes.tsx - 模块路由片段
// 由 config/routes.ts 或 app/ 统一装配

import { Route } from '@/types';

const auditRoutes: Route[] = [
  {
    path: '/audit/logs',
    component: '@/modules/audit/pages/AuditLogListPage',
  },
  {
    path: '/audit/log/:id',
    component: '@/modules/audit/pages/AuditLogDetailPage',
  },
];

export default auditRoutes;

// routes.tsx - 模块路由片段
// 由 config/routes.ts 或 app/ 统一装配

import { Route } from '@/types';

const telemetryRoutes: Route[] = [
  {
    path: '/telemetry/monitor',
    component: '@/modules/telemetry/pages/TelemetryPage',
  },
  {
    path: '/telemetry/surveillance',
    component: '@/modules/telemetry/pages/SurveillancePage',
  },
];

export default telemetryRoutes;

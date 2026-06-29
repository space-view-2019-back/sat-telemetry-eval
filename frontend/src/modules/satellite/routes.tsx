// routes.tsx - 模块路由片段
// 由 config/routes.ts 或 app/ 统一装配

import { Route } from '@/types';

const satelliteRoutes: Route[] = [
  {
    path: '/satellite/select',
    component: '@/modules/satellite/pages/SatelliteSelectPage',
  },
];

export default satelliteRoutes;

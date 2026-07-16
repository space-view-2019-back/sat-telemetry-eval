// routes.tsx - 遥测参数监视路由

import { Route } from '@/types';

const ruleEngineRoutes: Route[] = [
  {
    path: '/rule-engine/list',
    component: '@/modules/ruleengine/pages/RuleSetListPage',
  },
  {
    path: '/rule-engine/detail/:code',
    component: '@/modules/ruleengine/pages/RuleSetDetailPage',
  },
];

export default ruleEngineRoutes;

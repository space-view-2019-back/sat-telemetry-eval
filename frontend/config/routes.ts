// routes.ts - 路由配置

import type { RouteConfig } from '@umijs/max';

const routes: RouteConfig[] = [
  {
    path: '/login',
    component: '@/modules/auth/pages/LoginPage',
  },
  {
    path: '/auth/dingtalk/callback',
    component: '@/modules/auth/pages/DingTalkCallbackPage',
  },
  {
    path: '/',
    component: '@/layouts/BasicLayout',
    routes: [
      {
        path: '/',
        component: '@/modules/home/pages/HomePage',
        name: '工作台',
      },
      {
        path: '/user',
        component: '@/modules/user/pages/UserListPage',
        name: '用户管理',
      },
      {
        path: '/rule-engine/list',
        component: '@/modules/ruleengine/pages/RuleSetListPage',
        name: '规则引擎',
      },
      {
        path: '/rule-engine/detail/:code',
        component: '@/modules/ruleengine/pages/RuleSetDetailPage',
        name: '规则详情',
        hideInMenu: true,
      },
    ],
  },
];

export default routes;

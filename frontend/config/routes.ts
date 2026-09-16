// routes.ts - 路由配置

import { Route } from '@/types';

const routes: Route[] = [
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
        redirect: '/home',
      },
      {
        path: '/home',
        component: '@/modules/home/pages/HomePage',
        name: '工作台',
      },
      {
        path: '/daily-report',
        component: '@/modules/daily-report/ReportListPage',
        name: '每日数据判读总结报告',
      },
      {
        path: '/daily-report/rules',
        component: '@/modules/daily-report/RuleConfigPage',
        name: '参数判定规则配置',
        hideInMenu: true,
      },
      {
        path: '/daily-report/:id',
        component: '@/modules/daily-report/DailyReport',
        name: '报表详情',
        hideInMenu: true,
      },
      {
        path: '/ait-monitor',
        component: '@/modules/telemetry/pages/TelemetryFlexPage',
        name: 'AIT多星遥测',
      },
      {
        path: '/frame-monitor',
        component: '@/modules/telemetry/pages/FrameMonitorPage',
        name: '遥测帧监视',
      },
      {
        path: '/package-monitor',
        component: '@/modules/telemetry/pages/PackageMonitorPage',
        name: '遥测包监视',
      },
      {
        path: '/custom-param-monitor',
        component: '@/modules/telemetry/pages/CustomParamMonitorPage',
        name: '自定义参数监视',
      },
      {
        path: '/judge/command-params',
        component: '@/modules/judge/pages/CommandJudgePage',
        name: '指令关联判读参数',
      },
      {
        path: '/judge/monitor-rules',
        component: '@/modules/judge/pages/MonitorJudgePage',
        name: '常监视判读规则',
      },
      {
        path: '/user',
        component: '@/modules/user/pages/UserListPage',
        name: '用户管理',
      },
      {
        path: '/rule-engine/list',
        component: '@/modules/ruleengine/pages/RuleSetListPage',
        name: '遥测参数监视',
      },
      {
        path: '/rule-engine/detail/:code',
        component: '@/modules/ruleengine/pages/RuleSetDetailPage',
        name: '监视详情',
        hideInMenu: true,
      },
      {
        path: '/rule-engine/condition-group/list',
        component: '@/modules/ruleengine/pages/ConditionGroupListPage',
        name: '条件组合管理',
        hideInMenu: true,
      },
      {
        path: '/rule-engine/condition-group/detail/:code',
        component: '@/modules/ruleengine/pages/ConditionGroupDetailPage',
        name: '条件组合详情',
        hideInMenu: true,
      },
      {
        path: '/dingtalk-sync/departments',
        component: '@/modules/dingtalk-sync/pages/DepartmentListPage',
        name: '部门管理',
      },
      {
        path: '/dingtalk-sync/logs',
        component: '@/modules/dingtalk-sync/pages/SyncLogListPage',
        name: '同步日志',
      },
      {
        path: '/message-center/robots',
        component: '@/modules/message-center/pages/RobotListPage',
        name: '钉钉机器人',
      },
      {
        path: '/message-center/messages',
        component: '@/modules/message-center/pages/MessageHistoryPage',
        name: '历史消息',
      },
    ],
  },
];

export default routes;

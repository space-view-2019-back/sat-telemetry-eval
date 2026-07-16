// routes.tsx - 消息中心路由片段

import { Route } from '@/types';

const routes: Route[] = [
  {
    path: '/message-center/robots',
    component: '@/modules/message-center/pages/RobotListPage',
    name: '钉钉机器人列表',
  },
  {
    path: '/message-center/messages',
    component: '@/modules/message-center/pages/MessageHistoryPage',
    name: '历史消息',
  },
];

export default routes;

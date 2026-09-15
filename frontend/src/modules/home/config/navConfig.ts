// ===== Home 模块快捷导航配置 =====
// 单一真相源：HomePage 的快捷卡片从这里派生。
// 字段说明：
//   path   路由路径（必填）
//   name   菜单名 / BasicLayout 侧边栏显示名（必填，跟 BasicLayout.tsx 里的 menuRoutes.name 保持一致）
//   title  HomePage 卡片标题（必填，允许与 name 不同）
//   desc   卡片副标题（必填）
//   icon   antd 图标组件名（可选）；缺省时 HomePage 渲染默认图标 AppstoreOutlined
//   bg / fg 卡片图标背景/前景色 oklch（可选）；缺省时 HomePage 用回退配色
//   allowGuest  是否对游客可见（可选，默认 false）
// 注意：本文件只影响 HomePage 的快捷卡片；新增页面时仍需同步 BasicLayout.tsx 的 menuRoutes。

import type { ComponentType } from 'react';
import {
  ApiOutlined,
  BellOutlined,
  ClusterOutlined,
  CloudServerOutlined,
  ControlOutlined,
  EyeOutlined,
  FileTextOutlined,
  HistoryOutlined,
  RocketOutlined,
  SwapOutlined,
  TeamOutlined,
  ThunderboltOutlined,
  UserOutlined,
  AlertOutlined,
  DatabaseOutlined,
} from '@ant-design/icons';

// antd 图标组件在数据配置中的占位类型（用 ComponentType<any> 避开 antd 图标复杂泛型差异）
export type IconComponent = ComponentType<any>;

export interface HomeNavItem {
  path: string;
  name: string;
  title: string;
  desc: string;
  icon?: IconComponent;
  bg?: string;
  fg?: string;
  allowGuest?: boolean;
}

export const homeNavItems: HomeNavItem[] = [
  {
    path: '/ait-monitor',
    name: 'AIT多星遥测',
    title: 'AIT 多星遥测',
    desc: '实时多星遥测数据流监视',
    icon: RocketOutlined,
  },
  {
    path: '/frame-monitor',
    name: '遥测帧监视',
    title: '遥测帧监视',
    desc: '帧级遥测参数解析与展示',
    icon: EyeOutlined,
  },
  {
    path: '/package-monitor',
    name: '遥测包监视',
    title: '遥测包监视',
    desc: '遥测数据包级监视与解析',
    icon: DatabaseOutlined,
  },
  {
    path: '/rule-engine/list',
    name: '遥测参数监视',
    title: '判读规则管理',
    desc: '配置和管理自动判读规则',
    icon: ThunderboltOutlined,
    allowGuest: true,
  },
  {
    path: '/custom-param-monitor',
    name: '自定义参数监视',
    title: '自定义参数',
    desc: '自定义关注参数组合监视',
    icon: ApiOutlined,
  },
  {
    path: '/judge/command-params',
    name: '指令关联判读参数',
    title: '指令关联判读',
    desc: '指令下发后的参数判读管理',
    icon: ControlOutlined,
  },
  {
    path: '/judge/monitor-rules',
    name: '常监视判读规则',
    title: '常监视判读规则',
    desc: '常监视参数自动判读规则',
    icon: AlertOutlined,
  },
  {
    path: '/daily-report',
    name: '每日数据判读总结报告',
    title: '每日判读报告',
    desc: '每日遥测数据判读总结报告',
    icon: FileTextOutlined,
  },
  {
    path: '/user',
    name: '用户管理',
    title: '用户管理',
    desc: '系统用户账号与权限管理',
    icon: UserOutlined,
    allowGuest: true,
  },
  {
    path: '/message-center/robots',
    name: '钉钉机器人',
    title: '消息中心',
    desc: '钉钉机器人与推送消息管理',
    icon: CloudServerOutlined,
    allowGuest: true,
  },
  {
    path: '/message-center/messages',
    name: '历史消息',
    title: '历史消息',
    desc: '钉钉机器人历史推送消息记录',
    icon: HistoryOutlined,
    allowGuest: true,
  },
  {
    path: '/dingtalk-sync/departments',
    name: '部门管理',
    title: '部门管理',
    desc: '钉钉组织架构部门同步管理',
    icon: ClusterOutlined,
    allowGuest: true,
  },
  {
    path: '/dingtalk-sync/logs',
    name: '同步日志',
    title: '同步日志',
    desc: '钉钉组织架构同步执行记录',
    icon: SwapOutlined,
    allowGuest: true,
  },
];

// 用户角色 → 是否允许展示该条目
//   游客（role === 'guest'）：仅展示 allowGuest === true 的条目（与 BasicLayout.tsx 角色过滤策略一致）
//   其它角色（含 admin / 普通用户）：展示全部
export function filterHomeNav(
  items: HomeNavItem[],
  role: string | undefined,
): HomeNavItem[] {
  const isGuest = role === 'guest';
  if (!isGuest) return items;
  return items.filter((it) => it.allowGuest === true);
}
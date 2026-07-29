import React from 'react';
import { history, Outlet, useLocation } from 'umi';
import { ProLayout } from '@ant-design/pro-components';
import { Dropdown, message, Avatar, Space, Tag } from 'antd';
import { LogoutOutlined, UserOutlined, EyeOutlined } from '@ant-design/icons';
import { logout as logoutAPI } from '@/modules/auth/api';

const loginPath = '/login';

const BasicLayout: React.FC = () => {
  const location = useLocation();

  // 检查登录状态
  if (!localStorage.getItem('token') && location.pathname !== loginPath) {
    history.push(loginPath);
    return null;
  }

  // 获取用户信息
  const userInfo = (() => {
    try {
      const str = localStorage.getItem('user');
      return str ? JSON.parse(str) : null;
    } catch {
      return null;
    }
  })();

  const isGuest = userInfo?.role === 'guest';
  const isAdmin = userInfo?.role === 'admin';

  // 根据角色过滤菜单
  const menuRoutes = {
    path: '/',
    routes: [
      { path: '/home', name: '工作台' },
      // 遥测相关菜单（非游客可见）
      ...(!isGuest
        ? [
            { path: '/ait-monitor', name: 'AIT多星遥测' },
            { path: '/frame-monitor', name: '遥测帧监视' },
            { path: '/package-monitor', name: '遥测包监视' },
            { path: '/custom-param-monitor', name: '自定义参数监视' },
            { path: '/judge/command-params', name: '指令关联判读参数' },
            { path: '/judge/monitor-rules', name: '常监视判读规则' },
            { path: '/daily-report', name: '每日数据判读总结报告' },
          ]
        : []),
      // 管理员菜单
      ...(isAdmin
        ? [
            { path: '/user', name: '用户管理' },
            { path: '/rule-engine/list', name: '遥测参数监视' },
          ]
        : []),
      // 消息中心菜单（需要管理员权限）
      ...(isAdmin
        ? [
            { path: '/message-center/robots', name: '钉钉机器人' },
            { path: '/message-center/messages', name: '历史消息' },
          ]
        : []),
      // 钉钉组织架构管理仅管理员可见
      ...(isAdmin ? [{ path: '/dingtalk-sync/departments', name: '部门管理' }] : []),
      ...(isAdmin ? [{ path: '/dingtalk-sync/logs', name: '同步日志' }] : []),
    ],
  };

  const handleLogout = async () => {
    try {
      await logoutAPI();
    } catch {
      // 即使后端调用失败也继续清理前端状态
    }
    localStorage.removeItem('token');
    localStorage.removeItem('user');
    message.success('已退出登录');
    history.push(loginPath);
  };

  // 用户名显示
  const displayName = isGuest
    ? `${userInfo?.real_name || userInfo?.username || '游客'}`
    : (userInfo?.real_name || userInfo?.username || '用户');

  return (
    <ProLayout
      title="卫星遥测数据评估系统"
      layout="mix"
      fixSiderbar
      route={menuRoutes}
      location={location}
      token={{
        header: { colorBgHeader: '#ffffff' },
        sider: { colorMenuBackground: '#ffffff' },
      }}
      avatarProps={{
        size: 'small',
        title: (
          <Space size={4}>
            <span>{displayName}</span>
            {isGuest && <Tag color="orange" style={{ marginLeft: 4, lineHeight: '16px', fontSize: 12 }}>游客</Tag>}
          </Space>
        ),
        icon: isGuest ? <EyeOutlined /> : undefined,
        src: userInfo?.avatar,
        render: (_, defaultDom) => (
          <Dropdown
            menu={{
              items: [
                {
                  key: 'user-info',
                  label: (
                    <span style={{ color: '#999' }}>
                      {userInfo?.username || ''}
                      {isGuest && ' (游客模式)'}
                    </span>
                  ),
                  disabled: true,
                },
                { type: 'divider' },
                {
                  key: 'logout',
                  icon: <LogoutOutlined />,
                  label: '退出登录',
                  onClick: handleLogout,
                },
              ],
            }}
          >
            {defaultDom}
          </Dropdown>
        ),
      }}
      menuItemRender={(item, dom) => (
        <div onClick={() => history.push(item.path || '/')}>{dom}</div>
      )}
      actionsRender={() => []}
      headerContentRender={() => []}
      onMenuHeaderClick={() => history.push('/')}
    >
      <Outlet />
    </ProLayout>
  );
};

export default BasicLayout;

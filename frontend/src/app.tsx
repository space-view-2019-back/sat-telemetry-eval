import { history } from 'umi';
import { ConfigProvider } from 'antd';
import zhCN from 'antd/locale/zh_CN';
import React from 'react';

const loginPath = '/login';

/**
 * 运行时根容器 — 注入中文 locale + 主题
 */
export const rootContainer = (container: React.ReactNode) => {
  return (
    <ConfigProvider
      locale={zhCN}
      theme={{
        token: {
          colorPrimary: '#1890ff',
        },
      }}
    >
      {container}
    </ConfigProvider>
  );
};

/**
 * 路由变更时检查登录状态
 */
export const onRouteChange = ({ location }: any) => {
  if (!localStorage.getItem('token') && location.pathname !== loginPath) {
    history.push(loginPath);
  }
};

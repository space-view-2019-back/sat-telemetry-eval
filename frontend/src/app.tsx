import { history } from 'umi';
import { message } from 'antd';

const loginPath = '/login';

/**
 * 运行时根容器修改 - 处理登录重定向
 */
export const rootContainer = (container: any) => {
  return container;
};

/**
 * 路由变更时检查登录状态
 */
export const onRouteChange = ({ location }: any) => {
  if (!localStorage.getItem('token') && location.pathname !== loginPath) {
    history.push(loginPath);
  }
};

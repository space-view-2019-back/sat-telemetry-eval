import React, { useEffect } from 'react';
import { useSearchParams, useNavigate } from 'umi';
import { dingtalkLogin, getCurrentUser } from '../api';
import { message } from 'antd';

const DingTalkCallbackPage: React.FC = () => {
  const [searchParams] = useSearchParams();
  const navigate = useNavigate();

  useEffect(() => {
    // 检查URL中是否有token参数（后端重定向过来的）
    const token = searchParams.get('token');
    if (token) {
      // 保存token到本地存储
      localStorage.setItem('token', token);
      // 用 token 获取用户信息并保存
      getCurrentUser()
        .then((res) => {
          localStorage.setItem('user', JSON.stringify(res.user));
        })
        .catch(() => {
          // 获取用户信息失败不影响登录流程
        })
        .finally(() => {
          message.success('登录成功！');
          navigate('/');
        });
      return;
    }

    // 如果没有token，说明是旧流程，需要用code调用后端API
    const code = searchParams.get('code');
    const state = searchParams.get('state');

    if (!code) {
      message.error('钉钉登录失败：未获取到授权码');
      navigate('/login');
      return;
    }

    // 调用钉钉登录接口
    const doLogin = async () => {
      try {
        const result = await dingtalkLogin({ code, state: state || '' });
        // 保存token和用户信息
        localStorage.setItem('token', result.token);
        localStorage.setItem('user', JSON.stringify(result.user));
        message.success('登录成功！');
        // 跳转到首页
        navigate('/');
      } catch (error: any) {
        message.error(error.message || '钉钉登录失败');
        navigate('/login');
      }
    };

    doLogin();
  }, [searchParams, navigate]);

  return (
    <div style={{ display: 'flex', justifyContent: 'center', alignItems: 'center', minHeight: '100vh' }}>
      <div>正在登录中...</div>
    </div>
  );
};

export default DingTalkCallbackPage;

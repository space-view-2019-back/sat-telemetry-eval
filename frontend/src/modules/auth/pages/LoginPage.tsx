import React, { useState, useEffect } from 'react';
import { Form, Input, Button, Card, message, Divider, Alert } from 'antd';
import { UserOutlined, LockOutlined, SafetyOutlined, DingdingOutlined, EyeOutlined } from '@ant-design/icons';
import { login, getCaptcha, getDingTalkLoginURL, getCurrentUser, guestLogin } from '../api';
import { useNavigate, useSearchParams } from 'umi';
import styles from './LoginPage.module.css';

const LoginPage: React.FC = () => {
  const [form] = Form.useForm();
  const [loading, setLoading] = useState(false);
  const [guestLoading, setGuestLoading] = useState(false);
  const [captcha, setCaptcha] = useState<{ captcha_id: string; captcha_image: string }>({
    captcha_id: '',
    captcha_image: '',
  });
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();

  // 检查URL中是否有token参数（钉钉登录回调后重定向过来的）
  useEffect(() => {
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
          navigate('/', { replace: true });
        });
    }
  }, [searchParams, navigate]);

  // 加载验证码
  const loadCaptcha = async () => {
    try {
      const result = await getCaptcha();
      setCaptcha(result);
      form.setFieldsValue({ captcha_id: result.captcha_id });
    } catch (error: any) {
      const detail = error?.message || '';
      message.error(
        detail.includes('504') || detail.includes('502') || detail.includes('Failed to fetch')
          ? '获取验证码失败：无法连接后端服务，请确认后端已启动'
          : '获取验证码失败',
      );
    }
  };

  // 组件挂载时加载验证码
  useEffect(() => {
    loadCaptcha();
  }, []);

  // 账号密码登录
  const handleLogin = async (values: any) => {
    setLoading(true);
    try {
      const result = await login(values);
      // 保存token和用户信息到本地存储
      localStorage.setItem('token', result.token);
      localStorage.setItem('user', JSON.stringify(result.user));
      message.success('登录成功！');
      // 跳转到首页
      window.location.href = '/';
    } catch (error: any) {
      message.error(error.message || '登录失败');
      // 刷新验证码
      loadCaptcha();
    } finally {
      setLoading(false);
    }
  };

  // 钉钉登录
  const handleDingTalkLogin = async () => {
    try {
      // 调用后端API获取钉钉登录URL
      const result = await getDingTalkLoginURL();
      // 重定向到钉钉登录页面
      window.location.href = result.login_url;
    } catch (error: any) {
      message.error(error.message || '获取钉钉登录地址失败');
    }
  };

  // 游客登录
  const handleGuestLogin = async () => {
    setGuestLoading(true);
    try {
      const result = await guestLogin();
      // 保存token和用户信息到本地存储
      localStorage.setItem('token', result.token);
      localStorage.setItem('user', JSON.stringify(result.user));
      message.success('游客登录成功！');
      // 跳转到首页
      window.location.href = '/';
    } catch (error: any) {
      message.error(error.message || '游客登录失败');
    } finally {
      setGuestLoading(false);
    }
  };

  return (
    <div className={styles.loginContainer}>
      <Card className={styles.loginCard} title="卫星遥测数据评估系统">
        <div className={styles.loginForm}>
          <Form form={form} onFinish={handleLogin} size="large">
            <Form.Item
              name="username"
              rules={[{ required: true, message: '请输入用户名!' }]}
            >
              <Input
                prefix={<UserOutlined />}
                placeholder="用户名"
              />
            </Form.Item>

            <Form.Item
              name="password"
              rules={[{ required: true, message: '请输入密码!' }]}
            >
              <Input.Password
                prefix={<LockOutlined />}
                placeholder="密码"
              />
            </Form.Item>

            <Form.Item
              name="captcha_id"
              hidden
            >
              <Input />
            </Form.Item>

            <Form.Item>
              <div className={styles.captchaContainer}>
                <Form.Item
                  name="captcha_code"
                  rules={[{ required: true, message: '请输入验证码!' }]}
                  style={{ flex: 1, marginBottom: 0 }}
                >
                  <Input
                    prefix={<SafetyOutlined />}
                    placeholder="验证码"
                  />
                </Form.Item>
                <div className={styles.captchaImage}>
                  {captcha.captcha_image && (
                    <img
                      src={captcha.captcha_image}
                      alt="验证码"
                      onClick={loadCaptcha}
                      style={{ cursor: 'pointer' }}
                    />
                  )}
                </div>
              </div>
            </Form.Item>

            <Form.Item style={{ marginBottom: 0 }}>
              <Button
                type="primary"
                htmlType="submit"
                loading={loading}
                style={{ width: '100%' }}
              >
                登录
              </Button>
            </Form.Item>
          </Form>

          <Divider>或</Divider>

          <Button
            type="default"
            onClick={handleDingTalkLogin}
            style={{ width: '100%' }}
            icon={<DingdingOutlined style={{ color: '#1890ff' }} />}
          >
            钉钉登录
          </Button>

          <Button
            type="default"
            onClick={handleGuestLogin}
            loading={guestLoading}
            style={{ width: '100%', marginTop: 12 }}
            icon={<EyeOutlined />}
          >
            游客体验
          </Button>

          <Alert
            message="游客模式仅可查看数据，无法进行编辑操作"
            type="info"
            showIcon
            style={{ marginTop: 12, fontSize: 12 }}
          />
        </div>
      </Card>
    </div>
  );
};

export default LoginPage;

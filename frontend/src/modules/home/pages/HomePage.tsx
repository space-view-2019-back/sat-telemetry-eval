import React, { useEffect, useState } from 'react';
import { PageContainer, ProCard, StatisticCard } from '@ant-design/pro-components';
import { Button, Space, Typography, Avatar, message, Row, Col } from 'antd';
import {
  UserOutlined,
  LogoutOutlined,
} from '@ant-design/icons';
import { useNavigate } from 'umi';
import { logout as logoutAPI } from '@/modules/auth/api';
import { queryUsers } from '@/modules/user/api';

const { Text, Title } = Typography;
const { Statistic } = StatisticCard;

const HomePage: React.FC = () => {
  const navigate = useNavigate();
  const [userInfo, setUserInfo] = useState<any>(null);
  const [userCount, setUserCount] = useState<number>(0);

  useEffect(() => {
    const token = localStorage.getItem('token');
    if (!token) {
      message.warning('请先登录');
      navigate('/login');
      return;
    }
    const userStr = localStorage.getItem('user');
    if (userStr) {
      try {
        setUserInfo(JSON.parse(userStr));
      } catch (e) {
        console.error('解析用户信息失败:', e);
      }
    }

    // 获取用户总数
    queryUsers({ page: 1, page_size: 1 }).then((res) => {
      setUserCount(res.total);
    }).catch((err) => {
      console.error('获取用户数失败:', err);
    });
  }, [navigate]);

  const handleLogout = async () => {
    try {
      await logoutAPI();
    } catch {
      // 即使后端调用失败也继续清理
    }
    localStorage.removeItem('token');
    localStorage.removeItem('user');
    message.success('已退出登录');
    navigate('/login');
  };

  // 统计数据
  const statistics = [
    { title: '用户数', value: userCount, icon: <UserOutlined />, color: '#722ed1' },
  ];

  return (
    <PageContainer
      header={{
        title: '工作台',
        breadcrumb: { items: [{ title: '首页' }] },
      }}
    >
      {/* 欢迎卡片 */}
      <ProCard style={{ marginBottom: 16 }}>
        <Row align="middle" gutter={16}>
          <Col flex="none">
            <Avatar size={64} icon={<UserOutlined />} src={userInfo?.avatar} />
          </Col>
          <Col flex="auto">
            <Title level={4} style={{ marginBottom: 0 }}>
              欢迎回来，{userInfo?.real_name || userInfo?.username || '用户'}
            </Title>
            <Text type="secondary">
              卫星遥测数据评估系统 · 今天是 {new Date().toLocaleDateString('zh-CN', { weekday: 'long', year: 'numeric', month: 'long', day: 'numeric' })}
            </Text>
            {userInfo?.email && (
              <div style={{ marginTop: 4 }}>
                <Text type="secondary" style={{ fontSize: 13 }}>
                  邮箱：{userInfo.email}
                  {userInfo.phone ? ` · 手机：${userInfo.phone}` : ''}
                </Text>
              </div>
            )}
          </Col>
          <Col flex="none">
            <Button
              danger
              icon={<LogoutOutlined />}
              onClick={handleLogout}
            >
              退出登录
            </Button>
          </Col>
        </Row>
      </ProCard>

      {/* 统计卡片 */}
      <Row gutter={16} style={{ marginBottom: 16 }}>
        {statistics.map((stat, index) => (
          <Col xs={24} sm={12} lg={6} key={index}>
            <ProCard hoverable>
              <Statistic
                title={stat.title}
                value={stat.value}
                icon={
                  <div
                    style={{
                      width: 48,
                      height: 48,
                      borderRadius: 8,
                      background: `${stat.color}15`,
                      display: 'flex',
                      alignItems: 'center',
                      justifyContent: 'center',
                      fontSize: 24,
                      color: stat.color,
                    }}
                  >
                    {stat.icon}
                  </div>
                }
              />
            </ProCard>
          </Col>
        ))}
      </Row>

      {/* 快捷操作 */}
      <ProCard title="快捷操作" style={{ marginBottom: 16 }}>
        <Space wrap>
          <Button type="primary" icon={<UserOutlined />} onClick={() => navigate('/user')}>
            用户管理
          </Button>
        </Space>
      </ProCard>

      {/* 最近动态 */}
      <ProCard title="最近动态">
        <Text type="secondary">暂无最近动态</Text>
      </ProCard>
    </PageContainer>
  );
};

export default HomePage;

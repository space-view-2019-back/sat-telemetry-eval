import React, { useEffect, useState } from 'react';
import { Form, Input, Button, Space, Card, message } from 'antd';
import { useParams, useHistory } from 'react-router-dom';
import { getUser, updateUser, UserResponse, UpdateUserRequest } from '../api';

const UserDetailPage: React.FC = () => {
  const { id } = useParams<{ id: string }>();
  const history = useHistory();
  const [form] = Form.useForm();
  const [loading, setLoading] = useState(false);
  const [user, setUser] = useState<UserResponse | null>(null);

  const fetchUser = async () => {
    try {
      const result = await getUser(Number(id));
      setUser(result);
      form.setFieldsValue(result);
    } catch (error) {
      message.error('获取用户详情失败');
    }
  };

  useEffect(() => {
    if (id) {
      fetchUser();
    }
  }, [id]);

  const handleUpdate = async () => {
    try {
      const values = await form.validateFields();
      setLoading(true);
      await updateUser(Number(id), values as UpdateUserRequest);
      message.success('更新成功');
      fetchUser();
    } catch (error) {
      message.error('更新失败');
    } finally {
      setLoading(false);
    }
  };

  if (!user) {
    return <div>加载中...</div>;
  }

  return (
    <Card
      title="用户详情"
      extra={
        <Button onClick={() => history.goBack()}>返回</Button>
      }
    >
      <Form form={form} layout="vertical">
        <Form.Item name="username" label="用户名">
          <Input disabled />
        </Form.Item>
        <Form.Item name="real_name" label="姓名">
          <Input />
        </Form.Item>
        <Form.Item name="email" label="邮箱">
          <Input />
        </Form.Item>
        <Form.Item name="phone" label="手机号">
          <Input />
        </Form.Item>
        <Form.Item name="status" label="状态">
          <Input />
        </Form.Item>
      </Form>
      <Space>
        <Button type="primary" onClick={handleUpdate} loading={loading}>
          保存
        </Button>
        <Button onClick={() => history.goBack()}>
          取消
        </Button>
      </Space>
    </Card>
  );
};

export default UserDetailPage;

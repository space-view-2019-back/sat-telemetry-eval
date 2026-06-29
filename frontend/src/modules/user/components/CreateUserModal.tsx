import React, { useState } from 'react';
import { Modal, Form, Input, message } from 'antd';
import { createUser, CreateUserRequest } from '../api';

interface CreateUserModalProps {
  visible: boolean;
  onCancel: () => void;
  onSuccess: () => void;
}

const CreateUserModal: React.FC<CreateUserModalProps> = ({ visible, onCancel, onSuccess }) => {
  const [form] = Form.useForm();
  const [loading, setLoading] = useState(false);

  const handleOk = async () => {
    try {
      const values = await form.validateFields();
      setLoading(true);
      await createUser(values as CreateUserRequest);
      message.success('创建成功');
      form.resetFields();
      onSuccess();
    } catch (error: any) {
      // 显示后端返回的具体错误信息
      const errorMsg = error?.message || '创建失败';
      message.error(errorMsg);
    } finally {
      setLoading(false);
    }
  };

  return (
    <Modal
      title="创建用户"
      visible={visible}
      onCancel={onCancel}
      onOk={handleOk}
      confirmLoading={loading}
    >
      <Form form={form} layout="vertical">
        <Form.Item name="username" label="用户名" rules={[{ required: true, message: '请输入用户名' }]}>
          <Input placeholder="请输入用户名" />
        </Form.Item>
        <Form.Item name="password" label="密码" rules={[{ required: true, message: '请输入密码' }]}>
          <Input.Password placeholder="请输入密码" />
        </Form.Item>
        <Form.Item name="real_name" label="姓名">
          <Input placeholder="请输入姓名" />
        </Form.Item>
        {/* <Form.Item name="email" label="邮箱">
          <Input placeholder="请输入邮箱" />
        </Form.Item> */}
        <Form.Item name="phone" label="手机号" rules={[{ required: true, message: '请输入手机号' }, { pattern: /^1\d{10}$/, message: '请输入正确的11位手机号' }]}>
          <Input placeholder="请输入手机号" />
        </Form.Item>
      </Form>
    </Modal>
  );
};

export default CreateUserModal;

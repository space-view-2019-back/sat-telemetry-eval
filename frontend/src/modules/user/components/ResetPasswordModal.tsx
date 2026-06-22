import React, { useState } from 'react';
import { Modal, Form, Input, message } from 'antd';
import { resetPassword, ResetPasswordRequest } from '../api';

interface ResetPasswordModalProps {
  visible: boolean;
  userId: number | undefined;
  onCancel: () => void;
  onSuccess: () => void;
}

const ResetPasswordModal: React.FC<ResetPasswordModalProps> = ({ visible, userId, onCancel, onSuccess }) => {
  const [form] = Form.useForm();
  const [loading, setLoading] = useState(false);

  const handleOk = async () => {
    if (!userId) return;
    try {
      const values = await form.validateFields();
      setLoading(true);
      await resetPassword(userId, values as ResetPasswordRequest);
      message.success('密码重置成功');
      form.resetFields();
      onSuccess();
    } catch (error) {
      message.error('密码重置失败');
    } finally {
      setLoading(false);
    }
  };

  return (
    <Modal
      title="重置密码"
      visible={visible}
      onCancel={onCancel}
      onOk={handleOk}
      confirmLoading={loading}
    >
      <Form form={form} layout="vertical">
        <Form.Item name="new_password" label="新密码" rules={[{ required: true, message: '请输入新密码' }]}>
          <Input.Password placeholder="请输入新密码" />
        </Form.Item>
      </Form>
    </Modal>
  );
};

export default ResetPasswordModal;

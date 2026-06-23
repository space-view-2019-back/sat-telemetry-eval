import React, { useState, useEffect } from 'react';
import { Modal, Form, Input, message } from 'antd';
import { updatePhone } from '../api';

interface UpdatePhoneModalProps {
  visible: boolean;
  userId: number | undefined;
  currentPhone: string | undefined;
  onCancel: () => void;
  onSuccess: () => void;
}

const UpdatePhoneModal: React.FC<UpdatePhoneModalProps> = ({ visible, userId, currentPhone, onCancel, onSuccess }) => {
  const [form] = Form.useForm();
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    if (visible && currentPhone) {
      form.setFieldsValue({ phone: currentPhone });
    }
  }, [visible, currentPhone]);

  const handleOk = async () => {
    if (!userId) return;
    try {
      const values = await form.validateFields();
      setLoading(true);
      await updatePhone(userId, values.phone);
      message.success('手机号修改成功，已自动同步钉钉信息');
      form.resetFields();
      onSuccess();
    } catch (error: any) {
      message.error(error?.message || '手机号修改失败');
    } finally {
      setLoading(false);
    }
  };

  return (
    <Modal
      title="修改手机号"
      visible={visible}
      onCancel={onCancel}
      onOk={handleOk}
      confirmLoading={loading}
    >
      <Form form={form} layout="vertical">
        <Form.Item
          name="phone"
          label="新手机号"
          rules={[
            { required: true, message: '请输入手机号' },
            { pattern: /^1\d{10}$/, message: '请输入正确的11位手机号' },
          ]}
        >
          <Input placeholder="请输入新手机号" />
        </Form.Item>
        <div style={{ color: '#999', fontSize: 12 }}>
          提示：修改手机号后将自动同步钉钉信息（头像、钉钉ID）
        </div>
      </Form>
    </Modal>
  );
};

export default UpdatePhoneModal;

import React, { useEffect, useState, useCallback } from 'react';
import {
  Table,
  Button,
  Modal,
  Form,
  Input,
  Switch,
  Space,
  Tag,
  message,
  Popconfirm,
  Card,
} from 'antd';
import {
  PlusOutlined,
  EditOutlined,
  DeleteOutlined,
  SendOutlined,
  ReloadOutlined,
} from '@ant-design/icons';
import type { ColumnsType } from 'antd/es/table';
import {
  getRobots,
  createRobot,
  updateRobot,
  updateRobotStatus,
  deleteRobot,
  testRobot,
  DingTalkRobot,
  RobotRequest,
} from '../api';

const RobotListPage: React.FC = () => {
  const [robots, setRobots] = useState<DingTalkRobot[]>([]);
  const [loading, setLoading] = useState(false);
  const [modalVisible, setModalVisible] = useState(false);
  const [editingRobot, setEditingRobot] = useState<DingTalkRobot | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [testingIds, setTestingIds] = useState<Set<number>>(new Set());
  const [form] = Form.useForm();

  const fetchRobots = useCallback(async () => {
    setLoading(true);
    try {
      const data = await getRobots();
      setRobots(data || []);
    } catch (err: any) {
      message.error('获取机器人列表失败: ' + err.message);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    fetchRobots();
  }, [fetchRobots]);

  // 打开新建/编辑弹窗
  const handleOpenModal = (robot?: DingTalkRobot) => {
    setEditingRobot(robot || null);
    if (robot) {
      form.setFieldsValue({
        name: robot.name,
        webhook_url: robot.webhook_url,
        sign_key: robot.sign_key,
      });
    } else {
      form.resetFields();
    }
    setModalVisible(true);
  };

  // 提交创建/更新
  const handleSubmit = async () => {
    try {
      const values = await form.validateFields();
      setSubmitting(true);
      const reqData: RobotRequest = {
        name: values.name,
        webhook_url: values.webhook_url,
        sign_key: values.sign_key || '',
      };

      if (editingRobot) {
        await updateRobot(editingRobot.id, reqData);
        message.success('机器人更新成功');
      } else {
        await createRobot(reqData);
        message.success('机器人创建成功');
      }
      setModalVisible(false);
      fetchRobots();
    } catch (err: any) {
      if (err?.errorFields) return; // 表单验证错误
      message.error('操作失败: ' + err.message);
    } finally {
      setSubmitting(false);
    }
  };

  // 删除
  const handleDelete = async (id: number) => {
    try {
      await deleteRobot(id);
      message.success('删除成功');
      fetchRobots();
    } catch (err: any) {
      message.error('删除失败: ' + err.message);
    }
  };

  // 切换状态
  const handleToggleStatus = async (robot: DingTalkRobot, checked: boolean) => {
    try {
      await updateRobotStatus(robot.id, { status: checked ? 1 : 0 });
      message.success(`${checked ? '启用' : '禁用'}成功`);
      fetchRobots();
    } catch (err: any) {
      message.error('状态更新失败: ' + err.message);
    }
  };

  // 测试发送
  const handleTest = async (id: number) => {
    setTestingIds((prev) => new Set(prev).add(id));
    try {
      await testRobot(id);
      message.success('测试消息发送成功');
    } catch (err: any) {
      message.error('测试发送失败: ' + err.message);
    } finally {
      setTestingIds((prev) => {
        const next = new Set(prev);
        next.delete(id);
        return next;
      });
    }
  };

  const columns: ColumnsType<DingTalkRobot> = [
    {
      title: 'ID',
      dataIndex: 'id',
      width: 60,
    },
    {
      title: '机器人名称',
      dataIndex: 'name',
      width: 200,
    },
    {
      title: 'Webhook地址',
      dataIndex: 'webhook_url',
      ellipsis: true,
      render: (url: string) => (
        <span title={url} style={{ maxWidth: 300, overflow: 'hidden', textOverflow: 'ellipsis', display: 'inline-block' }}>
          {url}
        </span>
      ),
    },
    {
      title: '签名密钥',
      dataIndex: 'sign_key',
      width: 400,
      render: (key: string) =>
        key ? (
          <span title={key}>****{key.slice(-8)}</span>
        ) : (
          <Tag>未设置</Tag>
        ),
    },
    {
      title: '状态',
      dataIndex: 'status',
      width: 100,
      render: (status: number, record: DingTalkRobot) => (
        <Switch
          checked={status === 1}
          checkedChildren="启用"
          unCheckedChildren="禁用"
          onChange={(checked) => handleToggleStatus(record, checked)}
        />
      ),
    },
    {
      title: '创建时间',
      dataIndex: 'created_at',
      width: 180,
      render: (t: number) =>
        new Date(t * 1000).toLocaleString('zh-CN'),
    },
    {
      title: '操作',
      key: 'actions',
      width: 240,
      render: (_, record: DingTalkRobot) => (
        <Space size="small">
          <Button
            type="link"
            size="small"
            icon={<SendOutlined />}
            loading={testingIds.has(record.id)}
            onClick={() => handleTest(record.id)}
          >
            测试
          </Button>
          <Button
            type="link"
            size="small"
            icon={<EditOutlined />}
            onClick={() => handleOpenModal(record)}
          >
            编辑
          </Button>
          <Popconfirm
            title="确定要删除这个机器人吗？"
            onConfirm={() => handleDelete(record.id)}
            okText="确定"
            cancelText="取消"
          >
            <Button type="link" size="small" danger icon={<DeleteOutlined />}>
              删除
            </Button>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  return (
    <Card
      title="钉钉机器人列表"
      extra={
        <Space>
          <Button icon={<ReloadOutlined />} onClick={fetchRobots}>
            刷新
          </Button>
          <Button
            type="primary"
            icon={<PlusOutlined />}
            onClick={() => handleOpenModal()}
          >
            添加机器人
          </Button>
        </Space>
      }
    >
      <Table
        columns={columns}
        dataSource={robots}
        rowKey="id"
        loading={loading}
        pagination={false}
      />

      <Modal
        title={editingRobot ? '编辑机器人' : '添加机器人'}
        open={modalVisible}
        onOk={handleSubmit}
        onCancel={() => setModalVisible(false)}
        confirmLoading={submitting}
        destroyOnClose
      >
        <Form form={form} layout="vertical" style={{ marginTop: 16 }}>
          <Form.Item
            name="name"
            label="机器人名称"
            rules={[{ required: true, message: '请输入机器人名称' }]}
          >
            <Input placeholder="请输入机器人名称" />
          </Form.Item>
          <Form.Item
            name="webhook_url"
            label="Webhook地址"
            rules={[
              { required: true, message: '请输入Webhook地址' },
              {
                pattern: /^https?:\/\/.+/,
                message: '请输入有效的URL地址',
              },
            ]}
          >
            <Input.TextArea
              placeholder="请输入钉钉机器人Webhook地址，例如: https://oapi.dingtalk.com/robot/send?access_token=xxx"
              rows={3}
            />
          </Form.Item>
          <Form.Item
            name="sign_key"
            label="签名密钥（加签）"
            rules={[{ required: true, message: '请输入签名密钥' }]}
          >
            <Input.Password placeholder="请输入签名密钥" />
          </Form.Item>
        </Form>
      </Modal>
    </Card>
  );
};

export default RobotListPage;

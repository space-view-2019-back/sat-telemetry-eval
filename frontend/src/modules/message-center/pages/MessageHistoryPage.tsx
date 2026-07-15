import React, { useEffect, useState, useCallback } from 'react';
import {
  Table,
  Button,
  Select,
  Space,
  Tag,
  message,
  Card,
  Modal,
  InputNumber,
} from 'antd';
import {
  ReloadOutlined,
  ThunderboltOutlined,
} from '@ant-design/icons';
import type { ColumnsType } from 'antd/es/table';
import {
  getMessages,
  getRobots,
  bulkSimulate,
  DingTalkMessage,
  DingTalkRobot,
  MessageListRequest,
} from '../api';

const statusMap: Record<string, { color: string; text: string }> = {
  pending: { color: 'default', text: '待发送' },
  sending: { color: 'processing', text: '发送中' },
  sent: { color: 'success', text: '已发送' },
  failed: { color: 'error', text: '发送失败' },
};

const MessageHistoryPage: React.FC = () => {
  const [messages, setMessages] = useState<DingTalkMessage[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(false);
  const [robots, setRobots] = useState<DingTalkRobot[]>([]);
  const [selectedRobotId, setSelectedRobotId] = useState<number | undefined>();
  const [selectedStatus, setSelectedStatus] = useState<string | undefined>();
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);

  // 模拟弹窗
  const [simulateVisible, setSimulateVisible] = useState(false);
  const [simulateCount, setSimulateCount] = useState(300);
  const [simulating, setSimulating] = useState(false);

  const fetchMessages = useCallback(async () => {
    setLoading(true);
    try {
      const params: MessageListRequest = {
        page,
        page_size: pageSize,
      };
      if (selectedRobotId) params.robot_id = selectedRobotId;
      if (selectedStatus) params.status = selectedStatus;

      const data = await getMessages(params);
      setMessages(data.list || []);
      setTotal(data.total || 0);
    } catch (err: any) {
      message.error('获取消息列表失败: ' + err.message);
    } finally {
      setLoading(false);
    }
  }, [page, pageSize, selectedRobotId, selectedStatus]);

  const fetchRobots = async () => {
    try {
      const data = await getRobots();
      setRobots(data || []);
    } catch {}
  };

  useEffect(() => {
    fetchRobots();
  }, []);

  useEffect(() => {
    fetchMessages();
  }, [fetchMessages]);

  // 模拟发送
  const handleSimulate = async () => {
    setSimulating(true);
    try {
      const result = await bulkSimulate(simulateCount);
      message.success(result.message || `模拟完成: 共${result.total}条，成功入队${result.queued_count}条`);
      setSimulateVisible(false);
      fetchMessages();
    } catch (err: any) {
      message.error('模拟发送失败: ' + err.message);
    } finally {
      setSimulating(false);
    }
  };

  const columns: ColumnsType<DingTalkMessage> = [
    {
      title: 'ID',
      dataIndex: 'id',
      width: 60,
    },
    {
      title: '标题',
      dataIndex: 'title',
      width: 200,
      ellipsis: true,
    },
    {
      title: '内容',
      dataIndex: 'content',
      ellipsis: true,
      render: (content: string) => (
        <span title={content} style={{ maxWidth: 400, overflow: 'hidden', textOverflow: 'ellipsis', display: 'inline-block' }}>
          {content}
        </span>
      ),
    },
    {
      title: '发送机器人',
      dataIndex: 'robot_name',
      width: 150,
      render: (name: string) => name || '-',
    },
    {
      title: '状态',
      dataIndex: 'status',
      width: 100,
      render: (status: string) => {
        const config = statusMap[status] || { color: 'default', text: status };
        return <Tag color={config.color}>{config.text}</Tag>;
      },
    },
    {
      title: '错误信息',
      dataIndex: 'error_message',
      width: 200,
      ellipsis: true,
      render: (msg: string) =>
        msg ? (
          <span title={msg} style={{ color: '#ff4d4f' }}>
            {msg}
          </span>
        ) : (
          '-'
        ),
    },
    {
      title: '发送时间',
      dataIndex: 'send_at',
      width: 180,
      render: (t: number | null) =>
        t ? new Date(t * 1000).toLocaleString('zh-CN') : '-',
    },
    {
      title: '创建时间',
      dataIndex: 'created_at',
      width: 180,
      render: (t: number) =>
        new Date(t * 1000).toLocaleString('zh-CN'),
    },
  ];

  return (
    <Card
      title="历史消息"
      extra={
        <Space>
          <Select
            placeholder="选择机器人"
            allowClear
            style={{ width: 200 }}
            value={selectedRobotId}
            onChange={(val) => {
              setSelectedRobotId(val);
              setPage(1);
            }}
            options={robots.map((r) => ({
              label: `${r.name}${r.status === 0 ? '(已禁用)' : ''}`,
              value: r.id,
            }))}
          />
          <Select
            placeholder="消息状态"
            allowClear
            style={{ width: 120 }}
            value={selectedStatus}
            onChange={(val) => {
              setSelectedStatus(val);
              setPage(1);
            }}
            options={[
              { label: '待发送', value: 'pending' },
              { label: '发送中', value: 'sending' },
              { label: '已发送', value: 'sent' },
              { label: '发送失败', value: 'failed' },
            ]}
          />
          <Button icon={<ReloadOutlined />} onClick={fetchMessages}>
            刷新
          </Button>
          <Button
            type="primary"
            danger
            icon={<ThunderboltOutlined />}
            onClick={() => setSimulateVisible(true)}
          >
            模拟群发
          </Button>
        </Space>
      }
    >
      <Table
        columns={columns}
        dataSource={messages}
        rowKey="id"
        loading={loading}
        pagination={{
          current: page,
          pageSize: pageSize,
          total: total,
          showSizeChanger: true,
          showTotal: (t) => `共 ${t} 条消息`,
          onChange: (p, ps) => {
            setPage(p);
            setPageSize(ps);
          },
        }}
      />

      <Modal
        title="模拟群发"
        open={simulateVisible}
        onOk={handleSimulate}
        onCancel={() => setSimulateVisible(false)}
        confirmLoading={simulating}
        okText="开始发送"
        cancelText="取消"
      >
        <div style={{ marginTop: 16, marginBottom: 16 }}>
          <div style={{ marginBottom: 8 }}>请输入要模拟发送的消息数量：</div>
          <InputNumber
            min={1}
            max={1000}
            value={simulateCount}
            onChange={(val) => setSimulateCount(val || 300)}
            style={{ width: '100%' }}
            addonAfter="条"
          />
          <div style={{ marginTop: 12, color: '#999', fontSize: 12 }}>
            将通过已启用的机器人轮询发送，每个机器人每分钟限发15条，
            标题格式为"模拟消息1"到"模拟消息N"，内容随机生成50个字符。
          </div>
        </div>
      </Modal>
    </Card>
  );
};

export default MessageHistoryPage;

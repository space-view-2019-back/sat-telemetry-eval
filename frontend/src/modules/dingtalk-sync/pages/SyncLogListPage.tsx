import React, { useEffect, useState } from 'react';
import { ProTable, ProColumns } from '@ant-design/pro-components';
import { Tag, Space, message } from 'antd';
import { HistoryOutlined } from '@ant-design/icons';
import { getSyncLogs, SyncLog, SyncLogListRequest } from '../api';

const SyncLogListPage: React.FC = () => {
  const [loading, setLoading] = useState(false);
  const [dataSource, setDataSource] = useState<SyncLog[]>([]);
  const [total, setTotal] = useState(0);
  const [params, setParams] = useState<SyncLogListRequest>({ page: 1, page_size: 20 });

  const fetchLogs = async () => {
    setLoading(true);
    try {
      const result = await getSyncLogs(params);
      setDataSource(result.list || []);
      setTotal(result.total || 0);
    } catch (error) {
      message.error('获取同步日志失败');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchLogs();
  }, [params]);

  const statusColors: Record<string, string> = {
    running: 'processing',
    success: 'success',
    failed: 'error',
  };

  const statusTexts: Record<string, string> = {
    running: '执行中',
    success: '成功',
    failed: '失败',
  };

  const syncTypeTexts: Record<string, string> = {
    department: '部门同步',
    user: '用户同步',
    full: '完整同步',
  };

  const columns: ProColumns<SyncLog>[] = [
    {
      title: 'ID',
      dataIndex: 'id',
      width: 80,
      search: false,
    },
    {
      title: '同步类型',
      dataIndex: 'sync_type',
      width: 120,
      valueType: 'select',
      valueEnum: {
        department: { text: '部门同步' },
        user: { text: '用户同步' },
        full: { text: '完整同步' },
      },
      render: (_, record) => syncTypeTexts[record.sync_type] || record.sync_type,
    },
    {
      title: '状态',
      dataIndex: 'status',
      width: 100,
      valueType: 'select',
      valueEnum: {
        running: { text: '执行中', status: 'Processing' },
        success: { text: '成功', status: 'Success' },
        failed: { text: '失败', status: 'Error' },
      },
      render: (_, record) => (
        <Tag color={statusColors[record.status]}>
          {statusTexts[record.status]}
        </Tag>
      ),
    },
    {
      title: '部门',
      search: false,
      children: [
        {
          title: '总数',
          dataIndex: 'total_departments',
          width: 80,
          search: false,
        },
        {
          title: '成功',
          dataIndex: 'synced_departments',
          width: 80,
          search: false,
          render: (val: number) => <span style={{ color: '#52c41a' }}>{val}</span>,
        },
        {
          title: '失败',
          dataIndex: 'failed_departments',
          width: 80,
          search: false,
          render: (val: number) => val > 0 ? <span style={{ color: '#ff4d4f' }}>{val}</span> : val,
        },
      ],
    },
    {
      title: '用户',
      search: false,
      children: [
        {
          title: '总数',
          dataIndex: 'total_users',
          width: 80,
          search: false,
        },
        {
          title: '成功',
          dataIndex: 'synced_users',
          width: 80,
          search: false,
          render: (val: number) => <span style={{ color: '#52c41a' }}>{val}</span>,
        },
        {
          title: '失败',
          dataIndex: 'failed_users',
          width: 80,
          search: false,
          render: (val: number) => val > 0 ? <span style={{ color: '#ff4d4f' }}>{val}</span> : val,
        },
        {
          title: '离职',
          dataIndex: 'deactivated_users',
          width: 80,
          search: false,
          render: (val: number) => val > 0 ? <span style={{ color: '#faad14' }}>{val}</span> : val,
        },
      ],
    },
    {
      title: '错误信息',
      dataIndex: 'error_message',
      width: 300,
      search: false,
      ellipsis: true,
      render: (val: string) => val || '-',
    },
    {
      title: '开始时间',
      dataIndex: 'start_at',
      width: 180,
      search: false,
      render: (val: number) => val ? new Date(val * 1000).toLocaleString() : '-',
    },
    {
      title: '结束时间',
      dataIndex: 'end_at',
      width: 180,
      search: false,
      render: (val: number) => val ? new Date(val * 1000).toLocaleString() : '-',
    },
    {
      title: '耗时',
      width: 100,
      search: false,
      render: (_, record) => {
        if (record.start_at && record.end_at) {
          const duration = record.end_at - record.start_at;
          return `${duration}秒`;
        }
        return '-';
      },
    },
  ];

  return (
    <ProTable<SyncLog>
      headerTitle={
        <Space>
          <HistoryOutlined />
          同步日志
        </Space>
      }
      rowKey="id"
      columns={columns}
      dataSource={dataSource}
      loading={loading}
      search={{
        labelWidth: 'auto',
        defaultCollapsed: true,
        submitText: '查询',
        resetText: '重置',
      }}
      pagination={{
        total,
        current: params.page,
        pageSize: params.page_size,
        showSizeChanger: true,
        showTotal: (total) => `共 ${total} 条`,
        onChange: (page, pageSize) => setParams({ ...params, page, page_size: pageSize }),
      }}
      request={async (searchParams) => {
        const { sync_type, status, current, pageSize } = searchParams;
        setParams({
          page: current || 1,
          page_size: pageSize || 20,
          sync_type: sync_type as string,
          status: status as string,
        });
        return { success: true };
      }}
    />
  );
};

export default SyncLogListPage;

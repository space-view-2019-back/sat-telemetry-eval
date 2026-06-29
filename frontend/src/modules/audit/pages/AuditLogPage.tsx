import React, { useEffect, useState } from 'react';
import { ProTable, ProColumns } from '@ant-design/pro-components';
import { Tag, message } from 'antd';
import { queryAuditLogs } from '../api';
import { AuditLogDTO, AuditLogQueryDTO, AuditAction } from '../types';

const actionMap: Record<AuditAction, { text: string; color: string }> = {
  [AuditAction.Login]: { text: '登录', color: 'blue' },
  [AuditAction.Logout]: { text: '登出', color: 'default' },
  [AuditAction.Create]: { text: '创建', color: 'green' },
  [AuditAction.Update]: { text: '更新', color: 'orange' },
  [AuditAction.Delete]: { text: '删除', color: 'red' },
  [AuditAction.Archive]: { text: '归档', color: 'purple' },
  [AuditAction.Review]: { text: '审核', color: 'cyan' },
};

const AuditLogPage: React.FC = () => {
  const [loading, setLoading] = useState(false);
  const [dataSource, setDataSource] = useState<AuditLogDTO[]>([]);
  const [total, setTotal] = useState(0);
  const [params, setParams] = useState<AuditLogQueryDTO>({ page: 1, pageSize: 10 });

  const fetchData = async () => {
    setLoading(true);
    try {
      const result = await queryAuditLogs(params);
      setDataSource(result.items);
      setTotal(result.total);
    } catch {
      message.error('获取审计日志失败');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchData();
  }, [params]);

  const columns: ProColumns<AuditLogDTO>[] = [
    { title: 'ID', dataIndex: 'id', width: 80, ellipsis: true },
    { title: '用户', dataIndex: 'username', width: 120 },
    {
      title: '操作',
      dataIndex: 'action',
      width: 100,
      render: (action: AuditAction) => {
        const a = actionMap[action] || { text: action, color: 'default' };
        return <Tag color={a.color}>{a.text}</Tag>;
      },
    },
    { title: '模块', dataIndex: 'module', width: 120 },
    { title: '资源名称', dataIndex: 'resourceName', width: 150, ellipsis: true },
    { title: '详情', dataIndex: 'details', width: 200, ellipsis: true },
    { title: 'IP', dataIndex: 'ip', width: 140 },
    {
      title: '操作时间',
      dataIndex: 'createdAt',
      width: 180,
      render: (v: string) => (v ? new Date(v).toLocaleString() : '-'),
    },
  ];

  return (
    <ProTable<AuditLogDTO>
      headerTitle="审计日志"
      rowKey="id"
      columns={columns}
      dataSource={dataSource}
      loading={loading}
      search={false}
      pagination={{
        total,
        current: params.page,
        pageSize: params.pageSize,
        onChange: (page, pageSize) => setParams({ ...params, page, pageSize }),
      }}
    />
  );
};

export default AuditLogPage;

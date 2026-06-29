import React, { useEffect, useState } from 'react';
import { ProTable, ProColumns } from '@ant-design/pro-components';
import { Tag, message, Popconfirm } from 'antd';
import { queryArchives, deleteArchive } from '../api';
import { ArchiveDTO, ArchiveQueryDTO, ArchiveStatus } from '../types';

const statusMap: Record<ArchiveStatus, { text: string; color: string }> = {
  [ArchiveStatus.Active]: { text: '活跃', color: 'green' },
  [ArchiveStatus.Closed]: { text: '已关闭', color: 'default' },
};

const ArchiveListPage: React.FC = () => {
  const [loading, setLoading] = useState(false);
  const [dataSource, setDataSource] = useState<ArchiveDTO[]>([]);
  const [total, setTotal] = useState(0);
  const [params, setParams] = useState<ArchiveQueryDTO>({ page: 1, pageSize: 10 });

  const fetchData = async () => {
    setLoading(true);
    try {
      const result = await queryArchives(params);
      setDataSource(result.items);
      setTotal(result.total);
    } catch {
      message.error('获取归档列表失败');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchData();
  }, [params]);

  const handleDelete = async (id: string) => {
    try {
      await deleteArchive(id);
      message.success('删除成功');
      fetchData();
    } catch {
      message.error('删除失败');
    }
  };

  const columns: ProColumns<ArchiveDTO>[] = [
    { title: 'ID', dataIndex: 'id', width: 80, ellipsis: true },
    { title: '归档名称', dataIndex: 'name', width: 200 },
    { title: '文档数量', dataIndex: 'documentCount', width: 100 },
    {
      title: '状态',
      dataIndex: 'status',
      width: 100,
      render: (status: ArchiveStatus) => {
        const s = statusMap[status] || { text: status, color: 'default' };
        return <Tag color={s.color}>{s.text}</Tag>;
      },
    },
    {
      title: '创建时间',
      dataIndex: 'createdAt',
      width: 180,
      render: (v: string) => (v ? new Date(v).toLocaleString() : '-'),
    },
    {
      title: '操作',
      width: 120,
      render: (_, record) => (
        <Popconfirm title="确定删除？" onConfirm={() => handleDelete(record.id)}>
          <a>删除</a>
        </Popconfirm>
      ),
    },
  ];

  return (
    <ProTable<ArchiveDTO>
      headerTitle="归档列表"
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

export default ArchiveListPage;

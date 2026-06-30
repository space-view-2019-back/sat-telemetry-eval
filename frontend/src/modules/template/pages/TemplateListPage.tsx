import React, { useEffect, useState } from 'react';
import { ProTable, ProColumns } from '@ant-design/pro-components';
import { Tag, message, Popconfirm } from 'antd';
import { queryTemplates, deleteTemplate } from '../api';
import { TemplateDTO, TemplateQueryDTO, TemplateStatus } from '../types';

const statusMap: Record<TemplateStatus, { text: string; color: string }> = {
  [TemplateStatus.Draft]: { text: '草稿', color: 'default' },
  [TemplateStatus.Active]: { text: '启用', color: 'green' },
  [TemplateStatus.Archived]: { text: '已归档', color: 'purple' },
};

const TemplateListPage: React.FC = () => {
  const [loading, setLoading] = useState(false);
  const [dataSource, setDataSource] = useState<TemplateDTO[]>([]);
  const [total, setTotal] = useState(0);
  const [params, setParams] = useState<TemplateQueryDTO>({ page: 1, pageSize: 10 });

  const fetchData = async () => {
    setLoading(true);
    try {
      const result = await queryTemplates(params);
      setDataSource(result.items);
      setTotal(result.total);
    } catch {
      message.error('获取模板列表失败');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchData();
  }, [params]);

  const handleDelete = async (id: string) => {
    try {
      await deleteTemplate(id);
      message.success('删除成功');
      fetchData();
    } catch {
      message.error('删除失败');
    }
  };

  const columns: ProColumns<TemplateDTO>[] = [
    { title: 'ID', dataIndex: 'id', width: 80, ellipsis: true },
    { title: '模板名称', dataIndex: 'name', width: 200 },
    {
      title: '状态',
      dataIndex: 'status',
      width: 100,
      render: (status: TemplateStatus) => {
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
      title: '更新时间',
      dataIndex: 'updatedAt',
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
    <ProTable<TemplateDTO>
      headerTitle="模板列表"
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

export default TemplateListPage;

import React, { useEffect, useState } from 'react';
import { ProTable, ProColumns } from '@ant-design/pro-components';
import { Tag, message } from 'antd';
import { queryReviews } from '../api';
import { ReviewDTO, ReviewQueryDTO, ReviewStatus } from '../types';

const statusMap: Record<ReviewStatus, { text: string; color: string }> = {
  [ReviewStatus.Pending]: { text: '待审核', color: 'orange' },
  [ReviewStatus.Approved]: { text: '已通过', color: 'green' },
  [ReviewStatus.Rejected]: { text: '已驳回', color: 'red' },
  [ReviewStatus.Cancelled]: { text: '已取消', color: 'default' },
};

const ReviewListPage: React.FC = () => {
  const [loading, setLoading] = useState(false);
  const [dataSource, setDataSource] = useState<ReviewDTO[]>([]);
  const [total, setTotal] = useState(0);
  const [params, setParams] = useState<ReviewQueryDTO>({ page: 1, pageSize: 10 });

  const fetchData = async () => {
    setLoading(true);
    try {
      const result = await queryReviews(params);
      setDataSource(result.items);
      setTotal(result.total);
    } catch {
      message.error('获取审核列表失败');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchData();
  }, [params]);

  const columns: ProColumns<ReviewDTO>[] = [
    { title: 'ID', dataIndex: 'id', width: 80, ellipsis: true },
    { title: '文档标题', dataIndex: 'documentTitle', width: 200 },
    { title: '审核人', dataIndex: 'reviewerName', width: 120 },
    {
      title: '状态',
      dataIndex: 'status',
      width: 100,
      render: (status: ReviewStatus) => {
        const s = statusMap[status] || { text: status, color: 'default' };
        return <Tag color={s.color}>{s.text}</Tag>;
      },
    },
    { title: '审核意见', dataIndex: 'comment', width: 200, ellipsis: true },
    {
      title: '创建时间',
      dataIndex: 'createdAt',
      width: 180,
      render: (v: string) => (v ? new Date(v).toLocaleString() : '-'),
    },
  ];

  return (
    <ProTable<ReviewDTO>
      headerTitle="审核列表"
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

export default ReviewListPage;

import React, { useMemo, useState } from 'react';
import { ProTable, ProColumns } from '@ant-design/pro-components';
import { Tag, Button } from 'antd';
import { EyeOutlined, SettingOutlined } from '@ant-design/icons';
import { history } from '@umijs/max';
import { mockReportList } from './mock';
import type { ReportListItem } from './types';
import './DailyReport.css';

const STATUS_MAP: Record<ReportListItem['status'], { text: string; color: string }> = {
  completed: { text: '已完成', color: 'green' },
  in_progress: { text: '进行中', color: 'blue' },
  draft: { text: '草稿', color: 'default' },
};

const ReportListPage: React.FC = () => {
  const [searchText, setSearchText] = useState('');

  const filteredData = useMemo(() => {
    if (!searchText.trim()) return mockReportList;
    const keyword = searchText.toLowerCase();
    return mockReportList.filter(
      (item) =>
        item.reportDate.includes(keyword) ||
        item.reportTitle.toLowerCase().includes(keyword),
    );
  }, [searchText]);

  const columns: ProColumns<ReportListItem>[] = [
    {
      title: '报告日期',
      dataIndex: 'reportDate',
      width: 140,
      sorter: (a, b) => a.reportDate.localeCompare(b.reportDate),
      defaultSortOrder: 'descend',
    },
    {
      title: '报告标题',
      dataIndex: 'reportTitle',
      ellipsis: true,
    },
    {
      title: '状态',
      dataIndex: 'status',
      width: 100,
      filters: [
        { text: '已完成', value: 'completed' },
        { text: '进行中', value: 'in_progress' },
        { text: '草稿', value: 'draft' },
      ],
      onFilter: (value, record) => record.status === value,
      render: (_, record) => {
        const config = STATUS_MAP[record.status];
        return <Tag color={config.color}>{config.text}</Tag>;
      },
    },
    {
      title: '创建时间',
      dataIndex: 'createdAt',
      width: 180,
      render: (_, record) => new Date(record.createdAt).toLocaleString('zh-CN'),
    },
    {
      title: '更新时间',
      dataIndex: 'updatedAt',
      width: 180,
      render: (_, record) => new Date(record.updatedAt).toLocaleString('zh-CN'),
    },
    {
      title: '操作',
      key: 'action',
      width: 100,
      render: (_, record) => (
        <Button
          type="link"
          icon={<EyeOutlined />}
          onClick={() => history.push(`/daily-report/${record.id}`)}
        >
          查看
        </Button>
      ),
    },
  ];

  return (
    <div style={{ height: '100%', display: 'flex', flexDirection: 'column' }}>
    <ProTable<ReportListItem>
      headerTitle={
        <input
          placeholder="搜索日期或标题"
          value={searchText}
          onChange={(e) => setSearchText(e.target.value)}
          style={{
            width: 220,
            padding: '4px 11px',
            border: '1px solid #d9d9d9',
            borderRadius: 6,
            fontSize: 14,
            lineHeight: '22px',
          }}
        />
      }
      rowKey="id"
      columns={columns}
      dataSource={filteredData}
      search={false}
      toolBarRender={() => [
        <Button
          key="rules"
          type="primary"
          icon={<SettingOutlined />}
          onClick={() => history.push('/daily-report/rules')}
        >
          参数规则配置
        </Button>,
      ]}
      pagination={{
        pageSize: 10,
        showSizeChanger: true,
        showTotal: (total) => `共 ${total} 条`,
      }}
      onRow={(record) => ({
        onClick: () => history.push(`/daily-report/${record.id}`),
        style: { cursor: 'pointer' },
      })}
    />
    </div>
  );
};

export default ReportListPage;

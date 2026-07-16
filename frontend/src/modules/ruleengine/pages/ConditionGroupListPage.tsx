import React, { useEffect, useState } from 'react';
import { ProTable, ProColumns } from '@ant-design/pro-components';
import { Button, Space, Tag, Popconfirm, message } from 'antd';
import { PlusOutlined, DeleteOutlined, StopOutlined, PlayCircleOutlined } from '@ant-design/icons';
import { useNavigate } from 'react-router-dom';
import { listConditionGroups, deleteConditionGroup, toggleConditionGroupStatus } from '../api';
import type { ConditionGroupResponse, ConditionGroupListRequest } from '../types';

const ruleTypeMap: Record<string, { label: string; color: string }> = {
  STY: { label: '型号通用', color: 'blue' },
  SAT: { label: '卫星专属', color: 'purple' },
};

const ConditionGroupListPage: React.FC = () => {
  const navigate = useNavigate();
  const [loading, setLoading] = useState(false);
  const [dataSource, setDataSource] = useState<ConditionGroupResponse[]>([]);
  const [total, setTotal] = useState(0);
  const [params, setParams] = useState<ConditionGroupListRequest>({ page: 1, page_size: 20 });

  const fetchData = async () => {
    setLoading(true);
    try {
      const result = await listConditionGroups(params);
      setDataSource(result.list || []);
      setTotal(result.total || 0);
    } catch (error) {
      message.error('获取条件组合列表失败');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchData();
  }, [params]);

  const handleDelete = async (record: ConditionGroupResponse) => {
    try {
      await deleteConditionGroup(record.code);
      message.success('删除成功');
      fetchData();
    } catch (error) {
      message.error('删除失败');
    }
  };

  const handleToggleStatus = async (record: ConditionGroupResponse) => {
    try {
      await toggleConditionGroupStatus(record.code);
      message.success('状态切换成功');
      fetchData();
    } catch (error) {
      message.error('状态切换失败');
    }
  };

  const columns: ProColumns<ConditionGroupResponse>[] = [
    {
      title: '组合代码',
      dataIndex: 'code',
      width: 260,
      render: (text, record) => (
        <a onClick={() => navigate(`/rule-engine/condition-group/detail/${record.code}`)}>
          {text as string}
        </a>
      ),
    },
    {
      title: '组合名称',
      dataIndex: 'name',
      width: 200,
    },
    {
      title: '监视类型',
      dataIndex: 'rule_type',
      width: 100,
      valueEnum: {
        STY: { text: '型号通用' },
        SAT: { text: '卫星专属' },
      },
      render: (_, record) => {
        const rt = ruleTypeMap[record.rule_type];
        return rt ? <Tag color={rt.color}>{rt.label}</Tag> : (record.rule_type || '-');
      },
    },
    {
      title: '目标对象',
      dataIndex: 'target_object',
      width: 120,
      search: false,
      render: (text) => (text as string) || '-',
    },
    {
      title: '状态',
      dataIndex: 'status',
      width: 100,
      valueType: 'select',
      valueEnum: {
        ENABLED: { text: '已启用', status: 'Success' },
        DISABLED: { text: '已禁用', status: 'Default' },
      },
      render: (_, record) => (
        <Tag color={record.status === 'ENABLED' ? 'green' : 'default'}>
          {record.status === 'ENABLED' ? '已启用' : '已禁用'}
        </Tag>
      ),
    },
    {
      title: '更新时间',
      dataIndex: 'updated_at',
      width: 170,
      search: false,
      render: (text) => text ? new Date((text as number) * 1000).toLocaleString() : '-',
    },
    {
      title: '操作',
      width: 220,
      search: false,
      render: (_, record) => (
        <Space>
          <a onClick={() => navigate(`/rule-engine/condition-group/detail/${record.code}`)}>
            编辑
          </a>
          <Popconfirm
            title={record.status === 'ENABLED' ? '确定禁用此组合？' : '确定启用此组合？'}
            onConfirm={() => handleToggleStatus(record)}
          >
            <a style={{ color: record.status === 'ENABLED' ? '#faad14' : '#52c41a' }}>
              {record.status === 'ENABLED' ? <><StopOutlined /> 禁用</> : <><PlayCircleOutlined /> 启用</>}
            </a>
          </Popconfirm>
          <Popconfirm title="确定删除此组合？删除后不可恢复。" onConfirm={() => handleDelete(record)}>
            <a style={{ color: '#ff4d4f' }}><DeleteOutlined /> 删除</a>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  return (
    <ProTable<ConditionGroupResponse>
      headerTitle="条件组合管理"
      rowKey="id"
      columns={columns}
      dataSource={dataSource}
      loading={loading}
      search={{ labelWidth: 'auto', defaultCollapsed: false }}
      pagination={{
        total,
        current: params.page,
        pageSize: params.page_size,
        showSizeChanger: true,
        showTotal: (t) => `共 ${t} 条`,
        onChange: (page, pageSize) => setParams({ ...params, page, page_size: pageSize }),
      }}
      request={async (searchParams) => {
        const { current, pageSize, status } = searchParams;
        setParams({
          page: current || 1,
          page_size: pageSize || 20,
          status: status as string,
        });
        return { success: true };
      }}
      toolBarRender={() => [
        <Button type="primary" key="create" onClick={() => navigate('/rule-engine/condition-group/detail/_new')}>
          <PlusOutlined /> 新建条件组合
        </Button>,
      ]}
    />
  );
};

export default ConditionGroupListPage;

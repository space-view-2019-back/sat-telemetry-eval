import React, { useEffect, useState } from 'react';
import { ProTable, ProColumns } from '@ant-design/pro-components';
import { Button, Space, Tag, Popconfirm, message } from 'antd';
import { PlusOutlined, SettingOutlined, DeleteOutlined, StopOutlined, PlayCircleOutlined, HistoryOutlined, ApartmentOutlined } from '@ant-design/icons';
import { useNavigate } from 'react-router-dom';
import { listRuleSets, publishRule, getDefinitions, deleteRuleSet, toggleRuleSetStatus } from '../api';
import type { RuleSetResponse, RuleSetListRequest, AlgorithmDefinition } from '../types';
import { RuleSetStatus } from '../types';

const RuleSetListPage: React.FC = () => {
  const navigate = useNavigate();
  const [loading, setLoading] = useState(false);
  const [dataSource, setDataSource] = useState<RuleSetResponse[]>([]);
  const [total, setTotal] = useState(0);
  const [params, setParams] = useState<RuleSetListRequest>({ page: 1, page_size: 20 });
  const [algorithms, setAlgorithms] = useState<AlgorithmDefinition[]>([]);

  useEffect(() => {
    getDefinitions().then((res) => {
      setAlgorithms(res.data || []);
    }).catch(() => {});
  }, []);

  const fetchData = async () => {
    setLoading(true);
    try {
      const result = await listRuleSets(params);
      setDataSource(result.list || []);
      setTotal(result.total || 0);
    } catch (error) {
      message.error('获取监视列表失败');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchData();
  }, [params]);

  const handlePublish = async (record: RuleSetResponse) => {
    try {
      await publishRule(record.code);
      message.success(`监视发布成功`);
      fetchData();
    } catch (error) {
      message.error('发布失败');
    }
  };

  const handleToggleStatus = async (record: RuleSetResponse) => {
    try {
      await toggleRuleSetStatus(record.code);
      message.success(`状态切换成功`);
      fetchData();
    } catch (error) {
      message.error('状态切换失败');
    }
  };

  const handleDelete = async (record: RuleSetResponse) => {
    try {
      await deleteRuleSet(record.code);
      message.success('删除成功');
      fetchData();
    } catch (error) {
      message.error('删除失败');
    }
  };

  const algorithmNameMap = algorithms.reduce((acc, algo) => {
    acc[algo.code] = algo.name;
    return acc;
  }, {} as Record<string, string>);

  const ruleTypeMap: Record<string, { label: string; color: string }> = {
    STY: { label: '型号通用', color: 'blue' },
    SAT: { label: '卫星专属', color: 'purple' },
  };

  const columns: ProColumns<RuleSetResponse>[] = [
    {
      title: '监视代码',
      dataIndex: 'code',
      width: 280,
      render: (text, record) => (
        <a onClick={() => navigate(`/rule-engine/detail/${record.code}`)}>
          {text as string}
        </a>
      ),
    },
    {
      title: '监视名称',
      dataIndex: 'name',
      width: 160,
    },
    {
      title: '监视类型',
      dataIndex: 'rule_type',
      width: 100,
      valueType: 'select',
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
      title: '算法',
      dataIndex: 'algorithm_code',
      width: 180,
      valueType: 'select',
      fieldProps: {
        options: algorithms.map((a) => ({ label: a.name, value: a.code })),
      },
      render: (_, record) => algorithmNameMap[record.algorithm_code] || record.algorithm_code || '-',
    },
    {
      title: '关联参数',
      dataIndex: 'param_codes',
      width: 200,
      search: false,
      render: (text) => {
        const val = text as string;
        return val ? <span style={{ fontSize: 12, color: '#666' }}>{val}</span> : '-';
      },
    },
    {
      title: '当前版本',
      dataIndex: 'current_version',
      width: 100,
      search: false,
      render: (text) => (text as number) > 0 ? `v${text}` : '-',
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
        <Tag color={record.status === RuleSetStatus.Enabled ? 'green' : 'default'}>
          {record.status === RuleSetStatus.Enabled ? '已启用' : '已禁用'}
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
      width: 340,
      search: false,
      render: (_, record) => (
        <Space>
          <a onClick={() => navigate(`/rule-engine/detail/${record.code}`)}>
            <SettingOutlined /> 编辑
          </a>
          <a onClick={() => navigate(`/rule-engine/detail/${record.code}#versions`)}>
            <HistoryOutlined /> 版本历史
            {(record.version_count ?? 0) > 0 && <span style={{ marginLeft: 2, fontSize: 11, color: '#999' }}>({record.version_count})</span>}
          </a>
          {record.current_version > 0 && record.status === RuleSetStatus.Disabled && (
            <Popconfirm title="确定发布此监视？" onConfirm={() => handlePublish(record)}>
              <a style={{ color: '#52c41a' }}>发布</a>
            </Popconfirm>
          )}
          <Popconfirm
            title={record.status === RuleSetStatus.Enabled ? '确定禁用此监视？' : '确定启用此监视？'}
            onConfirm={() => handleToggleStatus(record)}
          >
            <a style={{ color: record.status === RuleSetStatus.Enabled ? '#faad14' : '#52c41a' }}>
              {record.status === RuleSetStatus.Enabled ? <><StopOutlined /> 禁用</> : <><PlayCircleOutlined /> 启用</>}
            </a>
          </Popconfirm>
          <Popconfirm title="确定删除此监视？删除后不可恢复。" onConfirm={() => handleDelete(record)}>
            <a style={{ color: '#ff4d4f' }}><DeleteOutlined /> 删除</a>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  return (
    <ProTable<RuleSetResponse>
      headerTitle="监视管理"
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
        const { current, pageSize, algorithm_code, status } = searchParams;
        setParams({
          page: current || 1,
          page_size: pageSize || 20,
          algorithm_code: algorithm_code as string,
          status: status as string,
        });
        return { success: true };
      }}
      toolBarRender={() => [
        <Button type="primary" key="create" onClick={() => navigate('/rule-engine/detail/_new')}>
          <PlusOutlined /> 新建监视
        </Button>,
        <Button key="condition-group" onClick={() => navigate('/rule-engine/condition-group/list')}>
          <ApartmentOutlined /> 条件组合
        </Button>,
      ]}
    />
  );
};

export default RuleSetListPage;

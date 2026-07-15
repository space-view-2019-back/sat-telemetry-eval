import React, { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { ProTable, ProColumns, ActionType } from '@ant-design/pro-table';
import { PageContainer } from '@ant-design/pro-components';
import { Cascader, Select, Tag, Splitter, message } from 'antd';
import { fetchStyles, fetchMonitorJudges, fetchVersionChildren } from '../api';
import { useJudgeStore } from '../store';
import type { MonitorJudgeItem, StyleOption } from '../types';
import JudgePackageList from '../components/JudgePackageList';

const typeMap: Record<string, { label: string; color: string }> = {
  usu: { label: '模拟量', color: 'blue' },
  nocmd: { label: '数字量', color: 'green' },
};

const MonitorJudgePage: React.FC = () => {
  const actionRef = useRef<ActionType>();
  const {
    selectedStyleCode, styles,
    selectedParentGUID,
    selectedParaClassGUID,
    setSelectedStyleCode, setStyles,
    setSelectedParentGUID,
    setSelectedParaClassGUID,
  } = useJudgeStore();
  const [loading, setLoading] = useState(false);
  const [dataSource, setDataSource] = useState<MonitorJudgeItem[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);
  const [keyword, setKeyword] = useState('');
  const [typeFilter, setTypeFilter] = useState<string>('');
  const [cascaderOptions, setCascaderOptions] = useState<{ label: string; value: string; isLeaf: boolean; nodeType?: string; styleGUID?: string }[]>([]);
  const [cascaderValue, setCascaderValue] = useState<(string | number)[] | undefined>(undefined);

  // 加载型号列表
  useEffect(() => {
    fetchStyles()
      .then((data) => {
        const list = data || [];
        setStyles(list);
        if (list.length > 0 && !selectedStyleCode) {
          setSelectedStyleCode(list[0].styleCode);
        }
      })
      .catch(() => message.error('加载型号列表失败'));
  }, []);

  // 构建级联选项（G_STYLE 带 nodeType 和 styleGUID）
  useEffect(() => {
    setCascaderOptions(
      styles.map((s: StyleOption) => ({
        label: `${s.styleName} (${s.styleCode})`,
        value: s.styleCode,
        isLeaf: false,
        nodeType: 'style',
        styleGUID: s.styleGUID,
      })),
    );
  }, [styles]);

  // 动态加载版本树子节点（G_STYLE → G_BATH / G_SATELLITE, G_BATH → G_SATELLITE）
  const loadData = async (selectedOptions: any[]) => {
    const targetOption = selectedOptions[selectedOptions.length - 1];
    if (!targetOption || targetOption.children) return;
    targetOption.loading = true;
    setCascaderOptions([...cascaderOptions]);
    try {
      const parentType = targetOption.nodeType;
      const parentGUID = parentType === 'style' ? targetOption.styleGUID : targetOption.value;
      const data = await fetchVersionChildren(parentGUID, parentType);
      const list = data || [];
      targetOption.children = list.map((node) => ({
        label: node.label,
        value: node.value,
        isLeaf: node.isLeaf,
        nodeType: node.nodeType,
      }));
    } catch {
      message.error('加载版本树失败');
    } finally {
      targetOption.loading = false;
      setCascaderOptions([...cascaderOptions]);
    }
  };

  // 级联选择变更：任意层级均可选中，末级 GUID 作为 parentGUID
  const handleCascaderChange = (value: (string | number)[] | undefined) => {
    setCascaderValue(value);
    if (!value || value.length === 0) {
      setSelectedStyleCode('');
      setSelectedParentGUID('');
      setSelectedParaClassGUID('');
      setPage(1);
      return;
    }

    const styleCode = String(value[0]);
    setSelectedStyleCode(styleCode);

    if (value.length === 1) {
      const style = styles.find((s) => s.styleCode === styleCode);
      setSelectedParentGUID(style?.styleGUID || '');
    } else {
      setSelectedParentGUID(String(value[value.length - 1]));
    }
    setSelectedParaClassGUID('');
    setPage(1);
  };

  // 加载数据
  const fetchData = useCallback(async () => {
    if (!selectedStyleCode || !selectedParentGUID) return;
    setLoading(true);
    try {
      const result = await fetchMonitorJudges({
        styleCode: selectedStyleCode,
        parentGUID: selectedParentGUID || undefined,
        paraClassGUID: selectedParaClassGUID || undefined,
        page,
        pageSize,
        keyword: keyword || undefined,
        type: typeFilter || undefined,
      });
      setDataSource(result?.items || []);
      setTotal(Number(result?.total) || 0);
    } catch (err: unknown) {
      const errorMsg = err instanceof Error ? err.message : '未知错误';
      message.error(`加载数据失败: ${errorMsg}`);
    } finally {
      setLoading(false);
    }
  }, [selectedStyleCode, selectedParentGUID, selectedParaClassGUID, page, pageSize, keyword, typeFilter]);

  useEffect(() => {
    fetchData();
  }, [fetchData]);

  const columns: ProColumns<MonitorJudgeItem>[] = useMemo(
    () => [
      {
        title: '判读编码',
        dataIndex: 'jugCode',
        width: 200,
        ellipsis: true,
      },
      {
        title: '判读描述',
        dataIndex: 'jugDesc',
        width: 300,
        ellipsis: true,
        render: (text) => (text as string) || '-',
      },
      {
        title: '算法名称',
        dataIndex: 'algorithmName',
        width: 180,
        search: false,
        render: (text) => (text as string) || '-',
      },
      {
        title: '分类名称',
        dataIndex: 'judgeClassName',
        width: 150,
        search: false,
        render: (text) => (text as string) || '-',
      },
      {
        title: '类型',
        dataIndex: 'type',
        width: 100,
        valueType: 'select',
        valueEnum: {
          usu: { text: '模拟量' },
          nocmd: { text: '数字量' },
        },
        render: (_, record) => {
          const t = typeMap[record.type];
          return t ? <Tag color={t.color}>{t.label}</Tag> : record.type;
        },
      },
      {
        title: '超时时间',
        dataIndex: 'timeOut',
        width: 120,
        search: false,
        render: (text) => (text as string) || '-',
      },
    ],
    [],
  );

  return (
    <PageContainer
      title="常监视判读规则"
      subTitle="从 AIT 数据库加载常监视判读规则数据"
    >
      <Splitter style={{ height: 'calc(100vh - 220px)', background: '#fff', borderRadius: 8 }}>
        <Splitter.Panel defaultSize={260} min={200} collapsible>
          <div style={{ padding: 8, height: '100%', overflow: 'auto' }}>
            <JudgePackageList
              styleCode={selectedStyleCode}
              selectedParaClassGUID={selectedParaClassGUID}
              onSelect={(guid) => {
                setSelectedParaClassGUID(guid);
                setPage(1);
              }}
              headerExtra={
                <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
                  <Cascader
                    style={{ width: '100%' }}
                    placeholder="请选择型号→批次→卫星"
                    options={cascaderOptions}
                    loadData={loadData}
                    value={cascaderValue}
                    onChange={handleCascaderChange}
                    changeOnSelect
                    showSearch
                  />
                  <Select
                    style={{ width: '100%' }}
                    value={typeFilter}
                    onChange={(v) => {
                      setTypeFilter(v);
                      setPage(1);
                    }}
                    options={[
                      { label: '全部类型', value: '' },
                      { label: '模拟量', value: 'usu' },
                      { label: '数字量', value: 'nocmd' },
                    ]}
                  />
                </div>
              }
            />
          </div>
        </Splitter.Panel>
        <Splitter.Panel>
          <div style={{ padding: '0 8px', height: '100%', display: 'flex', flexDirection: 'column' }}>
            <ProTable<MonitorJudgeItem>
              headerTitle="常监视判读规则列表"
              actionRef={actionRef}
              rowKey={(record) => `${record.type}-${record.guid}`}
              columns={columns}
              dataSource={dataSource}
              loading={loading}
              search={{
                labelWidth: 'auto',
                defaultCollapsed: false,
                onSubmit: (params) => {
                  setKeyword(params.jugCode || params.jugDesc || '');
                  setPage(1);
                },
                onReset: () => {
                  setKeyword('');
                  setPage(1);
                },
              }}
              pagination={{
                total,
                current: page,
                pageSize,
                showSizeChanger: true,
                onChange: (p, ps) => {
                  setPage(p);
                  setPageSize(ps);
                },
              }}
              toolBarRender={() => []}
              options={{ density: true, reload: () => fetchData() }}
              style={{ flex: 1 }}
            />
          </div>
        </Splitter.Panel>
      </Splitter>
    </PageContainer>
  );
};

export default MonitorJudgePage;
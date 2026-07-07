import React, { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { ProTable, ProColumns, ActionType } from '@ant-design/pro-table';
import { PageContainer } from '@ant-design/pro-components';
import { Cascader, Tag, Splitter, message } from 'antd';
import { EyeOutlined } from '@ant-design/icons';
import { fetchStyles, fetchCommandJudges, fetchVersionChildren } from '../api';
import { useJudgeStore } from '../store';
import type { CommandJudgeItem, StyleOption } from '../types';
import JudgeDetailDrawer from '../components/JudgeDetailDrawer';
import CmdClassList from '../components/CmdClassList';

const CommandJudgePage: React.FC = () => {
  const actionRef = useRef<ActionType>();
  const {
    selectedStyleCode, styles,
    selectedParentGUID,
    selectedCmdClassGUID,
    setSelectedStyleCode, setStyles,
    setSelectedParentGUID,
    setSelectedCmdClassGUID,
  } = useJudgeStore();
  const [loading, setLoading] = useState(false);
  const [dataSource, setDataSource] = useState<CommandJudgeItem[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);
  const [keyword, setKeyword] = useState('');
  const [cascaderOptions, setCascaderOptions] = useState<{ label: string; value: string; isLeaf: boolean; nodeType?: string; styleGUID?: string }[]>([]);
  const [cascaderValue, setCascaderValue] = useState<(string | number)[] | undefined>(undefined);

  // 详情抽屉状态
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [selectedCmdGUID, setSelectedCmdGUID] = useState<string | null>(null);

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
      const parentType = targetOption.nodeType; // 'style' or 'bath'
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
      setSelectedCmdClassGUID('');
      setPage(1);
      return;
    }

    const styleCode = String(value[0]);
    setSelectedStyleCode(styleCode);

    if (value.length === 1) {
      // 仅选中 G_STYLE：用 styleGUID 作为 parentGUID
      const style = styles.find((s) => s.styleCode === styleCode);
      setSelectedParentGUID(style?.styleGUID || '');
    } else {
      // 末级即 parentGUID（G_BATH 或 G_SATELLITE）
      setSelectedParentGUID(String(value[value.length - 1]));
    }
    setSelectedCmdClassGUID('');
    setPage(1);
  };

  // 加载数据
  const fetchData = useCallback(async () => {
    if (!selectedStyleCode || !selectedParentGUID) return;
    setLoading(true);
    try {
      const result = await fetchCommandJudges({
        styleCode: selectedStyleCode,
        parentGUID: selectedParentGUID,
        cmdClassGUID: selectedCmdClassGUID || undefined,
        page,
        pageSize,
        keyword: keyword || undefined,
      });
      setDataSource(result?.items || []);
      setTotal(Number(result?.total) || 0);
    } catch (err: unknown) {
      const errorMsg = err instanceof Error ? err.message : '未知错误';
      message.error(`加载数据失败: ${errorMsg}`);
    } finally {
      setLoading(false);
    }
  }, [selectedStyleCode, selectedParentGUID, selectedCmdClassGUID, page, pageSize, keyword]);

  useEffect(() => {
    fetchData();
  }, [fetchData]);

  const handleViewDetail = (record: CommandJudgeItem) => {
    setSelectedCmdGUID(record.cmdGUID);
    setDrawerOpen(true);
  };

  const columns: ProColumns<CommandJudgeItem>[] = useMemo(
    () => [
      {
        title: '指令编码',
        dataIndex: 'cmdCode',
        width: 180,
        ellipsis: true,
      },
      {
        title: '指令名称',
        dataIndex: 'cmdName',
        width: 200,
        ellipsis: true,
      },
      {
        title: '判据号列表',
        dataIndex: 'judgeCodes',
        width: 300,
        search: false,
        ellipsis: true,
        render: (text) => (
          <span style={{ color: '#888', fontSize: 12 }}>{(text as string) || '-'}</span>
        ),
      },
      {
        title: '判据数量',
        dataIndex: 'judgeCount',
        width: 100,
        search: false,
        render: (text) => (
          <Tag color="blue">{text as string}</Tag>
        ),
      },
      {
        title: '操作',
        width: 80,
        search: false,
        render: (_, record) => (
          <a onClick={() => handleViewDetail(record)}>
            <EyeOutlined /> 详情
          </a>
        ),
      },
    ],
    [],
  );

  return (
    <PageContainer
      title="指令关联判读参数"
      subTitle="从 AIT 数据库加载指令关联判读参数数据"
    >
      <Splitter style={{ height: 'calc(100vh - 220px)', background: '#fff', borderRadius: 8 }}>
        <Splitter.Panel defaultSize={260} min={200} collapsible>
          <div style={{ padding: 8, height: '100%', overflow: 'auto' }}>
            <CmdClassList
              styleCode={selectedStyleCode}
              selectedCmdClassGUID={selectedCmdClassGUID}
              onSelect={(guid) => {
                setSelectedCmdClassGUID(guid);
                setPage(1);
              }}
              headerExtra={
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
              }
            />
          </div>
        </Splitter.Panel>
        <Splitter.Panel>
          <div style={{ padding: '0 8px', height: '100%', display: 'flex', flexDirection: 'column' }}>
            <ProTable<CommandJudgeItem>
              headerTitle="指令关联判读参数列表"
              actionRef={actionRef}
              rowKey="cmdGUID"
              columns={columns}
              dataSource={dataSource}
              loading={loading}
              search={{
                labelWidth: 'auto',
                defaultCollapsed: false,
                onSubmit: (params) => {
                  setKeyword(params.cmdCode || params.cmdName || '');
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

      <JudgeDetailDrawer
        open={drawerOpen}
        onClose={() => setDrawerOpen(false)}
        styleCode={selectedStyleCode}
        cmdGUID={selectedCmdGUID}
      />
    </PageContainer>
  );
};

export default CommandJudgePage;
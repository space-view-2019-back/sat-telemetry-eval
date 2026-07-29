import React, { useCallback, useEffect, useState } from 'react';
import {
  Button,
  Card,
  Cascader,
  Empty,
  Input,
  message,
  Result,
  Space,
  Switch,
  Table,
  Tag,
  Tooltip,
  Typography,
} from 'antd';
import type { ColumnsType } from 'antd/es/table';
import {
  ArrowLeftOutlined,
  ExportOutlined,
  ReloadOutlined,
  SettingOutlined,
} from '@ant-design/icons';
import { history } from '@umijs/max';
import { useDebounceFn } from 'ahooks';
import { fetchParamRules, fetchStyles } from './api';
import { formatRuleContent, formatTimeout } from './ruleFormat';
import { useRuleOverrideStore } from './store';
import { useSatelliteStore } from '@/modules/satellite/store';
import type { ParamRuleItem } from './types';

const { Title, Text } = Typography;

const PAGE_SIZE_OPTIONS = ['20', '50', '100'];

// ===== 已选卫星缓存（规则页独立记忆所选卫星，与 ait-monitor 互不干扰） =====
const SELECTED_SAT_CACHE_KEY = 'param-rule-selected-satellite';

/** 读取缓存的选中卫星路径（数据缺失/损坏时返回空数组，不抛错） */
function readSelectedSatCache(): string[] {
  try {
    const raw = localStorage.getItem(SELECTED_SAT_CACHE_KEY);
    const parsed: unknown = raw ? JSON.parse(raw) : [];
    return Array.isArray(parsed) ? parsed.map(String) : [];
  } catch {
    return [];
  }
}

/** 写入选中卫星路径缓存 */
function writeSelectedSatCache(path: string[]): void {
  try {
    localStorage.setItem(SELECTED_SAT_CACHE_KEY, JSON.stringify(path));
  } catch {
    // localStorage 满或不可用，静默忽略
  }
}

// ===== 算法标签颜色 =====
function algorithmColor(name: string): string {
  switch (name) {
    case '区间范围':
      return 'blue';
    case '状态':
      return 'green';
    case '模加类型':
      return 'purple';
    case '变化量':
      return 'orange';
    default:
      return 'default';
  }
}

// ===== 主页面 =====
const RuleConfigPage: React.FC = () => {
  const {
    selectedStyleCode,
    selectedParentGUID,
    selectedParentLabel,
    overrides,
    setSelectedStyleCode,
    setSelectedParent,
    loadOverrides,
    toggleOverride,
    updateRemark,
    getEffectiveEnabled,
    getRemark,
    exportOverrides,
  } = useRuleOverrideStore();

  // 卫星树（与 ait-monitor 同源 /api/satellite/authed-satellites）：只读复用 options 与加载态，
  // 不写入其 selectedSatelliteIds（那是 ait-monitor 的选中态），选中态本页独立维护
  const satelliteGroups = useSatelliteStore((s) => s.satelliteGroups);
  const satelliteLoading = useSatelliteStore((s) => s.loading);
  const fetchSatelliteGroups = useSatelliteStore((s) => s.fetchSatelliteGroups);
  // 节点 value → 名称映射（缓存恢复时由路径反查卫星名）
  const satelliteNameMap = useSatelliteStore((s) => s.satelliteNameMap);

  // STYLE_GUID → styleCode 映射（级联型号节点只有 STYLE_GUID，规则接口需 styleCode 路由子数据源）
  const [styleMap, setStyleMap] = useState<Record<string, string>>({});
  // 级联单选值：单条路径 [STYLE_GUID, BATH_GUID, SATELITE_SERIALNUM]（批次为叶子时长度可能为 2）
  // 初值从本地缓存同步恢复（规则页独立记忆所选卫星，刷新/重进不丢失）
  const [cascaderValue, setCascaderValue] = useState<string[]>(() => readSelectedSatCache());
  const [rules, setRules] = useState<ParamRuleItem[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);
  const [keyword, setKeyword] = useState('');
  const [searchInput, setSearchInput] = useState('');
  const [loading, setLoading] = useState(false);
  const [loadError, setLoadError] = useState(false);

  // 级联选中 → 派生 styleCode/parentGUID/label，写入 store 驱动既有下游（loadOverrides/loadRules 不变）
  // antd 单选 Cascader：onChange(value, selectedOptions)，value 为单条路径
  // 来源：https://ant.design/components/cascader
  const applySelection = useCallback(
    (path: string[]) => {
      if (!path.length) return;
      const styleCode = styleMap[path[0]]; // STYLE_GUID → styleCode
      if (!styleCode) return; // 容错：映射缺失（树与型号列表不同步）时不写入
      const parentGUID = path[1] || ''; // BATH_GUID；批次为叶子（路径长度2）时仍成立
      const label = satelliteNameMap[path[path.length - 1]] || ''; // 末位节点名（卫星名）
      setCascaderValue(path);
      setSelectedStyleCode(styleCode);
      setSelectedParent(parentGUID, label);
      setKeyword('');
      setSearchInput('');
      setPage(1);
    },
    [styleMap, satelliteNameMap, setSelectedStyleCode, setSelectedParent],
  );

  // 级联 onChange（单选）：value 为选中路径，写入缓存并派生 store 值
  const handleCascaderChange = (value: string[]) => {
    const path = (value || []).map(String);
    writeSelectedSatCache(path);
    applySelection(path);
  };

  // 加载卫星树（与 ait-monitor 同源）+ 构建 STYLE_GUID→styleCode 映射
  useEffect(() => {
    fetchSatelliteGroups();
    fetchStyles()
      .then((data) => {
        const map: Record<string, string> = {};
        (data || []).forEach((s) => {
          map[s.styleGUID] = s.styleCode;
        });
        setStyleMap(map);
      })
      .catch(() => message.error('加载型号列表失败'));
    // 仅初始化一次
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // 树 + 映射就绪后：优先按缓存恢复选中（级联初值已同步恢复，见 useState 初值）；
  // 缓存缺失或失效（对应型号已不存在）时，默认选第一条完整路径（第一型号→其第一批次→其第一卫星）并写入缓存
  useEffect(() => {
    if (!satelliteGroups.length || Object.keys(styleMap).length === 0) return;
    let path = cascaderValue;
    if (!path.length || !styleMap[path[0]]) {
      const firstStyle = satelliteGroups[0];
      const firstBath = firstStyle?.children?.[0];
      const firstSat = firstBath?.children?.[0];
      path = [firstStyle?.value, firstBath?.value, firstSat?.value].filter(
        (v): v is string => Boolean(v),
      );
      if (path.length < 2) return;
      writeSelectedSatCache(path);
    }
    applySelection(path);
    // cascaderValue 故意不入依赖：此 effect 仅需在数据就绪时执行一次（其初值来自缓存，用户改选由 handleCascaderChange 处理）
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [satelliteGroups, styleMap, applySelection]);

  // 卫星变化 → 加载对应覆盖层并重置分页
  useEffect(() => {
    if (!selectedStyleCode || !selectedParentGUID) return;
    loadOverrides(selectedStyleCode, selectedParentGUID);
    setPage(1);
  }, [selectedStyleCode, selectedParentGUID, loadOverrides]);

  // 拉取规则列表（服务端分页/搜索）
  const loadRules = useCallback(async () => {
    if (!selectedStyleCode || !selectedParentGUID) {
      setRules([]);
      setTotal(0);
      return;
    }
    setLoading(true);
    setLoadError(false);
    try {
      const data = await fetchParamRules({
        styleCode: selectedStyleCode,
        parentGUID: selectedParentGUID,
        page,
        pageSize,
        keyword: keyword.trim() || undefined,
      });
      setRules(data?.items || []);
      setTotal(Number(data?.total || 0));
    } catch {
      setLoadError(true);
      setRules([]);
      setTotal(0);
    } finally {
      setLoading(false);
    }
  }, [selectedStyleCode, selectedParentGUID, page, pageSize, keyword]);

  useEffect(() => {
    void loadRules();
  }, [loadRules]);

  // 搜索防抖（300ms）
  const { run: handleSearch } = useDebounceFn(
    (value: string) => {
      setKeyword(value);
      setPage(1);
    },
    { wait: 300 },
  );

  // 导出当前页规则 + 覆盖层
  const handleExport = useCallback(() => {
    const payload = {
      styleCode: selectedStyleCode,
      parentGUID: selectedParentGUID,
      satelliteLabel: selectedParentLabel,
      exportedAt: new Date().toISOString(),
      rules,
      overrides: exportOverrides(),
    };
    const blob = new Blob([JSON.stringify(payload, null, 2)], { type: 'application/json' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `param-rules-${selectedStyleCode}-${selectedParentGUID}.json`;
    a.click();
    URL.revokeObjectURL(url);
    message.success(`已导出当前页 ${rules.length} 条规则及覆盖层`);
  }, [selectedStyleCode, selectedParentGUID, selectedParentLabel, rules, exportOverrides]);

  // 表格列定义
  const columns: ColumnsType<ParamRuleItem> = [
    {
      title: '参数代号',
      dataIndex: 'paraCode',
      key: 'paraCode',
      width: 110,
      sorter: (a, b) => a.paraCode.localeCompare(b.paraCode),
    },
    {
      title: '参数名称',
      dataIndex: 'paraName',
      key: 'paraName',
      // 弹性列：不设固定宽度以吸收容器剩余宽度，实现表格宽度自适应
      // 来源：https://ant.design/components/table-cn（固定头和列："建议留一列不设宽度以适应弹性布局"）
      ellipsis: true,
      render: (text: string) => text || <Text type="secondary">-</Text>,
    },
    {
      title: '判读算法',
      dataIndex: 'algorithmName',
      key: 'algorithmName',
      width: 110,
      render: (name: string) => <Tag color={algorithmColor(name)}>{name || '-'}</Tag>,
    },
    {
      title: '规则内容',
      key: 'ruleContent',
      width: 200,
      render: (_: unknown, record: ParamRuleItem) => (
        <Tooltip title={record.itemDesc || undefined}>
          <span>{formatRuleContent(record)}</span>
        </Tooltip>
      ),
    },
    {
      title: '关联指令',
      key: 'command',
      width: 200,
      ellipsis: true,
      render: (_: unknown, record: ParamRuleItem) => (
        <Tooltip title={`${record.cmdCode} ${record.cmdName}`}>
          <Text code>{record.cmdCode}</Text> {record.cmdName}
        </Tooltip>
      ),
    },
    {
      title: '判据号',
      dataIndex: 'judgeCode',
      key: 'judgeCode',
      width: 130,
    },
    {
      title: '超时/序列',
      key: 'timeoutSeq',
      width: 110,
      render: (_: unknown, record: ParamRuleItem) => (
        <Space size={4}>
          <span>{formatTimeout(record.timeout)}</span>
          {record.isEftSeq === '2301' && <Tag color="red">影响序列</Tag>}
        </Space>
      ),
    },
    {
      title: '启用',
      key: 'enabled',
      width: 70,
      render: (_: unknown, record: ParamRuleItem) => (
        <Switch
          size="small"
          checked={getEffectiveEnabled(record.itemGUID)}
          onChange={() => toggleOverride(record.itemGUID)}
        />
      ),
    },
    {
      title: '备注',
      key: 'remark',
      width: 180,
      render: (_: unknown, record: ParamRuleItem) => (
        <Input
          size="small"
          placeholder="备注"
          value={getRemark(record.itemGUID)}
          onChange={(e) => updateRemark(record.itemGUID, e.target.value)}
        />
      ),
    },
  ];

  // overrides 变化时触发重渲染（Switch/Input 状态依赖）
  void overrides;

  return (
    <div
      style={{
        padding: 24,
        background: '#f5f5f5',
        height: '100%',
        boxSizing: 'border-box',
        display: 'flex',
        flexDirection: 'column',
      }}
    >
      {/* 页面头 */}
      <div
        style={{
          background: '#fff',
          padding: '16px 24px',
          borderRadius: 8,
          marginBottom: 16,
          display: 'flex',
          justifyContent: 'space-between',
          alignItems: 'center',
          boxShadow: '0 1px 4px rgba(0,0,0,0.06)',
        }}
      >
        <Space>
          <Button icon={<ArrowLeftOutlined />} onClick={() => history.push('/daily-report')}>
            返回报告
          </Button>
          <Title level={4} style={{ margin: 0 }}>
            <SettingOutlined style={{ marginRight: 8 }} />
            参数判读规则
          </Title>
        </Space>
        <Text type="secondary">
          {selectedParentLabel ? `${selectedParentLabel} · ` : ''}共 {total} 条规则（只读，来自卫星测控配置库）
        </Text>
      </div>

      {/* 工具栏 + 表格 */}
      <Card
        style={{ flex: 1, minHeight: 0, display: 'flex', flexDirection: 'column' }}
        styles={{ body: { flex: 1, minHeight: 0, display: 'flex', flexDirection: 'column' } }}
      >
        <div style={{ marginBottom: 16 }}>
          <Space wrap>
            {/* 卫星选择：黑底胶囊标签 + 级联，样式对齐 ait-monitor（TelemetryFlexPage toolbarLabel） */}
            <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
              <div
                style={{
                  fontSize: 12,
                  background: 'rgba(0, 0, 0, 0.88)',
                  color: '#fff',
                  padding: '2px 8px',
                  borderRadius: 4,
                  minWidth: 50,
                  textAlign: 'center',
                  whiteSpace: 'nowrap',
                  flexShrink: 0,
                }}
              >
                卫星
              </div>
              <Cascader
                style={{ width: 320 }}
                placeholder="请选择型号/批次/卫星"
                options={satelliteGroups}
                value={cascaderValue}
                onChange={handleCascaderChange}
                loading={satelliteLoading}
                showSearch
                allowClear={false}
              />
            </div>
            <Input.Search
              placeholder="搜索参数/指令/判据号"
              allowClear
              style={{ width: 260 }}
              value={searchInput}
              onChange={(e) => {
                setSearchInput(e.target.value);
                handleSearch(e.target.value);
              }}
              onSearch={(value) => {
                setKeyword(value);
                setPage(1);
              }}
            />
            <Button icon={<ExportOutlined />} onClick={handleExport} disabled={!rules.length}>
              导出当前页
            </Button>
          </Space>
        </div>

        {!selectedParentGUID ? (
          <Empty description="请选择型号/批次/卫星以查看判读规则" style={{ marginTop: 80 }} />
        ) : loadError ? (
          <Result
            status="error"
            title="加载判读规则失败"
            subTitle="请检查后端服务与数据库连接"
            extra={
              <Button type="primary" icon={<ReloadOutlined />} onClick={() => void loadRules()}>
                重试
              </Button>
            }
          />
        ) : (
          <Table
            columns={columns}
            dataSource={rules}
            rowKey="itemGUID"
            loading={loading}
            pagination={{
              current: page,
              pageSize,
              total,
              showSizeChanger: true,
              pageSizeOptions: PAGE_SIZE_OPTIONS,
              showTotal: (t) => `共 ${t} 条`,
              onChange: (p, ps) => {
                setPage(p);
                setPageSize(ps);
              },
            }}
            size="middle"
            scroll={{ x: 1200 }}
          />
        )}
      </Card>
    </div>
  );
};

export default RuleConfigPage;

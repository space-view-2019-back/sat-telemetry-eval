import React, { useEffect, useMemo, useState } from 'react';
import { history } from '@umijs/max';
import { useParams } from 'react-router-dom';
import { Button, Table, Typography, Badge, Input, Card, Empty, Result } from 'antd';
import { ArrowLeftOutlined } from '@ant-design/icons';
import type { ColumnsType } from 'antd/es/table';
import { useDebounceFn } from 'ahooks';
import { fetchParamRules } from './api';
import { dailyReportData, mockReportList } from './mock';
import { formatRuleContent } from './ruleFormat';
import { useRuleOverrideStore } from './store';
import type { ParamRuleItem } from './types';
import type { FailedCommand } from './mock';
import './DailyReport.css';

const { Text } = Typography;

const data = dailyReportData;

// ===== 指令执行统计 =====
interface CommandStatsSectionProps {
  searchText?: string;
}

const CommandStatsSection: React.FC<CommandStatsSectionProps> = ({ searchText }) => {
  // 过滤失败指令
  const filteredFailedCommands = useMemo(() => {
    if (!searchText) return data.failedCommands;
    const keyword = searchText.toLowerCase();
    return data.failedCommands.filter(
      (cmd) =>
        cmd.code.toLowerCase().includes(keyword) ||
        cmd.name.toLowerCase().includes(keyword)
    );
  }, [searchText]);

  const failedColumns: ColumnsType<FailedCommand> = [
    { title: '序号', dataIndex: 'index', key: 'index', width: 60, align: 'center' },
    { title: '指令代号', dataIndex: 'code', key: 'code', width: 120 },
    { title: '指令名称', dataIndex: 'name', key: 'name' },
    {
      title: '发送时间',
      dataIndex: 'sendTime',
      key: 'sendTime',
      width: 180,
    },
    {
      title: '失败原因',
      dataIndex: 'failReason',
      key: 'failReason',
      render: (text: string) => <Text type="danger">{text}</Text>,
    },
  ];

  return (
    <Card title="指令执行情况" bordered={false} className="section-card" style={{ height: '100%', display: 'flex', flexDirection: 'column' }}>
      {filteredFailedCommands.length > 0 && (
        <div style={{ flex: 1, overflow: 'auto' }}>
          <Table
            columns={failedColumns}
            dataSource={filteredFailedCommands}
            rowKey="index"
            pagination={false}
            size="small"
            scroll={{ y: 'calc(100% - 50px)' }}
          />
        </div>
      )}
    </Card>
  );
};

// ===== 重要参数监视结果 =====

interface MonitorParamsSectionProps {
  searchText?: string;
}

const MonitorParamsSection: React.FC<MonitorParamsSectionProps> = ({ searchText }) => {
  const {
    selectedStyleCode,
    selectedParentGUID,
    selectedParentLabel,
    overrides,
    loadOverrides,
    updateRemark,
    getEffectiveEnabled,
    getRemark,
  } = useRuleOverrideStore();
  const [rules, setRules] = useState<ParamRuleItem[]>([]);
  const [loading, setLoading] = useState(false);

  // 与规则页共享的卫星选择；切换后同步加载覆盖层
  useEffect(() => {
    if (selectedStyleCode && selectedParentGUID) {
      loadOverrides(selectedStyleCode, selectedParentGUID);
    }
  }, [selectedStyleCode, selectedParentGUID, loadOverrides]);

  // 拉取当前卫星的判读规则（报告仅取前 100 条，完整规则见规则配置页）
  useEffect(() => {
    if (!selectedStyleCode || !selectedParentGUID) {
      setRules([]);
      return;
    }
    setLoading(true);
    fetchParamRules({
      styleCode: selectedStyleCode,
      parentGUID: selectedParentGUID,
      page: 1,
      pageSize: 100,
    })
      .then((res) => setRules(res?.items || []))
      .catch(() => setRules([]))
      .finally(() => setLoading(false));
  }, [selectedStyleCode, selectedParentGUID]);

  // 启用规则 + 搜索过滤 + 合并 mock 实测数据（实测数据源尚未接入，保持 mock）
  const displayParams = useMemo(() => {
    let enabledRules = rules.filter((r) => getEffectiveEnabled(r.itemGUID));

    if (searchText) {
      const keyword = searchText.toLowerCase();
      enabledRules = enabledRules.filter(
        (r) =>
          r.paraCode.toLowerCase().includes(keyword) ||
          r.paraName.toLowerCase().includes(keyword) ||
          r.cmdName.toLowerCase().includes(keyword)
      );
    }

    return enabledRules.map((rule, idx) => {
      const mockParam = data.monitorParameters.find((p) => p.code === rule.paraCode);
      // 区间范围算法提取数值上下限，用于实测值着色
      const min = parseFloat(rule.values.VALUE02 ?? '');
      const max = parseFloat(rule.values.VALUE03 ?? '');
      const hasRange = rule.algorithmName === '区间范围' && !isNaN(min) && !isNaN(max);
      return {
        index: idx + 1,
        itemGUID: rule.itemGUID,
        code: rule.paraCode,
        name: rule.paraName
          ? rule.paraUnit
            ? `${rule.paraName}（${rule.paraUnit}）`
            : rule.paraName
          : rule.paraCode,
        normalRange: formatRuleContent(rule),
        actualRange: mockParam?.actualRange || '-',
        actualMin: hasRange ? min : null,
        actualMax: hasRange ? max : null,
        isNormal: mockParam?.isNormal ?? true,
        remark: getRemark(rule.itemGUID),
      };
    });
    // overrides 变化需重新计算（启用状态/备注）
  }, [rules, searchText, overrides, getEffectiveEnabled, getRemark]);

  const columns: ColumnsType<typeof displayParams[0]> = [
    { title: '序号', dataIndex: 'index', key: 'index', width: 60, align: 'center' },
    { title: '参数代号', dataIndex: 'code', key: 'code', width: 120 },
    { title: '参数名称', dataIndex: 'name', key: 'name' },
    { title: '正常范围', dataIndex: 'normalRange', key: 'normalRange', width: 140, align: 'center' },
    {
      title: '实测范围',
      dataIndex: 'actualRange',
      key: 'actualRange',
      width: 160,
      align: 'center',
      render: (text: string, record) => {
        if (!text || text === '-') return text;
        if (record.actualMin === null || record.actualMax === null) return text;
        const match = text.match(/^([\d.]+)\s*[~\-]\s*([\d.]+)$/);
        if (!match) return text;
        const a = parseFloat(match[1]);
        const b = parseFloat(match[2]);
        if (isNaN(a) || isNaN(b)) return text;
        const { actualMin: normalMin, actualMax: normalMax } = record;
        const getColor = (v: number) => {
          if (normalMin !== null && v < normalMin) return '#52c41a';
          if (normalMax !== null && v > normalMax) return '#f5222d';
          return undefined;
        };
        const colorA = getColor(a);
        const colorB = getColor(b);
        return (
          <span>
            <span style={colorA ? { color: colorA, fontWeight: 600 } : undefined}>{match[1]}</span>
            {' ~ '}
            <span style={colorB ? { color: colorB, fontWeight: 600 } : undefined}>{match[2]}</span>
          </span>
        );
      },
    },
    {
      title: '是否正常',
      dataIndex: 'isNormal',
      key: 'isNormal',
      width: 120,
      align: 'center',
      render: (normal: boolean) =>
        normal ? <Badge status="success" text="正常" /> : <Badge status="error" text="异常" />,
    },
    {
      title: '备注',
      dataIndex: 'remark',
      key: 'remark',
      width: 200,
      render: (_: unknown, record) => (
        <Input
          size="small"
          placeholder="输入备注"
          value={record.remark}
          onChange={(e) => updateRemark(record.itemGUID, e.target.value)}
          onClick={(e) => e.stopPropagation()}
        />
      ),
    },
  ];

  // 未选择卫星时的引导
  if (!selectedStyleCode || !selectedParentGUID) {
    return (
      <Card title="重要参数监视结果" bordered={false} className="section-card" style={{ height: '100%', display: 'flex', flexDirection: 'column' }}>
        <Empty
          description="尚未选择卫星"
          style={{ marginTop: 48 }}
        >
          <Button type="primary" onClick={() => history.push('/daily-report/rules')}>
            去规则页选择型号/卫星
          </Button>
        </Empty>
      </Card>
    );
  }

  return (
    <Card
      title="重要参数监视结果"
      bordered={false}
      className="section-card"
      style={{ height: '100%', display: 'flex', flexDirection: 'column' }}
      extra={
        <Text type="secondary" style={{ fontSize: 12 }}>
          {selectedParentLabel ? `${selectedParentLabel} · ` : ''}前 100 条启用规则（实测数据为演示数据）
        </Text>
      }
    >
      <div style={{ flex: 1, overflow: 'auto' }}>
        <Table
          columns={columns}
          dataSource={displayParams}
          rowKey="itemGUID"
          loading={loading}
          pagination={false}
          size="small"
          rowClassName={(record) => (record.isNormal ? '' : 'row-abnormal')}
          scroll={{ y: 'calc(100% - 50px)' }}
        />
      </div>
    </Card>
  );
};

// ===== 主报告组件 =====
const DailyReport: React.FC = () => {
  const { id } = useParams<{ id: string }>();
  const [searchText, setSearchText] = useState('');
  const [splitRatio, setSplitRatio] = useState(70); // 上方占比百分比
  const [isDragging, setIsDragging] = useState(false);

  // 根据 id 匹配报表数据
  const reportItem = useMemo(() => {
    if (!id) return null;
    return mockReportList.find((r) => r.id === id) ?? null;
  }, [id]);

  // 报表不存在时展示 404
  if (id && !reportItem) {
    return (
      <Result
        status="404"
        title="报表不存在"
        subTitle={`找不到 ID 为 "${id}" 的报表`}
        extra={
          <Button type="primary" onClick={() => history.push('/daily-report')}>
            返回列表
          </Button>
        }
      />
    );
  }

  // 搜索防抖
  const { run: handleSearch } = useDebounceFn(
    (value: string) => setSearchText(value),
    { wait: 300 }
  );

  // 拖拽调节
  const handleMouseDown = () => {
    setIsDragging(true);
  };

  const handleMouseMove = (e: React.MouseEvent) => {
    if (!isDragging) return;

    const container = e.currentTarget as HTMLElement;
    const rect = container.getBoundingClientRect();
    const offsetY = e.clientY - rect.top;
    const newRatio = (offsetY / rect.height) * 100;

    // 限制范围：0% - 100%（支持下方面板完全折叠）
    const clampedRatio = Math.min(100, Math.max(0, newRatio));
    setSplitRatio(clampedRatio);
  };

  const handleMouseUp = () => {
    setIsDragging(false);
  };

  return (
    <div style={{ height: '100%', boxSizing: 'border-box' }}>
      {/* 整页 flex 列：工具栏 + 内容区自然分配高度 */}
      <div style={{ display: 'flex', flexDirection: 'column', height: '100%', gap: 12 }}>
        {/* 顶部工具栏：搜索贴左，配置按钮贴右 */}
        <div
          style={{
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            flexShrink: 0,
          }}
        >
          <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
            <Button
              icon={<ArrowLeftOutlined />}
              onClick={() => history.push('/daily-report')}
            >
              返回列表
            </Button>
            <Input.Search
              placeholder="搜索参数代号或名称"
              allowClear
              onChange={(e) => handleSearch(e.target.value)}
              style={{ width: 260 }}
            />
          </div>
        </div>
        <div
          className={`report-content-fixed ${isDragging ? 'dragging' : ''}`}
          style={{ flex: 1, minHeight: 0, height: 'auto' }}
          onMouseMove={handleMouseMove}
          onMouseUp={handleMouseUp}
          onMouseLeave={handleMouseUp}
        >
          <div className="panel-top" style={{ flex: `0 0 max(0px, calc(${splitRatio}% - 10px))` }}>
            <MonitorParamsSection searchText={searchText} />
          </div>
          <div
            className="panel-divider"
            onMouseDown={handleMouseDown}
          />
          <div className="panel-bottom" style={{ flex: `0 0 max(0px, calc(${100 - splitRatio}%))` }}>
            <CommandStatsSection searchText={searchText} />
          </div>
        </div>
      </div>
    </div>
  );
};

export default DailyReport;

import React, { useMemo, useState, useEffect, useCallback, useLayoutEffect } from 'react';
import { ProTable, ProColumns } from '@ant-design/pro-components';
import { Tag, Button, message, Spin, Popconfirm, Space } from 'antd';
import { DeleteOutlined, EyeOutlined, ReloadOutlined, SettingOutlined } from '@ant-design/icons';
import { history } from '@umijs/max';
import { batchDeleteReportRuns, deleteReportRun, fetchReportRuns, type ReportRun } from './api';
import type { ReportListItem } from './types';
import './DailyReport.css';

/** 列表分页大小本地缓存（重新进入优先读取） */
const PAGE_SIZE_KEY = 'daily-report-list-page-size';
const PAGE_SIZE_OPTIONS = [10, 20, 50, 100];
const DEFAULT_PAGE_SIZE = 20;

function readCachedPageSize(): number {
  try {
    const n = Number(localStorage.getItem(PAGE_SIZE_KEY));
    if (PAGE_SIZE_OPTIONS.includes(n)) return n;
  } catch {
    // ignore
  }
  return DEFAULT_PAGE_SIZE;
}

function writeCachedPageSize(size: number) {
  try {
    localStorage.setItem(PAGE_SIZE_KEY, String(size));
  } catch {
    // ignore
  }
}

const STATUS_MAP: Record<ReportListItem['status'], { text: string; color: string }> = {
  completed: { text: '已完成', color: 'green' },
  in_progress: { text: '进行中', color: 'blue' },
  draft: { text: '草稿', color: 'default' },
  failed: { text: '异常', color: 'red' },
};

const TRIGGER_MAP: Record<string, string> = {
  cron: '定时',
  manual: '手动',
};

/** 兼容历史运行摘要：失败→异常 */
function formatListJudgeWording(text: unknown): string {
  const s = text == null || text === '' ? '-' : String(text);
  return s
    .replace(/成功\s*(\d+)\s*条，失败\s*(\d+)\s*条/g, '正常 $1 条，异常 $2 条')
    .replace(/关联判读失败/g, '关联判读异常')
    .replace(/判读未通过/g, '判读异常')
    .replace(/判读失败/g, '判读异常');
}

function runToListItem(run: ReportRun): ReportListItem {
  const ts = run.finishedAt || run.startedAt;
  const reportDate = ts ? new Date(ts).toISOString().split('T')[0] : '';
  let status: ReportListItem['status'] = 'draft';
  if (run.status === 'running') status = 'in_progress';
  else if (run.status === 'success') status = 'completed';
  else if (run.status === 'failed') status = 'failed';

  const title = run.satelliteName
    ? `${run.configName}（${run.satelliteName}）`
    : run.configName;

  return {
    id: run.id,
    reportDate,
    reportTitle: title,
    status,
    createdAt: run.startedAt,
    updatedAt: run.finishedAt || run.startedAt,
    configId: run.configId,
    satelliteName: run.satelliteName,
    triggerType: run.triggerType,
    message: run.message,
    enabledRules: run.enabledRules,
  };
}

const ReportListPage: React.FC = () => {
  const [searchText, setSearchText] = useState('');
  const [runs, setRuns] = useState<ReportRun[]>([]);
  const [loading, setLoading] = useState(false);
  const [selectedRowKeys, setSelectedRowKeys] = useState<React.Key[]>([]);
  const [batchDeleting, setBatchDeleting] = useState(false);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(readCachedPageSize);
  const [tableHostEl, setTableHostEl] = useState<HTMLDivElement | null>(null);
  const [scrollY, setScrollY] = useState(360);

  // 表格区实测高度 → scroll.y，填满剩余视口
  useLayoutEffect(() => {
    if (!tableHostEl) return undefined;
    const measure = () => {
      const toolbar = tableHostEl.querySelector('.ant-pro-table-list-toolbar') as HTMLElement | null;
      const alert = tableHostEl.querySelector('.ant-pro-table-alert') as HTMLElement | null;
      const pagination = tableHostEl.querySelector('.ant-table-pagination') as HTMLElement | null;
      const thead = tableHostEl.querySelector('.ant-table-thead') as HTMLElement | null;
      const reserved =
        (toolbar?.offsetHeight ?? 64) +
        (alert?.offsetHeight ?? 0) +
        (pagination?.offsetHeight ?? 56) +
        (thead?.offsetHeight ?? 47) +
        16;
      setScrollY(Math.max(120, tableHostEl.clientHeight - reserved));
    };
    measure();
    const ro = new ResizeObserver(measure);
    ro.observe(tableHostEl);
    return () => ro.disconnect();
  }, [tableHostEl, selectedRowKeys.length, pageSize]);

  const loadRuns = useCallback(async (silent = false) => {
    if (!silent) setLoading(true);
    try {
      const res = await fetchReportRuns({ limit: 200 });
      setRuns(res?.items || []);
    } catch (e) {
      if (!silent) {
        message.error((e as Error).message || '加载报告列表失败');
      }
    } finally {
      if (!silent) setLoading(false);
    }
  }, []);

  useEffect(() => {
    loadRuns();
  }, [loadRuns]);

  // 列表每分钟无感刷新（不转圈、失败不弹错）
  useEffect(() => {
    const timer = window.setInterval(() => loadRuns(true), 60_000);
    return () => window.clearInterval(timer);
  }, [loadRuns]);

  // 存在进行中任务时加快轮询
  useEffect(() => {
    const hasRunning = runs.some((r) => r.status === 'running');
    if (!hasRunning) return undefined;
    const timer = window.setInterval(() => loadRuns(true), 3000);
    return () => window.clearInterval(timer);
  }, [runs, loadRuns]);

  const reportList = useMemo(() => runs.map(runToListItem), [runs]);

  const filteredData = useMemo(() => {
    const q = searchText.trim().toLowerCase();
    if (!q) return reportList;
    return reportList.filter(
      (item) =>
        item.reportDate.includes(q) ||
        item.reportTitle.toLowerCase().includes(q) ||
        (item.satelliteName || '').toLowerCase().includes(q) ||
        (item.message || '').toLowerCase().includes(q),
    );
  }, [reportList, searchText]);

  const handleDelete = useCallback(
    async (item: ReportListItem) => {
      if (item.status === 'in_progress') {
        message.warning('报告正在运行中，无法删除');
        return;
      }
      try {
        await deleteReportRun(item.id);
        message.success(`已删除报告「${item.reportTitle}」`);
        setSelectedRowKeys((keys) => keys.filter((k) => k !== item.id));
        await loadRuns(true);
      } catch (e) {
        message.error((e as Error).message || '删除失败');
      }
    },
    [loadRuns],
  );

  const handleBatchDelete = useCallback(async () => {
    const ids = selectedRowKeys.map(String);
    if (ids.length === 0) return;
    setBatchDeleting(true);
    try {
      const { deleted, failed, firstError } = await batchDeleteReportRuns(ids);
      if (deleted > 0 && failed === 0) {
        message.success(`已删除 ${deleted} 条报告`);
      } else if (deleted > 0 && failed > 0) {
        message.warning(`已删除 ${deleted} 条，${failed} 条失败${firstError ? `：${firstError}` : ''}`);
      } else {
        message.error(firstError || '删除失败');
      }
      setSelectedRowKeys([]);
      await loadRuns(true);
    } finally {
      setBatchDeleting(false);
    }
  }, [selectedRowKeys, loadRuns]);

  const columns: ProColumns<ReportListItem>[] = [
    {
      title: '报告日期',
      dataIndex: 'reportDate',
      width: 120,
      sorter: (a, b) => a.reportDate.localeCompare(b.reportDate),
      defaultSortOrder: 'descend',
    },
    {
      title: '报告标题',
      dataIndex: 'reportTitle',
      ellipsis: true,
    },
    {
      title: '触发方式',
      dataIndex: 'triggerType',
      width: 90,
      render: (_, record) => TRIGGER_MAP[record.triggerType || ''] || record.triggerType || '-',
    },
    {
      title: '状态',
      dataIndex: 'status',
      width: 100,
      filters: [
        { text: '已完成', value: 'completed' },
        { text: '进行中', value: 'in_progress' },
        { text: '异常', value: 'failed' },
      ],
      onFilter: (value, record) => record.status === value,
      render: (_, record) => {
        const config = STATUS_MAP[record.status];
        return <Tag color={config.color}>{config.text}</Tag>;
      },
    },
    {
      title: '运行摘要',
      dataIndex: 'message',
      ellipsis: true,
      render: (_, record) => formatListJudgeWording(record.message),
    },
    {
      title: '完成时间',
      dataIndex: 'updatedAt',
      width: 180,
      render: (_, record) =>
        record.updatedAt ? new Date(record.updatedAt).toLocaleString('zh-CN') : '-',
    },
    {
      title: '操作',
      key: 'action',
      width: 180,
      fixed: 'right',
      render: (_, record) => (
        <Space size={0} onClick={(e) => e.stopPropagation()}>
          <Button
            type="link"
            icon={<EyeOutlined />}
            onClick={() => history.push(`/daily-report/${record.id}`)}
          >
            查看
          </Button>
          <Popconfirm
            title={`删除报告「${record.reportTitle}」？`}
            description="将同时删除其判读明细，且不可恢复"
            okText="删除"
            okButtonProps={{ danger: true }}
            cancelText="取消"
            disabled={record.status === 'in_progress'}
            onConfirm={() => void handleDelete(record)}
          >
            <Button
              type="link"
              danger
              icon={<DeleteOutlined />}
              disabled={record.status === 'in_progress'}
            >
              删除
            </Button>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  return (
    <div className="dr-list-page">
      <Spin spinning={loading} wrapperClassName="dr-list-spin">
        <div className="dr-list-table-host" ref={setTableHostEl}>
          <ProTable<ReportListItem>
            headerTitle={
              <input
                placeholder="搜索日期、标题或摘要"
                value={searchText}
                onChange={(e) => {
                  setSearchText(e.target.value);
                  setPage(1);
                }}
                style={{
                  width: 240,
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
            scroll={{ x: 1100, y: scrollY }}
            rowSelection={{
              selectedRowKeys,
              onChange: (keys) => setSelectedRowKeys(keys),
              getCheckboxProps: (record) => ({
                disabled: record.status === 'in_progress',
              }),
              onCell: () => ({
                onClick: (e) => e.stopPropagation(),
              }),
            }}
            tableAlertRender={({ selectedRowKeys: keys, onCleanSelected }) => (
              <span>
                已选 {keys.length} 项
                <Button type="link" size="small" onClick={onCleanSelected}>
                  取消选择
                </Button>
              </span>
            )}
            tableAlertOptionRender={() => (
              <Popconfirm
                title={`删除选中的 ${selectedRowKeys.length} 条报告？`}
                description="将同时删除其判读明细，且不可恢复"
                okText="删除"
                okButtonProps={{ danger: true, loading: batchDeleting }}
                cancelText="取消"
                onConfirm={() => void handleBatchDelete()}
              >
                <Button danger loading={batchDeleting} icon={<DeleteOutlined />}>
                  批量删除
                </Button>
              </Popconfirm>
            )}
            toolBarRender={() => [
              <Button key="refresh" icon={<ReloadOutlined />} onClick={() => loadRuns()}>
                刷新
              </Button>,
              <Button
                key="rules"
                type="primary"
                icon={<SettingOutlined />}
                onClick={() => history.push('/daily-report/rules')}
              >
                报告配置
              </Button>,
            ]}
            pagination={{
              current: page,
              pageSize,
              showSizeChanger: true,
              pageSizeOptions: PAGE_SIZE_OPTIONS.map(String),
              showTotal: (total) => `共 ${total} 条`,
              onChange: (p, size) => {
                if (size && size !== pageSize) {
                  setPageSize(size);
                  writeCachedPageSize(size);
                  setPage(1);
                  return;
                }
                setPage(p);
              },
            }}
            onRow={(record) => ({
              onClick: () => history.push(`/daily-report/${record.id}`),
              style: { cursor: 'pointer' },
            })}
          />
        </div>
      </Spin>
    </div>
  );
};

export default ReportListPage;

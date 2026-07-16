import { useState, useMemo, useCallback, useEffect } from 'react';
import { Tabs, Checkbox, Tag } from 'antd';
import { useTelemetryStore } from '../store';
import type { SatelliteOption } from '../store';
import type { InstructionData, FrameInterruptData } from '../types';
import styles from '../pages/TelemetryPage.module.css';

/**
 * 监视面板 - 对齐 Vue Surveillance.vue
 * 可折叠面板 + 卫星 Checkbox 栏 + Tabs（监视信息 + 帧中断报警）
 */
interface SurveillancePanelProps {
  selectedSatelliteList: SatelliteOption[];
}

const SurveillancePanel: React.FC<SurveillancePanelProps> = ({ selectedSatelliteList }) => {
  const [currentTab, setCurrentTab] = useState('1');

  const surveillanceData = useTelemetryStore((s) => s.surveillanceData);
  const frameInterruptData = useTelemetryStore((s) => s.frameInterruptAlarmData);

  // 卫星 Checkbox 状态
  const [checkedSatIds, setCheckedSatIds] = useState<string[]>([]);

  // 当卫星列表变化时，自动勾上新增的卫星
  useEffect(() => {
    if (selectedSatelliteList.length === 0) return;
    if (checkedSatIds.length === 0) {
      // 首次加载：全选
      setCheckedSatIds(selectedSatelliteList.map((s) => s.value));
    } else {
      // 后续变化：将新增的卫星 ID 追加到已选列表
      const newIds = selectedSatelliteList
        .map((s) => s.value)
        .filter((id) => !checkedSatIds.includes(id));
      if (newIds.length > 0) {
        setCheckedSatIds((prev) => [...prev, ...newIds]);
      }
    }
  }, [selectedSatelliteList]); // eslint-disable-line react-hooks/exhaustive-deps

  const checkAll = checkedSatIds.length === selectedSatelliteList.length && selectedSatelliteList.length > 0;
  const isIndeterminate = checkedSatIds.length > 0 && checkedSatIds.length < selectedSatelliteList.length;

  const handleCheckAll = useCallback(() => {
    if (checkAll) {
      setCheckedSatIds([]);
    } else {
      setCheckedSatIds(selectedSatelliteList.map((s) => s.value));
    }
  }, [checkAll, selectedSatelliteList]);

  const handleSatCheck = useCallback((satId: string, checked: boolean) => {
    setCheckedSatIds((prev) =>
      checked ? [...prev, satId] : prev.filter((id) => id !== satId),
    );
  }, []);

  // 按勾选卫星过滤数据
  const filteredSurveillance = useMemo(() => {
    if (checkedSatIds.length === 0) return [];
    return surveillanceData.filter((d) => checkedSatIds.includes(d.starCode));
  }, [surveillanceData, checkedSatIds]);

  const filteredFrameInterrupt = useMemo(() => {
    if (checkedSatIds.length === 0) return [];
    return frameInterruptData.filter((d) => checkedSatIds.includes(d.starCode));
  }, [frameInterruptData, checkedSatIds]);

  return (
    <div className={styles.surveillancePanel}>
      <div className={styles.surveillanceInner}>
          {/* 卫星 Checkbox 栏 */}
          <div className={styles.checkboxBar}>
            {selectedSatelliteList.length > 0 && (
              <>
                <Checkbox
                  checked={checkAll}
                  indeterminate={isIndeterminate}
                  onChange={handleCheckAll}
                >
                  全选
                </Checkbox>
                <div className={styles.checkboxGroup}>
                  {selectedSatelliteList.map((sat) => (
                    <Checkbox
                      key={sat.value}
                      checked={checkedSatIds.includes(sat.value)}
                      onChange={(e) => handleSatCheck(sat.value, e.target.checked)}
                    >
                      {sat.label || sat.value}
                    </Checkbox>
                  ))}
                </div>
              </>
            )}
          </div>

          {/* Tabs */}
          <div className={styles.surveillanceTabs}>
            <Tabs
              activeKey={currentTab}
              onChange={setCurrentTab}
              size="small"
              items={[
                {
                  key: '1',
                  label: '监视信息',
                  children: (
                    <div className={styles.surveillanceTableWrap}>
                      <SurveillanceInfoTable data={filteredSurveillance} />
                    </div>
                  ),
                },
                {
                  key: '3',
                  label: '帧中断报警',
                  children: (
                    <div className={styles.surveillanceTableWrap}>
                      <FrameInterruptTable data={filteredFrameInterrupt} />
                    </div>
                  ),
                },
              ]}
            />
          </div>
        </div>
    </div>
  );
};

// ====== 监视信息表格 ======
interface SurveillanceInfoTableProps {
  data: InstructionData[];
}

const SurveillanceInfoTable: React.FC<SurveillanceInfoTableProps> = ({ data }) => {
  const columns = useMemo(
    () => [
      { title: 'id', dataIndex: 'waterId', key: 'waterId', width: 60, align: 'center' as const },
      { title: '发送类型', dataIndex: 'sendType', key: 'sendType', width: 80, align: 'center' as const },
      { title: '卫星', dataIndex: 'starName', key: 'starName', width: 100 },
      { title: '指令代号', dataIndex: 'commandCode', key: 'commandCode', width: 80 },
      { title: '指令码', dataIndex: 'commandDataBlock', key: 'commandDataBlock', width: 150, ellipsis: true },
      { title: '判读日志', dataIndex: 'cackDesc', key: 'cackDesc', width: 150, ellipsis: true },
      {
        title: '前判',
        key: 'preJudge',
        width: 100,
        render: (_: unknown, row: InstructionData) => {
          // Redis 协议 MTP_JUDGE_RESULT: judgeType 0x30=48 为前判
          const desc = row.judgeLogs?.['48']?.judgeResultDesc;
          return desc || '-';
        },
      },
      {
        title: '后判',
        key: 'postJudge',
        width: 100,
        render: (_: unknown, row: InstructionData) => {
          // Redis 协议 MTP_JUDGE_RESULT: judgeType 0x31=49 为后判
          const desc = row.judgeLogs?.['49']?.judgeResultDesc;
          return desc || '-';
        },
      },
      {
        title: '结果',
        dataIndex: 'commandResult',
        key: 'commandResult',
        width: 60,
        align: 'center' as const,
        render: (val: number) => {
          if (!val) return <Tag>-</Tag>;
          if (val === 48) return <Tag color="success">成功</Tag>;
          return <Tag color="error">失败</Tag>;
        },
      },
      { title: '时间', dataIndex: 'sendCommandTime', key: 'sendCommandTime', width: 160 },
    ],
    [],
  );

  return (
    <div style={{ height: '100%', overflow: 'auto' }}>
      <table className={styles.simpleTable}>
        <thead>
          <tr>
            {columns.map((col) => (
              <th key={col.key} style={{ width: col.width, textAlign: col.align || 'left' }}>
                {col.title as string}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {data.slice(0, 100).map((row) => (
            <tr key={row.waterId}>
              {columns.map((col) => {
                const rawVal = (row as unknown as Record<string, unknown>)[col.dataIndex as string];
                return (
                  <td key={col.key} style={{ textAlign: col.align || 'left' }}>
                    {col.render
                      ? (col.render as Function)(rawVal, row)
                      : String(rawVal ?? '-')}
                  </td>
                );
              })}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
};

// ====== 帧中断报警表格（对应 Redis 协议 MTP:TM:TM_FRAME:{serialNum}:FRAME_JUMP_ALERT） ======
interface FrameInterruptTableProps {
  data: FrameInterruptData[];
}

const FrameInterruptTable: React.FC<FrameInterruptTableProps> = ({ data }) => {
  return (
    <div style={{ height: '100%', overflow: 'auto' }}>
      <table className={styles.simpleTable}>
        <thead>
          <tr>
            <th style={{ width: 120 }}>所属卫星</th>
            <th style={{ minWidth: 200 }}>帧中断报警内容</th>
            <th style={{ width: 80 }}>上一帧</th>
            <th style={{ width: 80 }}>当前帧</th>
            <th style={{ width: 160 }}>时间</th>
          </tr>
        </thead>
        <tbody>
          {data.slice(0, 100).map((row, idx) => (
            <tr key={`${row.starCode}-${idx}`}>
              <td>{row.starName || row.starCode}</td>
              <td>{row.alertContent}</td>
              <td>{row.lastFrame ?? '-'}</td>
              <td>{row.currFrame ?? '-'}</td>
              <td>{row.alertTime || row.jumpTime || '-'}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
};

export default SurveillancePanel;

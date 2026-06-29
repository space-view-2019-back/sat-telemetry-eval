import { useEffect, useMemo, useRef, useState } from 'react';
import { Table } from 'antd';
import type { ColumnsType } from 'antd/es/table';
import type { FrameData, ShowType } from '../types';
import { useSatelliteStore } from '../../satellite/store';
import styles from '../pages/FrameMonitorPage.module.css';

interface FrameTableProps {
  data: FrameData[];
  showType: ShowType;
  rowLength: number;
  gatherTime?: string;
  satelliteIds?: string[];
}

const FrameTable: React.FC<FrameTableProps> = ({
  data,
  showType,
  rowLength,
  gatherTime = '',
  satelliteIds = [],
}) => {
  const [selectedSatelliteId, setSelectedSatelliteId] = useState<string>('');
  const tableWrapRef = useRef<HTMLDivElement>(null);
  const [tableHeight, setTableHeight] = useState(300);

  // 监听容器尺寸变化，动态计算表格高度
  useEffect(() => {
    const el = tableWrapRef.current;
    if (!el) return;

    const updateHeight = () => {
      setTableHeight(Math.max(120, el.clientHeight - 10));
    };

    updateHeight();

    const observer = new ResizeObserver(updateHeight);
    observer.observe(el);
    return () => observer.disconnect();
  }, []);

  const satelliteNameMap = useSatelliteStore((s) => s.satelliteNameMap);

  // 获取所有唯一的卫星 ID
  const satelliteIdList = useMemo(() => {
    const idSet = new Set<string>();
    data.forEach((d) => {
      if (d.satelliteId) idSet.add(d.satelliteId);
    });
    satelliteIds.forEach((id) => idSet.add(id));
    return Array.from(idSet).map((id) => ({
      value: id,
      label: satelliteNameMap[id] || id,
    }));
  }, [data, satelliteIds, satelliteNameMap]);


  // 自动选择第一个卫星
  const activeSatelliteId = selectedSatelliteId || satelliteIdList[0]?.value || '';

  // 过滤当前卫星的数据
  const filteredData = useMemo(() => {
    if (!activeSatelliteId) return data;
    return data.filter((d) => d.satelliteId === activeSatelliteId);
  }, [data, activeSatelliteId]);

  const columns = useMemo<ColumnsType<FrameData>>(() => {
    const cols: ColumnsType<FrameData> = [
      {
        title: '序号',
        key: 'seq',
        width: 60,
        fixed: 'left',
        align: 'center',
        render: (_: unknown, __: unknown, index: number) => index + 1,
      },
      {
        title: '帧号',
        dataIndex: 'frameNum',
        key: 'frameNum',
        width: 80,
        fixed: 'left',
        align: 'center',
      },
      {
        title: '帧长',
        dataIndex: 'frameLength',
        key: 'frameLength',
        width: 70,
        align: 'center',
      },
      {
        title: '时间',
        dataIndex: 'frameTime',
        key: 'frameTime',
        width: 170,
      },
    ];

    // 根据 rowLength 生成字节列
    const byteCount = Math.min(rowLength, 64);
    for (let i = 0; i < byteCount; i++) {
      const byteIndex = i;
      cols.push({
        title: `W${i}`,
        key: `byte_${i}`,
        width: Math.max(50, String(i).length * 8 + 40),
        align: 'center',
        render: (_: unknown, record: FrameData) => {
          const hex = record.frameData || '';
          const start = byteIndex * 2;
          return hex.substring(start, start + 2) || '-';
        },
      });
    }

    return cols;
  }, [rowLength]);

  return (
    <div className={styles.frameTableContainer}>
      {/* 表格头部：采集时间 + 卫星标签 */}
      {satelliteIdList.length > 0 && (
        <div className={styles.tableHeader}>
          <div className={styles.gatherTimeBox}>
            <span className={styles.gatherTimeLabel}>采集时间</span>
            <span className={styles.gatherTimeValue}>{gatherTime || '--'}</span>
          </div>
          <div className={styles.satelliteTags}>
            {satelliteIdList.map((option) => (
              <button
                key={option.value}
                type="button"
                className={`${styles.satelliteTag} ${
                  activeSatelliteId === option.value ? styles.satelliteTagActive : ''
                }`}
                onClick={() => setSelectedSatelliteId(option.value)}
              >
                {option.label}
              </button>
            ))}
          </div>
        </div>
      )}

      {/* 表格主体 */}
      {satelliteIdList.length > 0 ? (
        <div ref={tableWrapRef} className={styles.tableWrap}>
          <Table<FrameData>
            columns={columns}
            dataSource={filteredData}
            rowKey={(r) => `${r.satelliteId}-${r.frameNum}`}
            pagination={false}
            size="small"
            scroll={{ x: 'max-content', y: tableHeight }}
            bordered={false}
          />
        </div>
      ) : (
        <div className={styles.placeholder}>
          <div>请先在上方选择卫星</div>
        </div>
      )}
    </div>
  );
};

export default FrameTable;

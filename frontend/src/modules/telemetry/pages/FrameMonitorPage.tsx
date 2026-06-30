import { useCallback, useMemo, useRef, useState } from 'react';
import { useSatelliteStore } from '@/modules/satellite/store';
import FrameSearchPanel from '../components/FrameSearchPanel';
import FrameTable from '../components/FrameTable';
import FrameChart from '../components/FrameChart';
import { useFrameMonitorWebSocket } from '../hooks/useFrameMonitorWebSocket';
import type { ShowType } from '../types';
import styles from './FrameMonitorPage.module.css';

const CHART_LENGTH_KEY = 'ait-telemetry-frame-monitor-chart-length';

const FrameMonitorPage: React.FC = () => {
  const [rowLength, setRowLength] = useState(16);
  const [showType, setShowType] = useState<ShowType>('paramValue');
  const [chartLength, setChartLength] = useState(() => {
    const stored = localStorage.getItem(CHART_LENGTH_KEY);
    const parsed = stored ? parseInt(stored, 10) : 0;
    return parsed > 0 ? parsed : 100;
  });

  const { selectedSatelliteIds, setSelectedSatelliteIds } = useSatelliteStore();

  // 将级联选择的二维数组展平为卫星ID列表
  const satelliteIds = useMemo(
    () => selectedSatelliteIds.map((ids) => ids[ids.length - 1] || ''),
    [selectedSatelliteIds],
  );

  const { frameData, gatherTime } = useFrameMonitorWebSocket(satelliteIds);

  // 表格/图表垂直分割比例
  const [splitRatio, setSplitRatio] = useState(65);
  const contentRef = useRef<HTMLDivElement>(null);

  const handleResizerMouseDown = useCallback((e: React.MouseEvent) => {
    e.preventDefault();
    const startY = e.clientY;
    const startRatio = splitRatio;

    const handleMouseMove = (ev: MouseEvent) => {
      if (!contentRef.current) return;
      const rect = contentRef.current.getBoundingClientRect();
      const delta = ev.clientY - startY;
      const deltaPercent = (delta / rect.height) * 100;
      const newRatio = Math.min(100, Math.max(0, startRatio + deltaPercent));
      setSplitRatio(newRatio);
    };

    const handleMouseUp = () => {
      document.removeEventListener('mousemove', handleMouseMove);
      document.removeEventListener('mouseup', handleMouseUp);
    };

    document.addEventListener('mousemove', handleMouseMove);
    document.addEventListener('mouseup', handleMouseUp);
  }, [splitRatio]);

  return (
    <div className={styles.frameMonitorPage}>
      {/* 搜索面板 */}
      <div className={styles.searchPanel}>
        <FrameSearchPanel
          rowLength={rowLength}
          onRowLengthChange={setRowLength}
          showType={showType}
          onShowTypeChange={setShowType}
          chartLength={chartLength}
          onChartLengthChange={setChartLength}
          satelliteIds={selectedSatelliteIds}
          onSatelliteIdsChange={setSelectedSatelliteIds}
        />
      </div>

      {/* 内容区域：表格 + 可拖拽分隔条 + 图表 */}
      <div ref={contentRef} className={styles.contentArea}>
        <div
          className={styles.tablePanel}
          style={{ flex: `0 0 ${splitRatio}%`, minHeight: splitRatio === 0 ? 0 : undefined }}
        >
          <FrameTable
            data={frameData}
            showType={showType}
            rowLength={rowLength}
            gatherTime={gatherTime}
            satelliteIds={satelliteIds}
          />
        </div>

        <div
          className={styles.resizer}
          onMouseDown={handleResizerMouseDown}
          style={
            splitRatio === 0
              ? { position: 'absolute', top: 0, left: 0, right: 0, zIndex: 2 }
              : splitRatio === 100
                ? { position: 'absolute', bottom: 0, left: 0, right: 0, zIndex: 2 }
                : undefined
          }
        />

        <div
          className={styles.chartPanel}
          style={{ flex: 1, minHeight: splitRatio === 100 ? 0 : 80 }}
        >
          <FrameChart
            data={frameData}
            maxPoints={chartLength}
            onChartLengthChange={setChartLength}
          />
        </div>
      </div>
    </div>
  );
};

export default FrameMonitorPage;

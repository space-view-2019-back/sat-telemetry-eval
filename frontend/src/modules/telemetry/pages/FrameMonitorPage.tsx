import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { useSatelliteStore } from "@/modules/satellite/store";
import FrameSearchPanel from "../components/FrameSearchPanel";
import FrameTable from "../components/FrameTable";
import FrameChart from "../components/FrameChart";
import { useFrameMonitorWebSocket } from "../hooks/useFrameMonitorWebSocket";
import type { ShowType } from "../types";
import styles from "./FrameMonitorPage.module.css";

const CHART_LENGTH_KEY = "ait-telemetry-frame-monitor-chart-length";

const FrameMonitorPage: React.FC = () => {
  const [rowLength, setRowLength] = useState(16);
  const [showType, setShowType] = useState<ShowType>("rawValue");
  const [chartLength, setChartLength] = useState(() => {
    const stored = localStorage.getItem(CHART_LENGTH_KEY);
    const parsed = stored ? parseInt(stored, 10) : 0;
    return parsed > 0 ? parsed : 100;
  });

  const { selectedSatelliteIds, setSelectedSatelliteIds } = useSatelliteStore();

  // 将级联选择的二维数组展平为卫星ID列表
  const satelliteIds = useMemo(
    () =>
      selectedSatelliteIds.map((ids: string[]) => ids[ids.length - 1] || ""),
    [selectedSatelliteIds],
  );

  // 用户手动点击的卫星标签（覆盖下拉框选择）
  const [userSelectedId, setUserSelectedId] = useState<string>("");

  // 下拉框变化时清除用户手动选择（同步，避免订阅指向旧卫星）
  useEffect(() => {
    setUserSelectedId("");
  }, [satelliteIds]);

  // 实际订阅目标：优先用户点击，否则取下拉框最后一个（最新选择的）
  const activeSatelliteId = useMemo(() => {
    if (userSelectedId && satelliteIds.includes(userSelectedId)) {
      return userSelectedId;
    }
    return satelliteIds[satelliteIds.length - 1] || "";
  }, [userSelectedId, satelliteIds]);

  const { frameRowsMap, frames, clearData } = useFrameMonitorWebSocket(
    activeSatelliteId ? [activeSatelliteId] : [],
    rowLength,
  );

  // 切换订阅卫星时自动清空旧数据（下拉框切换和按钮点击均触发）
  useEffect(() => {
    clearData();
  }, [activeSatelliteId, clearData]);

  // 点击卫星标签：切换活跃卫星（subscribedSatelliteId 变化自动触发 clearData）
  const handleSatelliteChange = useCallback(
    (satelliteId: string) => {
      setUserSelectedId(satelliteId);
    },
    [],
  );

  // 表格/图表垂直分割比例
  const [splitRatio, setSplitRatio] = useState(65);
  const contentRef = useRef<HTMLDivElement>(null);

  const handleResizerMouseDown = useCallback(
    (e: React.MouseEvent) => {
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
        document.removeEventListener("mousemove", handleMouseMove);
        document.removeEventListener("mouseup", handleMouseUp);
      };

      document.addEventListener("mousemove", handleMouseMove);
      document.addEventListener("mouseup", handleMouseUp);
    },
    [splitRatio],
  );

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
          style={{
            flex: `0 0 ${splitRatio}%`,
            minHeight: splitRatio === 0 ? 0 : undefined,
          }}
        >
          <FrameTable
            frameRowsMap={frameRowsMap}
            showType={showType}
            rowLength={rowLength}
            satelliteIds={satelliteIds}
            activeSatelliteId={activeSatelliteId}
            onSatelliteChange={handleSatelliteChange}
          />
        </div>

        <div
          className={styles.resizer}
          onMouseDown={handleResizerMouseDown}
          style={
            splitRatio === 0
              ? { position: "absolute", top: 0, left: 0, right: 0, zIndex: 2 }
              : splitRatio === 100
                ? {
                    position: "absolute",
                    bottom: 0,
                    left: 0,
                    right: 0,
                    zIndex: 2,
                  }
                : undefined
          }
        />

        <div
          className={styles.chartPanel}
          style={{ flex: 1, minHeight: splitRatio === 100 ? 0 : 80 }}
        >
          <FrameChart
            data={frames}
            maxPoints={chartLength}
            onChartLengthChange={setChartLength}
          />
        </div>
      </div>
    </div>
  );
};

export default FrameMonitorPage;

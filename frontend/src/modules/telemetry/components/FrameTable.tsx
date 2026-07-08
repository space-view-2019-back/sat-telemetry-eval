import { useEffect, useMemo, useRef, useState } from "react";
import { Table } from "antd";
import type { ColumnsType } from "antd/es/table";
import type { FrameRow, ShowType } from "../types";
import { useSatelliteStore } from "../../satellite/store";
import styles from "../pages/FrameMonitorPage.module.css";

interface FrameTableProps {
  frameRowsMap: Record<string, FrameRow[]>;
  showType: ShowType;
  rowLength: number;
  satelliteIds?: string[];
  activeSatelliteId?: string;
  onSatelliteChange?: (satelliteId: string) => void;
}

const FrameTable: React.FC<FrameTableProps> = ({
  frameRowsMap,
  rowLength,
  satelliteIds = [],
  activeSatelliteId = "",
  onSatelliteChange,
}) => {
  const tableWrapRef = useRef<HTMLDivElement>(null);
  const [tableHeight, setTableHeight] = useState(300);

  useEffect(() => {
    console.log(frameRowsMap, "frameRowsMap");
  }, [frameRowsMap]);

  const satelliteNameMap = useSatelliteStore((s) => s.satelliteNameMap);

  // 获取所有唯一的卫星 ID
  const satelliteIdList = useMemo(() => {
    const idSet = new Set<string>();
    satelliteIds.forEach((id) => idSet.add(id));
    return Array.from(idSet).map((id) => ({
      value: id,
      label: satelliteNameMap[id] || id,
    }));
  }, [satelliteIds, satelliteNameMap]);

  // 监听容器尺寸变化，动态计算表格高度
  // 依赖 satelliteIdList.length：当卫星列表从空变为非空时，tableWrap div 才挂载到 DOM
  useEffect(() => {
    const el = tableWrapRef.current;
    if (!el) return;

    const updateHeight = () => {
      // 动态获取表头高度，确保 body 填满剩余空间
      const headerEl = el.querySelector(".ant-table-header");
      const headerHeight = headerEl ? headerEl.clientHeight : 0;
      setTableHeight(Math.max(120, el.clientHeight - headerHeight));
    };

    updateHeight();

    const observer = new ResizeObserver(updateHeight);
    observer.observe(el);
    return () => observer.disconnect();
  }, [satelliteIdList.length]);

  // 选中卫星最新一帧切分好的网格行（在 hook 收到消息时已按行长度切分）
  const rows = frameRowsMap[activeSatelliteId] || [];
  const heightgatherTime = rows[0]?.gatherTime || "";

  const columns = useMemo<ColumnsType<FrameRow>>(() => {
    const cols: ColumnsType<FrameRow> = [
      {
        title: "序号",
        key: "seq",
        width: 60,
        fixed: "left",
        align: "center",
        render: (_: unknown, __: unknown, index: number) => index + 1,
      },
    ];

    // 根据行长度生成字节列 W0..W{rowLength-1}
    for (let i = 0; i < rowLength; i++) {
      cols.push({
        title: `W${i}`,
        dataIndex: `W${i}`,
        key: `W${i}`,
        width: Math.max(50, String(i).length * 8 + 40),
        align: "center",
        render: (val: unknown) =>
          val === "" || val == null ? "-" : String(val),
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
            <span className={styles.gatherTimeValue}>{heightgatherTime || "--"}</span>
          </div>
          <div className={styles.satelliteTags}>
            {satelliteIdList.map((option) => (
              <button
                key={option.value}
                type="button"
                className={`${styles.satelliteTag} ${
                  activeSatelliteId === option.value
                    ? styles.satelliteTagActive
                    : ""
                }`}
                onClick={() => onSatelliteChange?.(option.value)}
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
          <Table<FrameRow>
            columns={columns}
            dataSource={rows}
            rowKey={(r) => r._key}
            pagination={false}
            size="small"
            sticky={true}
            scroll={{ x: "max-content", y: tableHeight }}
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

import { useMemo, useRef, useState, useEffect, useCallback } from "react";
import { Table, Checkbox } from "antd";
import type { ColumnsType } from "antd/es/table";
import { useTelemetryStore } from "../store";
import { useShallow } from "zustand/react/shallow";
import type { AITParamDataItem, AITMessageData } from "../types";
import type { WindowConfig } from "./DragSplit/types";
import styles from "../pages/TelemetryPage.module.css";

interface WindowContentProps {
  win: WindowConfig;
}

// 参数行数据（带 _key 用于 Table rowKey）
interface ParamRow {
  _key: string;
  pc: string;
  pn: string;
  paramIdMap: Record<string, string>; // satelliteId → dataMap key (格式: "satID_pkgCode_paramCode")
}

/**
 * 窗口内容组件 - 参数×卫星矩阵表格
 * 对齐 Vue WindowContent.vue：
 * - 顶部 Checkbox 栏（全选 + 各卫星）
 * - Ant Design Table virtual 模式
 * - 行=参数(paramList)，列=序号+参数代号+参数名+各卫星数据列
 * - 数据通过 store.dataMap 实时更新
 */
const WindowContent: React.FC<WindowContentProps> = ({ win }) => {
  const selectedPackages = useTelemetryStore((s) => s.selectedPackages);
  const showType = useTelemetryStore((s) => s.showType);
  const selectedSatelliteList = useTelemetryStore(
    (s) => s.selectedSatelliteList,
  );
  const updateDataMap = useTelemetryStore((s) => s.updateDataMap);

  // 当前窗口的包数据
  const currentPack = useMemo(() => {
    for (const group of selectedPackages) {
      const pkg = group.packageGroups.find((p) => p.pkgCode === win.value);
      if (pkg) return pkg;
    }
    return null;
  }, [selectedPackages, win.value]);

  // 当前包的卫星 ID 列表（有 pkgId 映射的卫星）
  const availableSatellites = useMemo(() => {
    if (!currentPack?.pkgId) return [];
    const ids = Object.keys(currentPack.pkgId);
    return selectedSatelliteList.filter((sat) => ids.includes(sat.value));
  }, [currentPack, selectedSatelliteList]);

  // === 选择性订阅：仅订阅当前窗口相关的 MSGMap 条目 ===
  const pkgIdValues = useMemo(
    () => (currentPack?.pkgId ? Object.values(currentPack.pkgId) : []),
    [currentPack],
  );

  // === 选择性订阅：从 dataMapByPkg 收集当前窗口所有 pkgId 对应的数据 ===
  // dataMapByPkg 的 key 是 pkgId（如 "1245707_AD"），与 currentPack.pkgId[satId] 一致
  const scopedDataMap = useTelemetryStore(
    useShallow((s) => {
      const result: Record<string, AITParamDataItem> = {};
      for (const pkgId of pkgIdValues) {
        const pkgData = s.dataMapByPkg[pkgId];
        if (pkgData) {
          Object.assign(result, pkgData);
        }
      }
      return result;
    }),
  );

  const scopedMSGMap = useTelemetryStore(
    useShallow((s) => {
      const result: Record<string, AITMessageData> = {};
      for (const pkgId of pkgIdValues) {
        if (s.MSGMap[pkgId]) result[pkgId] = s.MSGMap[pkgId];
      }
      return result;
    }),
  );

  // 容器尺寸
  const containerRef = useRef<HTMLDivElement>(null);
  const [tableHeight, setTableHeight] = useState(400);

  useEffect(() => {
    const el = containerRef.current;
    if (!el) return;

    const updateHeight = () => {
      // 减去 Checkbox 栏高度(48px) + 表头高度(40px)
      setTableHeight(Math.max(120, el.clientHeight - 88));
    };

    updateHeight();
    const observer = new ResizeObserver(updateHeight);
    observer.observe(el);
    return () => observer.disconnect();
  }, []);

  // 卫星 Checkbox 状态
  const [checkedSatIds, setCheckedSatIds] = useState<string[]>([]);

  // 当可用卫星变化时，默认全选
  useEffect(() => {
    setCheckedSatIds(availableSatellites.map((s) => s.value));
  }, [availableSatellites]);

  const checkAll =
    checkedSatIds.length === availableSatellites.length &&
    availableSatellites.length > 0;
  const isIndeterminate =
    checkedSatIds.length > 0 &&
    checkedSatIds.length < availableSatellites.length;

  const handleCheckAll = useCallback(() => {
    if (checkAll) {
      setCheckedSatIds([]);
    } else {
      setCheckedSatIds(availableSatellites.map((s) => s.value));
    }
  }, [checkAll, availableSatellites]);

  const handleSatCheck = useCallback((satId: string, checked: boolean) => {
    setCheckedSatIds((prev) =>
      checked ? [...prev, satId] : prev.filter((id) => id !== satId),
    );
  }, []);

  // 表格行数据（paramList）
  const tableData = useMemo<ParamRow[]>(() => {
    if (!currentPack?.paramList) return [];

    return currentPack.paramList.map((item, idx) => {
      // 后端 paramIdMap 值已经是 dataMap key 格式: "satID_pkgCode_paramId"
      // 直接使用，无需转换（pkgCode 已包含在值中）
      const rawMap: Record<string, string> =
        item.paramIdMap || (item as any).paramId || {};

      return {
        _key: `${win.value}_${idx}`,
        pc: item.pc,
        pn: item.pn,
        paramIdMap: rawMap,
      };
    });
  }, [currentPack, win.value]);

  // dataMap 默认值初始化（WS 数据到达前显示 '-'）
  useEffect(() => {
    const defaults: Record<string, AITParamDataItem> = {};
    for (const row of tableData) {
      if (!row.paramIdMap) continue;
      for (const pid of Object.values(row.paramIdMap)) {
        if (!scopedDataMap[pid]) {
          defaults[pid] = { paramValue: "-", rawValue: "" };
        }
      }
    }
    if (Object.keys(defaults).length > 0) {
      updateDataMap(defaults);
    }
  }, [tableData]); // eslint-disable-line react-hooks/exhaustive-deps

  // 已勾选的卫星列表
  const checkedSatellites = useMemo(
    () => availableSatellites.filter((s) => checkedSatIds.includes(s.value)),
    [availableSatellites, checkedSatIds],
  );

  // 动态生成列
  const columns = useMemo<ColumnsType<ParamRow>>(() => {
    const cols: ColumnsType<ParamRow> = [
      {
        title: "序号",
        key: "seq",
        width: 60,
        fixed: "left" as const,
        align: "center",
        render: (_: unknown, __: unknown, index: number) => index + 1,
      },
      {
        title: "参数代号",
        dataIndex: "pc",
        key: "pc",
        width: 120,
        fixed: "left" as const,
        align: "center",
        ellipsis: true,
        render: (val: string) => (val ? val.split("_")[0] : "-"),
      },
      {
        title: "参数名",
        dataIndex: "pn",
        key: "pn",
        width: 150,
        fixed: "left" as const,
        align: "center",
        ellipsis: true,
        render: (val: string) => val || "-",
      },
    ];

    // 动态卫星列
    for (const sat of checkedSatellites) {
      const pkgId = currentPack?.pkgId?.[sat.value] || "";
      const satelliteTime = scopedMSGMap[pkgId]?.satelliteTime || "-";

      cols.push({
        title: (
          <div className={styles.satelliteHeader}>
            <div className={styles.satelliteName}>{sat.label || sat.value}</div>
            <div className={styles.satelliteTime}>{satelliteTime}</div>
          </div>
        ),
        key: `sat_${sat.value}`,
        width: 160,
        align: "center",
        render: (_: unknown, row: ParamRow) => {
          // paramIdMap value 格式: "satelliteId_pkgCode_paramId"，与 dataMap key 完全一致
          const dataMapKey = row.paramIdMap?.[sat.value];
          if (!dataMapKey) return "-";

          const data = scopedDataMap[dataMapKey];
          if (!data) return "-";

          let value = "-";
          if (showType === "paramValue") {
            value = data.paramValue;
          } else if (showType === "rawValue") {
            value = data.rawValue;
          } else {
            value = `${data.paramValue} (${data.rawValue})`;
          }
          return <span title={value}>{value}</span>;
        },
      });
    }

    return cols;
  }, [checkedSatellites, currentPack, scopedMSGMap, scopedDataMap, showType]);

  if (!currentPack) {
    return (
      <div className={styles.windowEmpty}>
        <span>未找到参数包数据</span>
      </div>
    );
  }

  return (
    <div ref={containerRef} className={styles.windowContent}>
      {/* 卫星 Checkbox 栏 */}
      <div className={styles.checkboxBar}>
        {availableSatellites.length > 0 && (
          <>
            <Checkbox
              checked={checkAll}
              indeterminate={isIndeterminate}
              onChange={handleCheckAll}
            >
              全选 
            </Checkbox>
            <div className={styles.checkboxGroup}>
              {availableSatellites.map((sat) => (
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

      {/* 参数矩阵表格 */}
      <div className={styles.tableArea}>
        <Table<ParamRow>
          virtual
          scroll={{
            x: 60 + 120 + 150 + checkedSatellites.length * 160,
            y: tableHeight - 20,
          }}
          columns={columns}
          dataSource={tableData}
          rowKey="_key"
          pagination={false}
          size="small"
          bordered={false}
        />
      </div>
    </div>
  );
};

export default WindowContent;

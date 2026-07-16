import { create } from 'zustand';
import { devtools } from 'zustand/middleware';
import type { LayoutNode } from './components/DragSplit/types';
import type {
  ParamGroupRes,
  ShowType,
  InstructionData,
  FrameInterruptData,
  PackageData,
  AITParamDataItem,
  AITMessageData,
} from './types';

// 卫星选项（级联选择器中的卫星项）
export interface SatelliteOption {
  value: string;
  label: string;
  cnName?: string;
  children?: SatelliteOption[];
}

interface TelemetryState {
  // === 已有字段 ===
  selectedPackages: ParamGroupRes[];
  showType: ShowType;
  surveillanceData: InstructionData[];
  frameInterruptAlarmData: FrameInterruptData[];
  realtimeData: Record<string, PackageData[]>;
  paramGroups: ParamGroupRes[];
  dragSplitLayout: LayoutNode | null;
  refreshCounter: number;

  // === AIT 多星遥测新增字段 ===
  /** 级联选择器值（每个元素是 [parentId, childId] 路径） */
  satelliteIds: string[][];
  /** 遥测类型：true=实时(type=2), false=延时(type=21) */
  telemetryType: boolean;
  /** 参数实时数据映射：paramId → { paramValue, rawValue } */
  dataMap: Record<string, AITParamDataItem>;
  /** 按 pkgCode 索引的 dataMap 分区（用于窗口选择性订阅） */
  dataMapByPkg: Record<string, Record<string, AITParamDataItem>>;
  /** 包消息映射：packageId → 完整 WS 消息 */
  MSGMap: Record<string, AITMessageData>;
  /** 卫星 ID → 卫星选项信息映射 */
  satelliteIdMap: Record<string, SatelliteOption>;
  /** 已选卫星详情列表 */
  selectedSatelliteList: SatelliteOption[];
  /** 各卫星订阅的包 ID 列表：satelliteId → pkgId[] */
  subscribedPackages: Record<string, string[]>;
  /** 当前激活的窗口 key */
  currentWindow: string | null;

  // === Actions ===
  setSelectedPackages: (packages: ParamGroupRes[]) => void;
  setShowType: (type: ShowType) => void;
  addSurveillanceData: (data: InstructionData) => void;
  addFrameInterruptAlarmData: (data: FrameInterruptData) => void;
  updateRealtimeData: (packageId: string, data: PackageData) => void;
  setParamGroups: (groups: ParamGroupRes[]) => void;
  clearData: () => void;
  setDragSplitLayout: (layout: LayoutNode | null) => void;
  incrementRefreshCounter: () => void;

  // AIT 新增 Actions
  setSatelliteIds: (ids: string[][]) => void;
  setTelemetryType: (isRealtime: boolean) => void;
  /** 批量更新 dataMap（WS 数据到达时调用） */
  updateDataMap: (updates: Record<string, AITParamDataItem>, pkgCode?: string) => void;
  /** 更新 MSGMap（WS 消息到达时调用） */
  updateMSGMap: (packageId: string, data: AITMessageData) => void;
  /** 合并更新 dataMap + MSGMap + dataMapByPkg（单次 store 变更，高性能版） */
  updateAITData: (
    dataMapUpdates: Record<string, AITParamDataItem>,
    msgUpdates: Record<string, AITMessageData>,
  ) => void;
  /** 清空 dataMap、MSGMap 和 dataMapByPkg（遥测类型切换时调用） */
  clearRealtimeMaps: () => void;
  setSatelliteIdMap: (map: Record<string, SatelliteOption>) => void;
  setSelectedSatelliteList: (list: SatelliteOption[]) => void;
  setSubscribedPackages: (packages: Record<string, string[]>) => void;
  updateSubscribedPackage: (satelliteId: string, pkgId: string, action: 'add' | 'remove') => void;
  setCurrentWindow: (key: string | null) => void;
}

export const useTelemetryStore = create<TelemetryState>()(
  devtools(
    (set) => ({
      // === 已有字段 ===
      selectedPackages: [],
      showType: 'paramValue',
      surveillanceData: [],
      frameInterruptAlarmData: [],
      realtimeData: {},
      paramGroups: [],
      dragSplitLayout: null,
      refreshCounter: 0,

      // === AIT 新增字段 ===
      satelliteIds: [],
      telemetryType: true,
      dataMap: {},
      dataMapByPkg: {},
      MSGMap: {},
      satelliteIdMap: {},
      selectedSatelliteList: [],
      subscribedPackages: {},
      currentWindow: null,

      // === 已有 Actions ===
      setSelectedPackages: (packages) => set({ selectedPackages: packages }),
      setShowType: (type) => set({ showType: type }),
      addSurveillanceData: (data) =>
        set((state) => ({
          surveillanceData: [data, ...state.surveillanceData].slice(0, 500),
        })),
      addFrameInterruptAlarmData: (data) =>
        set((state) => ({
          frameInterruptAlarmData: [data, ...state.frameInterruptAlarmData].slice(0, 500),
        })),
      updateRealtimeData: (packageId, data) =>
        set((state) => ({
          realtimeData: {
            ...state.realtimeData,
            [packageId]: [data, ...(state.realtimeData[packageId] || [])].slice(0, 100),
          },
        })),
      setParamGroups: (groups) => set({ paramGroups: groups }),
      clearData: () =>
        set({
          surveillanceData: [],
          frameInterruptAlarmData: [],
          realtimeData: {},
        }),
      setDragSplitLayout: (layout) => set({ dragSplitLayout: layout }),
      incrementRefreshCounter: () => set((s) => ({ refreshCounter: s.refreshCounter + 1 })),

      // === AIT 新增 Actions ===
      setSatelliteIds: (ids) => set({ satelliteIds: ids }),
      setTelemetryType: (isRealtime) => set({ telemetryType: isRealtime }),
      updateDataMap: (updates, pkgCode?) =>
        set((state) => {
          const newDataMap = { ...state.dataMap, ...updates };
          const newByPkg = { ...state.dataMapByPkg };
          if (pkgCode && Object.keys(updates).length > 0) {
            newByPkg[pkgCode] = { ...(newByPkg[pkgCode] || {}), ...updates };
          }
          return { dataMap: newDataMap, dataMapByPkg: newByPkg };
        }),
      updateMSGMap: (packageId, data) =>
        set((state) => ({
          MSGMap: { ...state.MSGMap, [packageId]: data },
        })),
      updateAITData: (dataMapUpdates, msgUpdates) =>
        set((state) => {
          const newDataMap = { ...state.dataMap, ...dataMapUpdates };
          const newMSGMap = { ...state.MSGMap, ...msgUpdates };
          // 按 packageId (pkgId) 分组更新 dataMapByPkg 索引
          // 使用 packageId 作为 key（如 "1245707_AD"），与 currentPack.pkgId[satId] 保持一致
          const newByPkg = { ...state.dataMapByPkg };
          const groupedByPkgId: Record<string, Record<string, AITParamDataItem>> = {};
          for (const [key, value] of Object.entries(dataMapUpdates)) {
            // key 格式: "satelliteId_pkgCode_paramId"
            // 通过匹配 msgUpdates 中的 packageId 来确定归属
            let matchedPkgId: string | undefined;
            for (const [packageId, msgData] of Object.entries(msgUpdates)) {
              const satId = msgData.satelliteId;
              // 情况1: packageId 包含 satelliteId 前缀（如 "1245707_AD"）
              if (satId && packageId.startsWith(`${satId}_`) && key.startsWith(`${packageId}_`)) {
                matchedPkgId = packageId;
                break;
              }
              // 情况2: packageId 不含 satelliteId 前缀（如 "AD"），用 "satId_pkgId_" 匹配
              if (satId && key.startsWith(`${satId}_${packageId}_`)) {
                matchedPkgId = `${satId}_${packageId}`;
                break;
              }
            }
            if (matchedPkgId) {
              if (!groupedByPkgId[matchedPkgId]) groupedByPkgId[matchedPkgId] = {};
              groupedByPkgId[matchedPkgId][key] = value;
            }
          }
          for (const [pkgId, pkgUpdates] of Object.entries(groupedByPkgId)) {
            newByPkg[pkgId] = { ...(newByPkg[pkgId] || {}), ...pkgUpdates };
          }
          return { dataMap: newDataMap, MSGMap: newMSGMap, dataMapByPkg: newByPkg };
        }),
      clearRealtimeMaps: () => set({ dataMap: {}, MSGMap: {}, dataMapByPkg: {} }),
      setSatelliteIdMap: (map) => set({ satelliteIdMap: map }),
      setSelectedSatelliteList: (list) => set({ selectedSatelliteList: list }),
      setSubscribedPackages: (packages) => set({ subscribedPackages: packages }),
      updateSubscribedPackage: (satelliteId, pkgId, action) =>
        set((state) => {
          const current = state.subscribedPackages[satelliteId] || [];
          const updated = action === 'add'
            ? (current.includes(pkgId) ? current : [...current, pkgId])
            : current.filter((id) => id !== pkgId);
          return {
            subscribedPackages: {
              ...state.subscribedPackages,
              [satelliteId]: updated,
            },
          };
        }),
      setCurrentWindow: (key) => set({ currentWindow: key }),
    }),
    { name: 'TelemetryStore' },
  ),
);

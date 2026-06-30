import { create } from 'zustand';
import { devtools } from 'zustand/middleware';
import type { LayoutNode } from './components/DragSplit/types';
import type {
  ParamGroupRes,
  ShowType,
  InstructionData,
  FrameInterruptData,
  PackageData,
} from './types';

interface TelemetryState {
  selectedPackages: ParamGroupRes[];
  showType: ShowType;
  surveillanceData: InstructionData[];
  frameInterruptAlarmData: FrameInterruptData[];
  realtimeData: Record<string, PackageData[]>;
  paramGroups: ParamGroupRes[];
  setSelectedPackages: (packages: ParamGroupRes[]) => void;
  setShowType: (type: ShowType) => void;
  addSurveillanceData: (data: InstructionData) => void;
  addFrameInterruptAlarmData: (data: FrameInterruptData) => void;
  updateRealtimeData: (packageId: string, data: PackageData) => void;
  setParamGroups: (groups: ParamGroupRes[]) => void;
  clearData: () => void;
  dragSplitLayout: LayoutNode | null;
  setDragSplitLayout: (layout: LayoutNode | null) => void;
  refreshCounter: number;
  incrementRefreshCounter: () => void;
}

export const useTelemetryStore = create<TelemetryState>()(
  devtools(
    (set) => ({
      selectedPackages: [],
      showType: 'paramValue',
      surveillanceData: [],
      frameInterruptAlarmData: [],
      realtimeData: {},
      paramGroups: [],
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
      dragSplitLayout: null,
      setDragSplitLayout: (layout) => set({ dragSplitLayout: layout }),
      refreshCounter: 0,
      incrementRefreshCounter: () => set((s) => ({ refreshCounter: s.refreshCounter + 1 })),
    }),
    { name: 'TelemetryStore' },
  ),
);

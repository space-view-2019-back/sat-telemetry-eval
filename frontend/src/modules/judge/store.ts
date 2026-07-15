import { create } from 'zustand';
import type { StyleOption, DataVersion, ParaClassGroup, CmdClassGroup } from './types';

interface JudgeState {
  /** 当前选中的型号编码 */
  selectedStyleCode: string;
  /** 可用型号列表 */
  styles: StyleOption[];
  /** 当前选中的批次 PARENT_GUID */
  selectedParentGUID: string;
  /** 可用批次列表 */
  dataVersions: DataVersion[];
  /** 当前选中的参数包 GUID */
  selectedParaClassGUID: string;
  /** 参数包分组列表 */
  paraClassGroups: ParaClassGroup[];
  /** 当前选中的指令分类 GUID */
  selectedCmdClassGUID: string;
  /** 指令分类分组列表 */
  cmdClassGroups: CmdClassGroup[];
  setSelectedStyleCode: (code: string) => void;
  setStyles: (styles: StyleOption[]) => void;
  setSelectedParentGUID: (guid: string) => void;
  setDataVersions: (versions: DataVersion[]) => void;
  setSelectedParaClassGUID: (guid: string) => void;
  setParaClassGroups: (groups: ParaClassGroup[]) => void;
  setSelectedCmdClassGUID: (guid: string) => void;
  setCmdClassGroups: (groups: CmdClassGroup[]) => void;
}

export const useJudgeStore = create<JudgeState>((set) => ({
  selectedStyleCode: '',
  styles: [],
  selectedParentGUID: '',
  dataVersions: [],
  selectedParaClassGUID: '',
  paraClassGroups: [],
  selectedCmdClassGUID: '',
  cmdClassGroups: [],
  setSelectedStyleCode: (code) => set({ selectedStyleCode: code }),
  setStyles: (styles) => set({ styles }),
  setSelectedParentGUID: (guid) => set({ selectedParentGUID: guid }),
  setDataVersions: (versions) => set({ dataVersions: versions }),
  setSelectedParaClassGUID: (guid) => set({ selectedParaClassGUID: guid }),
  setParaClassGroups: (groups) => set({ paraClassGroups: groups }),
  setSelectedCmdClassGUID: (guid) => set({ selectedCmdClassGUID: guid }),
  setCmdClassGroups: (groups) => set({ cmdClassGroups: groups }),
}));

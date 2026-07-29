import { create } from 'zustand';
import type { ParamRuleOverrides } from './types';

/**
 * 参数判读规则 — 覆盖层 Store
 *
 * 真实判读规则来自卫星测控配置库（KT_4_B_JD 等），是只读数据，
 * 本 Store 仅管理用户对规则的"本地覆盖层"（启用状态 + 备注），
 * 按卫星（styleCode + parentGUID）隔离，持久化到 localStorage。
 *
 * 同时持有当前选中的型号/卫星，供规则页与报告页共享。
 */

const OVERRIDE_KEY_PREFIX = 'param-rule-overrides';

/** localStorage key：param-rule-overrides::{styleCode}::{parentGUID} */
function storageKey(styleCode: string, parentGUID: string): string {
  return `${OVERRIDE_KEY_PREFIX}::${styleCode}::${parentGUID}`;
}

/** 读取覆盖层（数据损坏时返回空对象，不抛错） */
function readOverrides(styleCode: string, parentGUID: string): ParamRuleOverrides {
  try {
    const raw = localStorage.getItem(storageKey(styleCode, parentGUID));
    if (!raw) return {};
    const parsed: unknown = JSON.parse(raw);
    if (typeof parsed !== 'object' || parsed === null || Array.isArray(parsed)) return {};
    return parsed as ParamRuleOverrides;
  } catch {
    return {};
  }
}

/** 写入覆盖层 */
function writeOverrides(styleCode: string, parentGUID: string, overrides: ParamRuleOverrides): void {
  localStorage.setItem(storageKey(styleCode, parentGUID), JSON.stringify(overrides));
}

interface RuleOverrideState {
  /** 当前选中型号编码（如 KT_4_B_JD），空串表示未选 */
  selectedStyleCode: string;
  /** 当前选中数据版本（卫星级 GUID，string），空串表示未选 */
  selectedParentGUID: string;
  /** 当前选中卫星的标签（如"鉴定件203星"，用于导出与展示） */
  selectedParentLabel: string;
  /** 当前卫星的覆盖层 */
  overrides: ParamRuleOverrides;

  setSelectedStyleCode: (styleCode: string) => void;
  setSelectedParent: (parentGUID: string, label: string) => void;
  /** 加载指定卫星的覆盖层（选定卫星后调用） */
  loadOverrides: (styleCode: string, parentGUID: string) => void;
  /** 切换启用状态（无记录时默认 true） */
  toggleOverride: (itemGUID: string) => void;
  /** 更新备注 */
  updateRemark: (itemGUID: string, remark: string) => void;
  /** 生效的启用状态（无记录时默认 true） */
  getEffectiveEnabled: (itemGUID: string) => boolean;
  /** 获取备注（无记录返回空串） */
  getRemark: (itemGUID: string) => string;
  /** 导出当前卫星覆盖层 */
  exportOverrides: () => ParamRuleOverrides;
}

export const useRuleOverrideStore = create<RuleOverrideState>((set, get) => ({
  selectedStyleCode: '',
  selectedParentGUID: '',
  selectedParentLabel: '',
  overrides: {},

  setSelectedStyleCode: (styleCode) => set({ selectedStyleCode: styleCode }),

  setSelectedParent: (parentGUID, label) =>
    set({ selectedParentGUID: parentGUID, selectedParentLabel: label }),

  loadOverrides: (styleCode, parentGUID) => {
    set({ overrides: readOverrides(styleCode, parentGUID) });
  },

  toggleOverride: (itemGUID) => {
    const { selectedStyleCode, selectedParentGUID, overrides } = get();
    if (!selectedStyleCode || !selectedParentGUID) return;
    const current = overrides[itemGUID]?.enabled ?? true;
    const next: ParamRuleOverrides = {
      ...overrides,
      [itemGUID]: { ...overrides[itemGUID], enabled: !current },
    };
    writeOverrides(selectedStyleCode, selectedParentGUID, next);
    set({ overrides: next });
  },

  updateRemark: (itemGUID, remark) => {
    const { selectedStyleCode, selectedParentGUID, overrides } = get();
    if (!selectedStyleCode || !selectedParentGUID) return;
    const next: ParamRuleOverrides = {
      ...overrides,
      [itemGUID]: { ...overrides[itemGUID], remark },
    };
    writeOverrides(selectedStyleCode, selectedParentGUID, next);
    set({ overrides: next });
  },

  getEffectiveEnabled: (itemGUID) => get().overrides[itemGUID]?.enabled ?? true,

  getRemark: (itemGUID) => get().overrides[itemGUID]?.remark ?? '',

  exportOverrides: () => get().overrides,
}));

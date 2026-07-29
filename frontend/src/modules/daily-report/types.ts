/**
 * daily-report 模块 — 类型定义
 */

/** 报表列表项 */
export interface ReportListItem {
  /** 唯一标识（使用日期字符串，便于 URL 语义化） */
  id: string;
  /** 报告日期，格式 YYYY-MM-DD */
  reportDate: string;
  /** 报告标题 */
  reportTitle: string;
  /** 报告状态 */
  status: 'completed' | 'in_progress' | 'draft';
  /** 创建时间（ISO 8601） */
  createdAt: string;
  /** 更新时间（ISO 8601） */
  updatedAt: string;
}

// ===== 参数判读规则（来自卫星测控配置库，只读） =====

/**
 * 参数判读规则项（后端 GET /api/judge/param-rules 返回）
 * B_JUDGE_ITEM 按参数维度聚合，int64 字段均为 string（防 JS 精度丢失）
 */
export interface ParamRuleItem {
  /** 判读项 GUID（B_JUDGE_ITEM.GUID，覆盖层主键） */
  itemGUID: string;
  /** 参数代号（VALUE01），如 "NS0014" */
  paraCode: string;
  /** 参数名称（LEFT JOIN B_PARAM，可能为空） */
  paraName: string;
  /** 参数单位（LEFT JOIN B_PARAM，可能为空），如 "A" */
  paraUnit: string;
  /** 判读算法 GUID（主库 B_ALGORITHM） */
  algorithmGUID: string;
  /** 判读算法名称，如 "区间范围" */
  algorithmName: string;
  /** 判据 GUID（B_JUDGE） */
  judgeGUID: string;
  /** 判据编码，如 "A0001_B001" */
  judgeCode: string;
  /** 关联指令编码，如 "A0001" */
  cmdCode: string;
  /** 关联指令名称，如 "星载机A开B关" */
  cmdName: string;
  /** 超时时间（毫秒），如 "12000" */
  timeout: string;
  /** 是否影响序列：2301=影响，2300=不影响 */
  isEftSeq: string;
  /** 前缀标志：1=前缀判读，0=非前缀 */
  prenexFlag: string;
  /** 算法参数 VALUE01~VALUE20 中的非空项 */
  values: Record<string, string>;
  /** 判读项摘要，如 "NS0014_星载计算机A机工作电流；0.5；0.7；" */
  itemDesc: string;
  /** 项内排序 */
  orderBy: string;
}

/** 本地覆盖层单项（启用状态 + 备注，按卫星隔离存储于 localStorage） */
export interface ParamRuleOverride {
  enabled?: boolean;
  remark?: string;
}

/** 本地覆盖层：itemGUID → 覆盖内容 */
export type ParamRuleOverrides = Record<string, ParamRuleOverride>;

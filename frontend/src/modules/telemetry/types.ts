// WebSocket 消息类型枚举
export enum WSMessageType {
  Heartbeat = 0,
  Instruction = 1,
  TelemetryPackage = 2,
  Frame = 3,
  PackageData = 4,
  CustomParam = 5,
  FrameJumpAlert = 6,
  VersionLog = 7,
  DelayedPackage = 21,
  DelayedPkgData = 41,
}

// 客户端发送消息
export interface ClientMessage {
  type: WSMessageType;
  params?: string;
}

// 服务端推送消息
export interface ServerMessage {
  type: WSMessageType;
  data: any;
}

// 监视信息数据
export interface InstructionData {
  waterId: string;
  starCode: string;
  starName: string;
  commandCode: string;
  commandDataBlock: string;
  sendType: string;
  cackDesc: string;
  sendCommandTime: string;
  cackCommandTime: string;
  commandResult: number;
  judgeLogs?: Record<string, JudgeLog>;
}

export interface JudgeLog {
  judgeType: number;
  judgeResultDesc: string;
  judgeResult: number;
  starCode: string;
}

// 帧中断报警数据（对应 Redis 协议 MTP:TM:TM_FRAME:{serialNum}:FRAME_JUMP_ALERT）
export interface FrameInterruptData {
  starCode: string;
  starName: string;
  alertContent: string;
  alertTime: string;
  frameNum: number;
  /** 帧源码（Redis 协议 frameHex） */
  frameHex?: string;
  /** 上一帧计数（Redis 协议 lastFrame） */
  lastFrame?: number;
  /** 当前帧计数（Redis 协议 currFrame） */
  currFrame?: number;
  /** 跳帧发生时间（Redis 协议 jumpTime） */
  jumpTime?: string;
}

// 遥测包数据（对应 Java PushPackageDataVo）
export interface PackageData {
  packageId: string;
  satelliteTime: string;
  paramDataList: ParamValue[];
}

export interface ParamValue {
  paramId: string;
  rawValue: string;
  paramValue: string;
  error?: boolean;
}

// 参数包分组响应（与 Vue ParamGroupRes 对齐）
export interface ParamGroupRes {
  sysCode: string;
  packageGroups: PackageGroup[];
}

export interface PackageGroup {
  pkgCode: string;
  pkgId: Record<string, string>;
  paramList: PackageParamGroup[];
}

// 参数项（每行参数，包含各卫星的 paramId 映射）
export interface PackageParamGroup {
  pc: string;  // 参数代号
  pn: string;  // 参数名
  paramIdMap: Record<string, string>; // satelliteId → paramId
}

// AIT 实时数据项（dataMap 中的值）
export interface AITParamDataItem {
  paramValue: string;
  rawValue: string;
}

// AIT WebSocket 消息数据（MSGMap 中的值，对应 Vue onWSAitMessageOBJ）
export interface AITMessageData {
  satelliteId: string;
  packageId: string;
  satelliteTime: string;
  insertTime?: string;
  paramDataList: Array<{
    paramId: string;
    rawValue: string;
    paramValue: string;
    error?: boolean;
  }>;
}

// 显示类型
export type ShowType = 'paramValue' | 'rawValue' | 'paramValueAndRawValue';

// 帧监视消息（对应后端 AitFrameDataVO）
export interface FrameMessage {
  satelliteId: string;
  testLevel?: string;
  frameIdx?: number;
  frameIdxError?: boolean;
  gatherTime?: string;        // 采集时间
  tmFrameData?: string[];     // 帧字节数组（十六进制，如 ["75","00","4C", ...]）
  crcResult?: number;         // CRC 校验结果，0 表示正常
}

// 图表轻量帧数据（仅保留柱状图所需字段，避免存储完整 tmFrameData）
export interface ChartFrameData {
  byteLength: number;
  frameIdx?: number;
  gatherTime?: string;
  satelliteId: string;
}

// 帧表格行（splitFrameRowsByLength 输出，每行为按行长度切分的一段字节）
export interface FrameRow {
  _key: string;
  frameStatus: string;        // 正常 / 异常
  gatherTime: string;
  frameIdx: number | string;
  [col: string]: string | number; // W0..Wn 字节列
}

export interface FrameParamValue {
  paramId: string;
  paramName: string;
  rawValue: string;
  paramValue: string;
  position: number;
  length: number;
}

// 分包监视数据
export interface SubpackageData {
  packageId: string;
  packageCode: string;
  packageName: string;
  satelliteId: string;
  satelliteName: string;
  recvTime: string;
  params: SubpackageParam[];
  /** 原始 WebSocket 数据对象（用于元数据展示） */
  rawObj?: Record<string, unknown>;
  /** tmPkgData 解析后的字节数组（十六进制字符串） */
  tmPkgDataBytes?: string[];
}

export interface SubpackageParam {
  paramId: string;
  paramCode: string;
  paramName: string;
  rawValue: string;
  paramValue: string;
  unit: string;
  updateTime: string;
}

// 自定义参数数据
export interface CustomParamRow {
  satelliteName: string;
  satelliteId: string;
  modelName: string;
  sourceLabel: string;
  paramName: string;
  paramCode: string;
  paramId: string;
  currentValue: string;
  rawValue: string;
  unit: string;
  updateTime: string;
}

// 保存的自定义参数分组
export interface SavedParamGroup {
  id: string;
  name: string;
  satelliteIds: string[];
  packageValue: string;
  paramIdMap: Record<string, Record<string, string>>;
  createdAt: string;
}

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

// 帧中断报警数据
export interface FrameInterruptData {
  starCode: string;
  starName: string;
  alertContent: string;
  alertTime: string;
  frameNum: number;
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

// 参数包分组响应
export interface ParamGroupRes {
  sysCode: string;
  packageGroups: PackageGroup[];
}

export interface PackageGroup {
  pkgCode: string;
  pkgId: Record<string, string>;
  paramList: PackageParamGroup[];
}

export interface PackageParamGroup {
  pc: string;
  pn: string;
  paramId: Record<string, string>;
}

// 显示类型
export type ShowType = 'paramValue' | 'rawValue' | 'paramValueAndRawValue';

// 帧监视数据
export interface FrameData {
  frameNum: number;
  satelliteId: string;
  satelliteName: string;
  frameLength: number;
  frameData: string;       // 原始帧数据（十六进制字符串）
  frameTime: string;
  gatherTime?: string;     // 采集时间
  paramValues?: FrameParamValue[];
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

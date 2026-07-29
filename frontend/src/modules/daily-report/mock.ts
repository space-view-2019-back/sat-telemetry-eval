import type { ReportListItem } from './types';

/**
 * 每日数据判读总结报告 — Mock 数据
 * 用于 Demo 演示，替代真实接口调用
 */

// ===== 报表列表 =====
export const mockReportList: ReportListItem[] = [
  {
    id: '2025-08-12',
    reportDate: '2025-08-12',
    reportTitle: '每日数据判读总结报告',
    status: 'completed',
    createdAt: '2025-08-12T18:00:00Z',
    updatedAt: '2025-08-12T18:30:00Z',
  },
  {
    id: '2025-08-11',
    reportDate: '2025-08-11',
    reportTitle: '每日数据判读总结报告',
    status: 'completed',
    createdAt: '2025-08-11T18:00:00Z',
    updatedAt: '2025-08-11T18:30:00Z',
  },
  {
    id: '2025-08-10',
    reportDate: '2025-08-10',
    reportTitle: '每日数据判读总结报告',
    status: 'completed',
    createdAt: '2025-08-10T18:00:00Z',
    updatedAt: '2025-08-10T18:30:00Z',
  },
  {
    id: '2025-08-09',
    reportDate: '2025-08-09',
    reportTitle: '每日数据判读总结报告',
    status: 'in_progress',
    createdAt: '2025-08-09T18:00:00Z',
    updatedAt: '2025-08-09T17:00:00Z',
  },
  {
    id: '2025-08-08',
    reportDate: '2025-08-08',
    reportTitle: '每日数据判读总结报告',
    status: 'draft',
    createdAt: '2025-08-08T09:00:00Z',
    updatedAt: '2025-08-08T09:00:00Z',
  },
];

// ===== 1. 基本情况 =====
export interface BasicInfo {
  phase: string;
  personnel: string[];
  station: string;
  startTime: string;
  endTime: string;
}

export const mockBasicInfo: BasicInfo = {
  phase: '桌面联试阶段',
  personnel: ['张三', '李四'],
  station: '北三工位',
  startTime: '2025-08-12 09:10:00',
  endTime: '2025-08-12 18:10:00',
};

// ===== 2. 测试内容 =====
export interface TestContent {
  items: string[];
}

export const mockTestContent: TestContent = {
  items: [
    '测控信道打通',
    '卫星供电接口检查',
    '星载计算机功能验证',
    '电源控制模块测试',
    '星务接口板通信测试',
  ],
};

// ===== 3. 指令执行统计 =====
export interface CommandStats {
  total: number;
  direct: number;
  indirect: number;
  success: number;
  failed: number;
}

export const mockCommandStats: CommandStats = {
  total: 128,
  direct: 86,
  indirect: 42,
  success: 122,
  failed: 6,
};

// 指令分布
export interface CommandDistribution {
  category: string;
  count: number;
  percentage: number;
}

export const mockCommandDistribution: CommandDistribution[] = [
  { category: '测控A机指令', count: 32, percentage: 25.0 },
  { category: '测控B机指令', count: 28, percentage: 21.9 },
  { category: '载荷指令', count: 24, percentage: 18.7 },
  { category: '星务指令', count: 26, percentage: 20.3 },
  { category: '控制指令', count: 18, percentage: 14.1 },
];

// 指令执行失败详情
export interface FailedCommand {
  index: number;
  code: string;
  name: string;
  sendTime: string;
  failReason: string;
}

export const mockFailedCommands: FailedCommand[] = [
  {
    index: 1,
    code: 'N002',
    name: '星敏A加电',
    sendTime: '2025-08-12 17:14:40.2',
    failReason: '超下限:XS0017:0.000,预期:[3.000,4.000]',
  },
  {
    index: 2,
    code: 'X005',
    name: '星敏A通信禁止',
    sendTime: '2025-08-12 17:14:45.1',
    failReason: 'XS0017:0-禁止,预期:1-使能',
  },
  {
    index: 3,
    code: 'N015',
    name: '载荷B断电',
    sendTime: '2025-08-12 14:32:10.5',
    failReason: '超上限:XS0023:5.120,预期:[0.000,5.000]',
  },
  {
    index: 4,
    code: 'C008',
    name: '控制板复位',
    sendTime: '2025-08-12 15:05:22.8',
    failReason: '指令超时:响应时间>3000ms',
  },
  {
    index: 5,
    code: 'S012',
    name: '星务模式切换',
    sendTime: '2025-08-12 16:20:33.0',
    failReason: '返回值异常:模式字=0x03,预期:0x01',
  },
  {
    index: 6,
    code: 'T003',
    name: '测控B机加电',
    sendTime: '2025-08-12 17:45:12.3',
    failReason: '超下限:XS0031:2.100,预期:[3.000,5.000]',
  },
];

// ===== 4. 星上软件版本统计 =====
export interface SoftwareVersion {
  index: number;
  name: string;
  category: string;
  versions: { period: string; version: string }[];
}

export const mockSoftwareVersions: SoftwareVersion[] = [
  {
    index: 1,
    name: '星载计算机引导软件',
    category: 'CPU软件',
    versions: [
      { period: '09:10~12:00', version: '1.2.3' },
      { period: '14:00~18:10', version: '1.2.3' },
    ],
  },
  {
    index: 2,
    name: '星载计算机星务软件',
    category: 'CPU软件',
    versions: [
      { period: '09:10~12:00', version: '2.1.0' },
      { period: '14:00~18:10', version: '2.1.1' },
    ],
  },
  {
    index: 3,
    name: '星载计算机控制软件',
    category: 'CPU软件',
    versions: [
      { period: '09:10~12:00', version: '1.5.2' },
      { period: '14:00~18:10', version: '1.5.2' },
    ],
  },
  {
    index: 4,
    name: '电源控制模块应用软件',
    category: 'CPU软件',
    versions: [
      { period: '09:10~12:00', version: '3.0.1' },
      { period: '14:00~18:10', version: '3.0.1' },
    ],
  },
  {
    index: 5,
    name: '电源控制模块引导软件',
    category: 'CPU软件',
    versions: [
      { period: '09:10~12:00', version: '1.0.0' },
      { period: '14:00~18:10', version: '1.0.0' },
    ],
  },
  {
    index: 6,
    name: '星载机星务接口板FPGA',
    category: 'FPGA',
    versions: [
      { period: '09:10~12:00', version: '4.2.0' },
      { period: '14:00~18:10', version: '4.2.0' },
    ],
  },
  {
    index: 7,
    name: '星载机控制接口板FPGA',
    category: 'FPGA',
    versions: [
      { period: '09:10~12:00', version: '3.1.5' },
      { period: '14:00~18:10', version: '3.1.5' },
    ],
  },
];

// ===== 5. 重要参数监视结果 =====
export interface MonitorParameter {
  index: number;
  code: string;
  name: string;
  normalRange: string;
  actualRange: string;
  isNormal: boolean;
  remark: string;
}

export const mockMonitorParameters: MonitorParameter[] = [
  {
    index: 1,
    code: 'XS001',
    name: '星载机5V供电（V）',
    normalRange: '5.2~5.4',
    actualRange: '5.334~5.337',
    isNormal: true,
    remark: '',
  },
  {
    index: 2,
    code: 'XS002',
    name: 'CPU板工作电流（A）',
    normalRange: '0.08~0.16',
    actualRange: '0.1023~0.1247',
    isNormal: true,
    remark: '',
  },
  {
    index: 3,
    code: 'XS003',
    name: '星务接口板工作电流（A）',
    normalRange: '0.11~0.19',
    actualRange: '0.1080~0.1378',
    isNormal: false,
    remark: '下限超差0.002A',
  },
  {
    index: 4,
    code: 'XS004',
    name: '控制接口板1工作电流（A）',
    normalRange: '0.12~0.20',
    actualRange: '0.1439~0.1546',
    isNormal: true,
    remark: '',
  },
  {
    index: 5,
    code: 'XS005',
    name: '控制接口板2工作电流（A）',
    normalRange: '0.10~0.18',
    actualRange: '0.1119~0.1226',
    isNormal: true,
    remark: '',
  },
  {
    index: 6,
    code: 'XS006',
    name: '接口扩展板II工作电流（A）',
    normalRange: '0.08~0.16',
    actualRange: '0.1023~0.1185',
    isNormal: true,
    remark: '',
  },
  {
    index: 7,
    code: 'XS007',
    name: '星载机-CPU板A温度（℃）',
    normalRange: '15~50',
    actualRange: '23~30',
    isNormal: true,
    remark: '',
  },
  {
    index: 8,
    code: 'XS008',
    name: '星载机-CPU板B温度（℃）',
    normalRange: '15~50',
    actualRange: '10~29',
    isNormal: false,
    remark: '温度下限超差5℃',
  },
  {
    index: 9,
    code: 'XS009',
    name: 'FLASH双错计数',
    normalRange: '不变',
    actualRange: '0',
    isNormal: true,
    remark: '',
  },
  {
    index: 10,
    code: 'XS010',
    name: 'RAM双错计数',
    normalRange: '不变',
    actualRange: '+1',
    isNormal: false,
    remark: '出现1次双错',
  },
];

// ===== 6. 测试异常情况及处理 =====
export interface TestAnomaly {
  timeRange: string;
  description: string;
  handling: string;
}

export const mockAnomalies: TestAnomaly[] = [
  {
    timeRange: '09:10:00~09:11:00',
    description: '星务接口板在加电通信状态下，出现通信异常，接口板工作电流低于正常范围下限。',
    handling:
      '经排查为接口板初始化时序问题，重新上电后恢复正常。在15:10:00~15:11:00进行通信补充测试，结果正常。',
  },
  {
    timeRange: '14:20:00~14:25:00',
    description: 'CPU板B温度读数偏低，实测值10℃，低于正常范围下限15℃。',
    handling:
      '确认为温度传感器校准偏差，传感器本身工作正常。已记录偏差值，建议后续校准传感器。',
  },
  {
    timeRange: '16:45:00~16:50:00',
    description: 'RAM双错计数增加1次，出现单粒子翻转现象。',
    handling: '执行RAM擦写操作后计数清零，后续监测未再出现异常。已在异常日志中记录详细时间戳和地址信息。',
  },
];

// ===== 7. 测试结论 =====
export interface TestConclusion {
  totalCommands: number;
  commandAccuracy: number;
  parameterNormalRate: number;
  abnormalParameters: string[];
  overallResult: 'pass' | 'conditional_pass' | 'fail';
}

export const mockConclusion: TestConclusion = {
  totalCommands: 128,
  commandAccuracy: 95.3,
  parameterNormalRate: 70,
  abnormalParameters: ['XS003 星务接口板工作电流', 'XS008 CPU板B温度', 'XS010 RAM双错计数'],
  overallResult: 'conditional_pass',
};

// ===== 汇总导出 =====
export const dailyReportData = {
  reportDate: '2025-08-12',
  reportTitle: '每日数据判读总结报告',
  basicInfo: mockBasicInfo,
  testContent: mockTestContent,
  commandStats: mockCommandStats,
  commandDistribution: mockCommandDistribution,
  failedCommands: mockFailedCommands,
  softwareVersions: mockSoftwareVersions,
  monitorParameters: mockMonitorParameters,
  anomalies: mockAnomalies,
  conclusion: mockConclusion,
};

import { useCallback, useEffect, useRef, useState } from 'react';
import { useWebSocket } from './useWebSocket';
import {
  WSMessageType,
  type ServerMessage,
  type SubpackageData,
  type SubpackageParam,
} from '../types';
import { getWebSocketUrl, WS_AIT_INFO_PATH, parsePkgDataToBytes } from '../utils';

/** 包头字段 → 中文名称映射 */
const HEAD_FIELD_NAMES: Record<string, string> = {
  version: '版本号',
  type: '类型',
  auxiliaryGuidFlag: '辅助导标识',
  applicationProcessDiscern: '应用过程标识',
  splitFlag: '分段标识',
  sequenceCount: '序列计数',
  packageLength: '包长度',
  alertCount: '报警计数',
};

/**
 * 解析 TM_PACKAGE 原始数据，转换为 SubpackageData 格式
 * 后端 Redis payload 是双重 JSON 编码的字符串
 */
function parseRawPackageData(raw: unknown): SubpackageData | null {
  let obj = raw;

  // data 可能是 JSON 字符串（双重编码）或直接是对象
  if (typeof obj === 'string') {
    try {
      obj = JSON.parse(obj);
    } catch {
      return null;
    }
  }

  if (!obj || typeof obj !== 'object') return null;

  const d = obj as Record<string, unknown>;
  const starCode = String(d.starCode ?? '');
  const pkgCode = String(d.tmPkgCode ?? '');
  const packageId = `${starCode}_${pkgCode}`;

  // 解析 tmPkgHeadData（也是 JSON 字符串）
  let headData: Record<string, unknown> = {};
  if (typeof d.tmPkgHeadData === 'string') {
    try {
      headData = JSON.parse(d.tmPkgHeadData);
    } catch {
      // 忽略解析失败
    }
  }

  const now = new Date().toISOString();
  const params: SubpackageParam[] = [];

  // 包头解析字段
  for (const [field, name] of Object.entries(HEAD_FIELD_NAMES)) {
    if (headData[field] !== undefined) {
      params.push({
        paramId: `${packageId}_${field}`,
        paramCode: field,
        paramName: name,
        rawValue: String(headData[field]),
        paramValue: String(headData[field]),
        unit: '',
        updateTime: now,
      });
    }
  }

  // 包级元数据
  const metaFields: [string, string, string][] = [
    [String(d.tmPkgFlag ?? ''), 'tmPkgFlag', '包标识'],
    [String(d.tmPkgData ?? ''), 'tmPkgData', '包数据'],
    [String(d.gatherTime ?? ''), 'gatherTime', '采集时间'],
    [String(d.testLevel ?? ''), 'testLevel', '测试级别'],
    [String(d.dataSource ?? ''), 'dataSource', '数据源'],
  ];
  for (const [value, code, name] of metaFields) {
    if (value && value !== 'undefined') {
      params.push({
        paramId: `${packageId}_${code}`,
        paramCode: code,
        paramName: name,
        rawValue: value,
        paramValue: value,
        unit: '',
        updateTime: now,
      });
    }
  }

  // 解析 tmPkgData 字节数组
  const tmPkgDataHex = String(d.tmPkgData ?? '');
  const tmPkgDataBytes = parsePkgDataToBytes(tmPkgDataHex);

  return {
    packageId,
    packageCode: pkgCode,
    packageName: pkgCode,
    satelliteId: starCode,
    satelliteName: starCode,
    recvTime: String(d.gatherTime ?? ''),
    params,
    rawObj: d,
    tmPkgDataBytes,
  };
}

/**
 * 分包数据 WebSocket Hook
 * @param selectedPkgCodes 选中的包编码列表，用于 PackageData 精确订阅
 */
export function useSubpackageWebSocket(selectedPkgCodes: string[] = []) {
  const [subpackageData, setSubpackageData] = useState<Record<string, SubpackageData>>({});

  const handleMessage = useCallback(
    (msg: ServerMessage) => {
      if (msg.type === WSMessageType.PackageData) {
        const parsed = parseRawPackageData(msg.data);
        if (parsed) {
          setSubpackageData((prev) => ({
            ...prev,
            [parsed.packageId]: parsed,
          }));
        }
      }
    },
    [],
  );

  const { send } = useWebSocket({
    url: getWebSocketUrl(WS_AIT_INFO_PATH),
    onMessage: handleMessage,
    onOpen: () => {
      if (selectedPkgCodes.length > 0) {
        send({ type: WSMessageType.PackageData, params: selectedPkgCodes.join(',') });
      }
    },
  });

  // 使用 ref 保持最新的 send，避免回调闭包问题
  const sendRef = useRef(send);
  sendRef.current = send;

  // 选中的包编码变化 → 重新订阅 PackageData（精确到包级别）
  const pkgKey = JSON.stringify(selectedPkgCodes);
  useEffect(() => {
    if (selectedPkgCodes.length > 0) {
      sendRef.current({ type: WSMessageType.PackageData, params: selectedPkgCodes.join(',') });
    }
  }, [pkgKey]);

  const clearData = useCallback(() => setSubpackageData({}), []);

  return { subpackageData, clearData, send };
}

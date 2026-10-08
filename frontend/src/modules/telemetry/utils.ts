import type { FrameMessage, FrameRow } from './types';

/**
 * 按“遥测帧行长度”将一帧的 tmFrameData 切分为表格行（网格展示）
 * 参考 H5-SpaceFusion telemetryFrameMonitor/hooks/table.ts
 */
export function splitFrameRowsByLength(
  message: FrameMessage,
  rowLength: number,
): FrameRow[] {
  const safeRowLength = Math.max(1, Number(rowLength) || 1);
  const frameBytes = Array.isArray(message.tmFrameData) ? message.tmFrameData : [];
  const frameStatus = message.crcResult === 0 ? '正常' : '异常';
  const gatherTime = message.gatherTime || '';
  const frameIdx = message.frameIdx ?? '';
  const rows: FrameRow[] = [];

  for (
    let rowStart = 0, rowIndex = 0;
    rowStart < frameBytes.length;
    rowStart += safeRowLength, rowIndex += 1
  ) {
    const row: FrameRow = {
      _key: `${message.satelliteId}-${frameIdx}-${rowIndex}`,
      frameStatus,
      gatherTime,
      frameIdx,
    };

    for (let index = 0; index < safeRowLength; index += 1) {
      row[`W${index}`] = frameBytes[rowStart + index] ?? '';
    }

    rows.push(row);
  }

  return rows;
}

// WebSocket URL 构造
export function getWebSocketUrl(path: string): string {
  // 开发环境直接连接后端，避免代理问题
  if (process.env.NODE_ENV === 'development') {
    return `ws://localhost:8002${path}`;
  }
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
  return `${protocol}//${window.location.host}${path}`;
}

export const WS_AIT_INFO_PATH = '/api/socket/ait-info';

/**
 * 将 tmPkgData 十六进制字符串解析为字节数组
 * 例："0000004A10..." → ["00", "00", "00", "4A", "10", ...]
 */
export function parsePkgDataToBytes(hexString: string): string[] {
  if (!hexString || hexString.length < 2) return [];
  const bytes: string[] = [];
  for (let i = 0; i < hexString.length; i += 2) {
    bytes.push(hexString.slice(i, i + 2).toUpperCase());
  }
  return bytes;
}

/**
 * 将字节数组按行长度切分为表格行（类似 splitFrameRowsByLength）
 */
export function splitPkgDataRows(
  bytes: string[],
  rowLength: number,
): FrameRow[] {
  const safeRowLength = Math.max(1, Number(rowLength) || 1);
  const rows: FrameRow[] = [];

  for (
    let rowStart = 0, rowIndex = 0;
    rowStart < bytes.length;
    rowStart += safeRowLength, rowIndex += 1
  ) {
    const row: FrameRow = {
      _key: `pkg-row-${rowIndex}`,
      frameStatus: '正常',
      gatherTime: '',
      frameIdx: rowIndex,
    };

    for (let index = 0; index < safeRowLength; index += 1) {
      row[`W${index}`] = bytes[rowStart + index] ?? '';
    }

    rows.push(row);
  }

  return rows;
}

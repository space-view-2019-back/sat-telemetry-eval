// frontend/src/modules/telemetry/hooks/useAITWebSocket.ts
import { useCallback, useEffect, useRef } from 'react';
import { useWebSocket } from './useWebSocket';
import {
  WSMessageType,
  type ServerMessage,
  type AITParamDataItem,
  type AITMessageData,
} from '../types';
import { useTelemetryStore } from '../store';
import { getWebSocketUrl, WS_AIT_INFO_PATH } from '../utils';

/**
 * AIT 多星遥测 WebSocket Hook
 *
 * 支持多包并发订阅，WS 数据写入 zustand store 的 dataMap 和 MSGMap。
 *
 * 订阅消息格式: { type: 2(实时)/21(延时), params: "pkgId1,pkgId2,..." }
 * 接收消息格式: { type: 4, data: { packageId, satelliteTime, paramDataList: [{paramId, rawValue, paramValue}] } }
 */
export function useAITWebSocket(subscribedPkgIds: string[] = []) {
  const updateAITData = useTelemetryStore((s) => s.updateAITData);
  const clearRealtimeMaps = useTelemetryStore((s) => s.clearRealtimeMaps);
  const telemetryType = useTelemetryStore((s) => s.telemetryType);

  // === RAF 节流缓冲：累积 WS 消息，每帧刷新一次 ===
  const bufferRef = useRef<{
    dataMapUpdates: Record<string, AITParamDataItem>;
    msgUpdates: Record<string, AITMessageData>;
  }>({ dataMapUpdates: {}, msgUpdates: {} });
  const rafIdRef = useRef<number | null>(null);

  const flushBuffer = useCallback(() => {
    const buf = bufferRef.current;
    if (Object.keys(buf.dataMapUpdates).length > 0 || Object.keys(buf.msgUpdates).length > 0) {
      updateAITData(buf.dataMapUpdates, buf.msgUpdates);
      bufferRef.current = { dataMapUpdates: {}, msgUpdates: {} };
    }
    rafIdRef.current = null;
  }, [updateAITData]);

  const scheduleFlush = useCallback(() => {
    if (rafIdRef.current === null) {
      rafIdRef.current = requestAnimationFrame(flushBuffer);
    }
  }, [flushBuffer]);

  // 处理 WS 消息：写入 buffer，由 RAF 统一刷新
  const handleMessage = useCallback(
    (msg: ServerMessage) => {
      if (
        msg.type === WSMessageType.PackageData ||
        msg.type === WSMessageType.TelemetryPackage ||
        msg.type === WSMessageType.DelayedPackage ||
        msg.type === WSMessageType.DelayedPkgData
      ) {
        const isRealtimeMsg =
          msg.type === WSMessageType.TelemetryPackage ||
          msg.type === WSMessageType.PackageData;
        if (isRealtimeMsg !== telemetryType) {
          return;
        }

        const raw = msg.data;
        if (!raw || typeof raw !== 'object') return;

        const d = raw as Record<string, unknown>;
        const satelliteId = String(d.satelliteId ?? '');
        const packageId = String(d.packageId ?? '');
        const satelliteTime = String(d.satelliteTime ?? '');
        const paramDataList = Array.isArray(d.paramDataList) ? d.paramDataList : [];

        if (!packageId || paramDataList.length === 0) return;

        const pkgCode = packageId.startsWith(`${satelliteId}_`)
          ? packageId.slice(satelliteId.length + 1)
          : packageId;

        // 写入 buffer（同帧内同一 key 自动去重，只保留最新值）
        const buf = bufferRef.current;
        for (const item of paramDataList) {
          if (item?.paramId) {
            buf.dataMapUpdates[`${satelliteId}_${pkgCode}_${item.paramId}`] = {
              paramValue: String(item.paramValue ?? '-'),
              rawValue: String(item.rawValue ?? ''),
            };
          }
        }

        buf.msgUpdates[packageId] = {
          satelliteId,
          packageId,
          satelliteTime,
          paramDataList: paramDataList.map((item: Record<string, unknown>) => ({
            paramId: String(item.paramId ?? ''),
            rawValue: String(item.rawValue ?? ''),
            paramValue: String(item.paramValue ?? ''),
            error: Boolean(item.error),
          })),
        };

        scheduleFlush();
      }
    },
    [telemetryType, scheduleFlush],
  );

  const { send } = useWebSocket({
    url: getWebSocketUrl(WS_AIT_INFO_PATH),
    onMessage: handleMessage,
    onOpen: () => {
      // 连接建立后发送订阅
      subscribe(subscribedPkgIds);
    },
  });

  // 使用 ref 保持最新的 send 和 subscribe
  const sendRef = useRef(send);
  sendRef.current = send;

  // 发送订阅消息
  const subscribe = useCallback(
    (pkgIds: string[]) => {
      if (pkgIds.length === 0) {
        console.log('[AIT-WS] subscribe: pkgIds 为空，跳过');
        return;
      }

      const msgType = telemetryType
        ? WSMessageType.TelemetryPackage  // type=2 实时
        : WSMessageType.DelayedPackage;    // type=21 延时

      console.log('[AIT-WS] 发送订阅', { msgType, pkgIds, telemetryType });
      sendRef.current({
        type: msgType,
        params: pkgIds.join(','),
      });
    },
    [telemetryType],
  );

  // 订阅包列表变化 → 重新订阅
  const pkgIdsKey = JSON.stringify(subscribedPkgIds);
  useEffect(() => {
    if (subscribedPkgIds.length > 0) {
      subscribe(subscribedPkgIds);
    }
  }, [pkgIdsKey, subscribe]); // eslint-disable-line react-hooks/exhaustive-deps

  // 遥测类型切换 → 清空数据 + 清空 buffer + 重新订阅
  const prevTelemetryTypeRef = useRef(telemetryType);
  useEffect(() => {
    if (prevTelemetryTypeRef.current !== telemetryType) {
      prevTelemetryTypeRef.current = telemetryType;
      // 清空缓冲和 store
      bufferRef.current = { dataMapUpdates: {}, msgUpdates: {} };
      if (rafIdRef.current !== null) {
        cancelAnimationFrame(rafIdRef.current);
        rafIdRef.current = null;
      }
      clearRealtimeMaps();
      if (subscribedPkgIds.length > 0) {
        subscribe(subscribedPkgIds);
      }
    }
  }, [telemetryType, clearRealtimeMaps, subscribedPkgIds, subscribe]);

  // 组件卸载时清理 RAF
  useEffect(() => {
    return () => {
      if (rafIdRef.current !== null) {
        cancelAnimationFrame(rafIdRef.current);
      }
    };
  }, []);

  return { send, subscribe };
}

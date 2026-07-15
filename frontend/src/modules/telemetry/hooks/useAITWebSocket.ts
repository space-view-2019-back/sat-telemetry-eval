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
  const updateDataMap = useTelemetryStore((s) => s.updateDataMap);
  const updateMSGMap = useTelemetryStore((s) => s.updateMSGMap);
  const clearRealtimeMaps = useTelemetryStore((s) => s.clearRealtimeMaps);
  const telemetryType = useTelemetryStore((s) => s.telemetryType);

  // 处理 WS 消息
  const handleMessage = useCallback(
    (msg: ServerMessage) => {
      // type=2 (TelemetryPackage) / type=21 (DelayedPackage): 均携带相同格式的参数数据
      // type=4 (PackageData) / type=41 (DelayedPkgData): 原始包数据，格式相同
      if (
        msg.type === WSMessageType.PackageData ||
        msg.type === WSMessageType.TelemetryPackage ||
        msg.type === WSMessageType.DelayedPackage ||
        msg.type === WSMessageType.DelayedPkgData
      ) {
        // 过滤与当前遥测模式不匹配的消息（后端未清除旧订阅时会继续推送）
        const isRealtimeMsg =
          msg.type === WSMessageType.TelemetryPackage ||
          msg.type === WSMessageType.PackageData;
        console.log('[AIT-WS] 收到消息', { type: msg.type, telemetryType, isRealtimeMsg });
        if (isRealtimeMsg !== telemetryType) {
          console.log('[AIT-WS] ⏭️ 过滤掉不匹配的消息', { isRealtimeMsg, telemetryType });
          return;
        }

        const raw = msg.data;
        if (!raw || typeof raw !== 'object') return;

        const d = raw as Record<string, unknown>;
        const satelliteId = String(d.satelliteId ?? '');
        const packageId = String(d.packageId ?? '');
        const satelliteTime = String(d.satelliteTime ?? '');
        const paramDataList = Array.isArray(d.paramDataList) ? d.paramDataList : [];

        // 防护：跳过无效消息（如 TM_PACKAGE 原始广播，缺少 packageId / paramDataList）
        if (!packageId || paramDataList.length === 0) return;

        // 构建 dataMap 更新
        // packageId 格式为 "satelliteId_pkgCode"，提取纯 pkgCode
        // dataMap key 格式: satelliteId_pkgCode_paramId（卫星ID_包代号_参数ID）
        const pkgCode = packageId.startsWith(`${satelliteId}_`)
          ? packageId.slice(satelliteId.length + 1)
          : packageId;

        const updates: Record<string, AITParamDataItem> = {};
        for (const item of paramDataList) {
          if (item?.paramId) {
            updates[`${satelliteId}_${pkgCode}_${item.paramId}`] = {
              paramValue: String(item.paramValue ?? '-'),
              rawValue: String(item.rawValue ?? ''),
            };
          }
        }

        // 批量更新 store
        if (Object.keys(updates).length > 0) {
          updateDataMap(updates);
        }

        // 更新 MSGMap
        updateMSGMap(packageId, {
          satelliteId,
          packageId,
          satelliteTime,
          paramDataList: paramDataList.map((item: Record<string, unknown>) => ({
            paramId: String(item.paramId ?? ''),
            rawValue: String(item.rawValue ?? ''),
            paramValue: String(item.paramValue ?? ''),
            error: Boolean(item.error),
          })),
        });
      }
    },
    [updateDataMap, updateMSGMap, telemetryType],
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

  // 遥测类型切换 → 清空数据 + 重新订阅
  const prevTelemetryTypeRef = useRef(telemetryType);
  useEffect(() => {
    if (prevTelemetryTypeRef.current !== telemetryType) {
      console.log('[AIT-WS] 遥测类型切换', { from: prevTelemetryTypeRef.current, to: telemetryType, subscribedPkgIds });
      prevTelemetryTypeRef.current = telemetryType;
      clearRealtimeMaps();
      // 重新订阅（使用新的 type）
      if (subscribedPkgIds.length > 0) {
        subscribe(subscribedPkgIds);
      }
    }
  }, [telemetryType, clearRealtimeMaps, subscribedPkgIds, subscribe]);

  return { send, subscribe };
}

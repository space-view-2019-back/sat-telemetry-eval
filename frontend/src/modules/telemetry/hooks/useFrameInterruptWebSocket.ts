// frontend/src/modules/telemetry/hooks/useFrameInterruptWebSocket.ts
import { useCallback, useEffect, useRef } from 'react';
import { useWebSocket } from './useWebSocket';
import { WSMessageType, type ServerMessage, type FrameInterruptData } from '../types';
import { useTelemetryStore } from '../store';
import { getWebSocketUrl, WS_AIT_INFO_PATH } from '../utils';

/**
 * 帧中断报警 WebSocket Hook
 * 独立连接，订阅 type=6（FrameJumpAlert）消息
 *
 * @param satelliteIds 当前选中的卫星 ID 列表，用于后端按卫星过滤广播
 */
export function useFrameInterruptWebSocket(satelliteIds: string[] = []) {
  const addFrameInterruptAlarmData = useTelemetryStore((s) => s.addFrameInterruptAlarmData);

  const handleMessage = useCallback(
    (msg: ServerMessage) => {
      if (msg.type === WSMessageType.FrameJumpAlert) {
        const data = msg.data as FrameInterruptData;
        if (data?.starCode) {
          addFrameInterruptAlarmData(data);
        }
      }
    },
    [addFrameInterruptAlarmData],
  );

  const { send } = useWebSocket({
    url: getWebSocketUrl(WS_AIT_INFO_PATH),
    onMessage: handleMessage,
    onOpen: () => {
      subscribe(satelliteIds);
    },
  });

  // 使用 ref 保持最新的 send，避免 onOpen 中 stale closure
  const sendRef = useRef(send);
  sendRef.current = send;

  const subscribe = useCallback(
    (satIds: string[]) => {
      // 帧中断报警支持无卫星ID订阅（广播所有），但有卫星ID时精确过滤
      const params = satIds.length > 0 ? satIds.join(',') : undefined;
      sendRef.current({
        type: WSMessageType.FrameJumpAlert,
        ...(params ? { params } : {}),
      });
    },
    [],
  );

  // 卫星选择变化时重新订阅
  const satKey = JSON.stringify(satelliteIds);
  useEffect(() => {
    subscribe(satelliteIds);
  }, [satKey, subscribe]); // eslint-disable-line react-hooks/exhaustive-deps

  return { send };
}

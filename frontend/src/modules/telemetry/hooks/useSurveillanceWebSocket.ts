// frontend/src/modules/telemetry/hooks/useSurveillanceWebSocket.ts
import { useCallback, useEffect, useRef } from 'react';
import { useWebSocket } from './useWebSocket';
import { WSMessageType, type ServerMessage, type InstructionData } from '../types';
import { useTelemetryStore } from '../store';
import { getWebSocketUrl, WS_AIT_INFO_PATH } from '../utils';

/**
 * 监视信息 WebSocket Hook
 * 独立连接，订阅 type=1（Instruction）消息
 *
 * @param satelliteIds 当前选中的卫星 ID 列表，用于后端按卫星过滤广播
 */
export function useSurveillanceWebSocket(satelliteIds: string[] = []) {
  const addSurveillanceData = useTelemetryStore((s) => s.addSurveillanceData);

  const handleMessage = useCallback(
    (msg: ServerMessage) => {
      if (msg.type === WSMessageType.Instruction) {
        const data = msg.data as InstructionData;
        if (data?.waterId) {
          addSurveillanceData(data);
        }
      }
    },
    [addSurveillanceData],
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
      if (satIds.length === 0) return;
      sendRef.current({
        type: WSMessageType.Instruction,
        params: satIds.join(','),
      });
    },
    [],
  );

  // 卫星选择变化时重新订阅
  const satKey = JSON.stringify(satelliteIds);
  useEffect(() => {
    if (satelliteIds.length > 0) {
      subscribe(satelliteIds);
    }
  }, [satKey, subscribe]); // eslint-disable-line react-hooks/exhaustive-deps

  return { send };
}

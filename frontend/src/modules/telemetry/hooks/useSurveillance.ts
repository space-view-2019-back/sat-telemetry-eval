import { useCallback, useEffect, useRef } from 'react';
import { useWebSocket } from './useWebSocket';
import { useTelemetryStore } from '../store';
import { WSMessageType, type ServerMessage, type InstructionData } from '../types';
import { getWebSocketUrl, WS_AIT_INFO_PATH } from '../utils';

export function useSurveillance(satelliteIds: string[]) {
  const addSurveillanceData = useTelemetryStore((s) => s.addSurveillanceData);

  const handleMessage = useCallback(
    (msg: ServerMessage) => {
      if (msg.type === WSMessageType.Instruction) {
        addSurveillanceData(msg.data as InstructionData);
      }
    },
    [addSurveillanceData],
  );

  const { send } = useWebSocket({
    url: getWebSocketUrl(WS_AIT_INFO_PATH),
    onMessage: handleMessage,
    onOpen: () => {
      if (satelliteIds.length > 0) {
        // 后端期望逗号分隔的卫星ID字符串
        send({
          type: WSMessageType.Instruction,
          params: satelliteIds.join(','),
        });
      }
    },
  });

  // 卫星选择变化时重新订阅
  const sendRef = useRef(send);
  sendRef.current = send;
  const satKey = JSON.stringify(satelliteIds);
  useEffect(() => {
    if (satelliteIds.length > 0) {
      sendRef.current({ type: WSMessageType.Instruction, params: satelliteIds.join(',') });
    }
  }, [satKey]);

  return { send };
}

import { useCallback } from 'react';
import { useWebSocket } from './useWebSocket';
import { useTelemetryStore } from '../store';
import { WSMessageType, type ServerMessage, type FrameInterruptData } from '../types';
import { getWebSocketUrl, WS_AIT_INFO_PATH } from '../utils';

export function useFrameInterruptAlarm() {
  const addFrameInterruptAlarmData = useTelemetryStore((s) => s.addFrameInterruptAlarmData);

  const handleMessage = useCallback(
    (msg: ServerMessage) => {
      if (msg.type === WSMessageType.FrameJumpAlert) {
        addFrameInterruptAlarmData(msg.data as FrameInterruptData);
      }
    },
    [addFrameInterruptAlarmData],
  );

  const { send } = useWebSocket({
    url: getWebSocketUrl(WS_AIT_INFO_PATH),
    onMessage: handleMessage,
    onOpen: () => {
      send({ type: WSMessageType.Frame });
    },
  });

  return { send };
}

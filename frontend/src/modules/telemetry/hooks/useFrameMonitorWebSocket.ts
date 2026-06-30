import { useCallback, useEffect, useRef, useState } from 'react';
import { useWebSocket } from './useWebSocket';
import { WSMessageType, type ServerMessage, type FrameData } from '../types';
import { getWebSocketUrl, WS_AIT_INFO_PATH } from '../utils';

export function useFrameMonitorWebSocket(satelliteIds: string[]) {
  const [frameData, setFrameData] = useState<FrameData[]>([]);
  const [gatherTime, setGatherTime] = useState<string>('');

  const handleMessage = useCallback(
    (msg: ServerMessage) => {

      console.log('Received WebSocket message:', msg);
      if (msg.type === WSMessageType.Frame) {
        const payload = msg.data as FrameData;
        // 更新采集时间
        if (payload.gatherTime) {
          setGatherTime(payload.gatherTime);
        }
        setFrameData((prev) => {
          const next = [payload, ...prev];
          return next.slice(0, 2000);
        });
      }
    },
    [],
  );

  const { send } = useWebSocket({
    url: getWebSocketUrl(WS_AIT_INFO_PATH),
    onMessage: handleMessage,
    onOpen: () => {
      if (satelliteIds.length > 0) {
        const params = satelliteIds.join(',');
        send({ type: WSMessageType.Frame, params });
      }
    },
  });

  // 卫星选择变化时重新订阅
  const sendRef = useRef(send);
  sendRef.current = send;
  const satKey = JSON.stringify(satelliteIds);
  useEffect(() => {
    if (satelliteIds.length > 0) {
      sendRef.current({ type: WSMessageType.Frame, params: satelliteIds.join(',') });
    }
  }, [satKey]);

  const clearData = useCallback(() => {
    setFrameData([]);
    setGatherTime('');
  }, []);

  return { frameData, gatherTime, clearData, send };
}

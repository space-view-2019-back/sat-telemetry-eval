import { useCallback, useEffect, useRef, useState } from 'react';
import { useWebSocket } from './useWebSocket';
import { WSMessageType, type ServerMessage, type SubpackageData } from '../types';
import { getWebSocketUrl, WS_AIT_INFO_PATH } from '../utils';

export function useSubpackageWebSocket(satelliteIds: string[]) {
  const [subpackageData, setSubpackageData] = useState<Record<string, SubpackageData>>({});

  const handleMessage = useCallback(
    (msg: ServerMessage) => {
      if (msg.type === WSMessageType.TelemetryPackage || msg.type === WSMessageType.PackageData) {
        const data = msg.data as SubpackageData;
        const key = data.packageId || data.packageCode;
        setSubpackageData((prev) => ({
          ...prev,
          [key]: data,
        }));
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
        send({ type: WSMessageType.TelemetryPackage, params });
        send({ type: WSMessageType.PackageData, params });
      }
    },
  });

  // 卫星选择变化时重新订阅
  const sendRef = useRef(send);
  sendRef.current = send;
  const satKey = JSON.stringify(satelliteIds);
  useEffect(() => {
    if (satelliteIds.length > 0) {
      const params = satelliteIds.join(',');
      sendRef.current({ type: WSMessageType.TelemetryPackage, params });
      sendRef.current({ type: WSMessageType.PackageData, params });
    }
  }, [satKey]);

  const clearData = useCallback(() => setSubpackageData({}), []);

  return { subpackageData, clearData, send };
}

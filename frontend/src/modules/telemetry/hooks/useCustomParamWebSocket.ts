import { useCallback, useRef } from 'react';
import { useWebSocket } from './useWebSocket';
import { WSMessageType, type ServerMessage, type CustomParamRow } from '../types';
import { getWebSocketUrl, WS_AIT_INFO_PATH } from '../utils';

export interface CustomParamUpdate {
  paramId: string;
  rawValue: string;
  paramValue: string;
  satelliteTime?: string;
  error?: boolean;
}

export function useCustomParamWebSocket(onCustomParamData?: (update: CustomParamUpdate) => void) {
  const subscribedParamsRef = useRef<string[]>([]);
  const onCustomParamDataRef = useRef(onCustomParamData);
  onCustomParamDataRef.current = onCustomParamData;

  const handleMessage = useCallback(
    (msg: ServerMessage) => {
      if (msg.type === WSMessageType.CustomParam && onCustomParamDataRef.current) {
        onCustomParamDataRef.current(msg.data as CustomParamUpdate);
      }
    },
    [],
  );

  const { send } = useWebSocket({
    url: getWebSocketUrl(WS_AIT_INFO_PATH),
    onMessage: handleMessage,
  });

  const subscribeParams = useCallback(
    (paramIds: string[]) => {
      // 先取消旧的订阅（发送空列表）
      if (subscribedParamsRef.current.length > 0) {
        send({ type: WSMessageType.CustomParam, params: subscribedParamsRef.current.join(',') });
      }
      subscribedParamsRef.current = paramIds;
      if (paramIds.length > 0) {
        send({ type: WSMessageType.CustomParam, params: paramIds.join(',') });
      }
    },
    [send],
  );

  return { subscribeParams, send };
}

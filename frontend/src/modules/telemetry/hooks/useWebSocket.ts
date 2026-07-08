import { useEffect, useRef, useCallback } from "react";
import {
  WSMessageType,
  type ClientMessage,
  type ServerMessage,
} from "../types";

interface UseWebSocketOptions {
  url: string;
  onMessage?: (msg: ServerMessage) => void;
  onOpen?: () => void;
  onClose?: () => void;
  onError?: (err: Event) => void;
  autoReconnect?: boolean;
  reconnectInterval?: number;
}

export function useWebSocket(options: UseWebSocketOptions) {
  const {
    url,
    onMessage,
    onOpen,
    onClose,
    onError,
    autoReconnect = true,
    reconnectInterval = 3000,
  } = options;

  const wsRef = useRef<WebSocket | null>(null);
  const reconnectTimerRef = useRef<ReturnType<typeof setTimeout>>();

  // 使用 ref 存储回调，避免回调变化触发重连
  const onMessageRef = useRef(onMessage);
  const onOpenRef = useRef(onOpen);
  const onCloseRef = useRef(onClose);
  const onErrorRef = useRef(onError);

  useEffect(() => {
    onMessageRef.current = onMessage;
  }, [onMessage]);
  useEffect(() => {
    onOpenRef.current = onOpen;
  }, [onOpen]);
  useEffect(() => {
    onCloseRef.current = onClose;
  }, [onClose]);
  useEffect(() => {
    onErrorRef.current = onError;
  }, [onError]);

  // send 必须在 connect 之前定义，因为 onopen 中调用了 send
  const send = useCallback((msg: ClientMessage) => {
    if (wsRef.current?.readyState === WebSocket.OPEN) {
      wsRef.current.send(JSON.stringify(msg));
    }
  }, []);

  // connect 仅依赖 url 和 autoReconnect/reconnectInterval
  const connect = useCallback(() => {
    const ws = new WebSocket(url);
    wsRef.current = ws;

    ws.onopen = () => {
      console.log("[WebSocket] 连接已建立");
      onOpenRef.current?.();
      send({ type: WSMessageType.Heartbeat });
    };

    ws.onmessage = (event) => {
      try {
        const msg: ServerMessage = JSON.parse(event.data);
        if (msg.type === WSMessageType.Heartbeat) return;
        onMessageRef.current?.(msg);
      } catch (e) {
        console.error("[WebSocket] 消息解析失败:", e);
      }
    };

    ws.onclose = () => {
      console.log("[WebSocket] 连接已关闭");
      onCloseRef.current?.();
      if (autoReconnect) {
        reconnectTimerRef.current = setTimeout(connect, reconnectInterval);
      }
    };

    ws.onerror = (err) => {
      console.error("[WebSocket] 错误:", err);
      onErrorRef.current?.(err);
    };
  }, [url, autoReconnect, reconnectInterval, send]);

  const disconnect = useCallback(() => {
    if (reconnectTimerRef.current) {
      clearTimeout(reconnectTimerRef.current);
    }
    wsRef.current?.close();
  }, []);

  useEffect(() => {
    connect();
    return () => disconnect();
  }, [connect, disconnect]);

  return { send, disconnect, ws: wsRef };
}

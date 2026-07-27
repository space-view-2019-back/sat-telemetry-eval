import { useCallback, useEffect, useRef, useState } from "react";
import { useWebSocket } from "./useWebSocket";
import {
  WSMessageType,
  type ServerMessage,
  type FrameMessage,
  type ChartFrameData,
  type FrameRow,
} from "../types";
import {
  getWebSocketUrl,
  WS_AIT_INFO_PATH,
  splitFrameRowsByLength,
} from "../utils";

// 累积的帧历史上限（仅供图表展示历史，表格只展示每颗卫星最新一帧）
const MAX_FRAME_HISTORY = 2000;

// 表格行更新节流间隔（ms），高频数据下避免每帧都触发行切分和 setState
const TABLE_THROTTLE_MS = 100;

export function useFrameMonitorWebSocket(
  satelliteIds: string[],
  rowLength: number,
) {
  // 每颗卫星最新一帧按行长度切分后的表格行（参考 table.ts：收到消息即切分为表格行）
  const [frameRowsMap, setFrameRowsMap] = useState<Record<string, FrameRow[]>>(
    {},
  );
  // 帧历史（供图表按帧长画柱状图，仅存轻量数据避免内存膨胀）
  const [frames, setFrames] = useState<ChartFrameData[]>([]);

  // 行长度用 ref 持有，保证消息回调里始终读到最新值且不触发重订阅
  const rowLengthRef = useRef(rowLength);
  rowLengthRef.current = rowLength;

  // 当前订阅的卫星 ID 集合（ref 保证回调闭包中始终读到最新值）
  const subscribedIdsRef = useRef<Set<string>>(new Set(satelliteIds));
  subscribedIdsRef.current = new Set(satelliteIds);

  // ── 表格更新节流：缓冲最新消息，定时只取每颗卫星最新一帧切分行 ──
  const pendingFramesRef = useRef<FrameMessage[]>([]);
  const throttleTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  const flushTableRows = useCallback(() => {
    throttleTimerRef.current = null;
    const pending = pendingFramesRef.current;
    if (pending.length === 0) return;
    pendingFramesRef.current = [];

    // 按卫星分组，只取每组最新一帧（表格只展示最新帧）
    const latestBySatellite = new Map<string, FrameMessage>();
    for (const frame of pending) {
      latestBySatellite.set(frame.satelliteId, frame);
    }

    setFrameRowsMap((prev) => {
      const next = { ...prev };
      for (const [satId, msg] of latestBySatellite) {
        next[satId] = splitFrameRowsByLength(msg, rowLengthRef.current);
      }
      return next;
    });
  }, []);

  // 组件卸载或卫星切换时，冲刷残留缓冲
  useEffect(() => {
    return () => {
      flushTableRows();
    };
  }, [flushTableRows]);

  const handleMessage = useCallback((msg: ServerMessage) => {
    if (msg.type !== WSMessageType.Frame) return;

    const message = msg.data as FrameMessage;
    if (!message || !Array.isArray(message.tmFrameData)) return;

    const satelliteId = message.satelliteId ?? "";
    if (!satelliteId) return;

    // 过滤非当前订阅卫星的帧（切换/清空卫星时，服务端可能仍在推送旧卫星数据）
    if (!subscribedIdsRef.current.has(satelliteId)) return;

    // 图表数据：直接更新（轻量对象，无需节流）
    setFrames((prev) => {
      const result = new Array(Math.min(prev.length + 1, MAX_FRAME_HISTORY));
      result[0] = {
        byteLength: message.tmFrameData!.length,
        frameIdx: message.frameIdx,
        gatherTime: message.gatherTime,
        satelliteId,
      };
      for (let i = 1; i < result.length; i++) {
        result[i] = prev[i - 1];
      }
      return result;
    });

    // 表格数据：缓冲后节流更新，避免高频行切分
    pendingFramesRef.current.push(message);
    if (throttleTimerRef.current === null) {
      throttleTimerRef.current = setTimeout(flushTableRows, TABLE_THROTTLE_MS);
    }
  }, [flushTableRows]);

  const { send } = useWebSocket({
    url: getWebSocketUrl(WS_AIT_INFO_PATH),
    onMessage: handleMessage,
    onOpen: () => {
      if (satelliteIds.length > 0) {
        const params = satelliteIds.join(",");
        send({ type: WSMessageType.Frame, params });
      }
    },
  });

  // 卫星选择变化时重新订阅，并清空待处理帧缓冲
  const sendRef = useRef(send);
  sendRef.current = send;
  const satKey = JSON.stringify(satelliteIds);
  useEffect(() => {
    // 清空节流缓冲中旧卫星的待处理帧，避免 flushTableRows 写入过期数据
    pendingFramesRef.current = [];
    if (throttleTimerRef.current !== null) {
      clearTimeout(throttleTimerRef.current);
      throttleTimerRef.current = null;
    }

    if (satelliteIds.length > 0) {
      sendRef.current({
        type: WSMessageType.Frame,
        params: satelliteIds.join(","),
      });
    }
  }, [satKey]);

  const clearData = useCallback(() => {
    setFrameRowsMap({});
    setFrames([]);
  }, []);

  return { frameRowsMap, frames, clearData, send };
}

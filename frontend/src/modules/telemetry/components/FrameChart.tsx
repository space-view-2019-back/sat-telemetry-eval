import React, { useEffect, useMemo, useRef, useState } from 'react';
import { InputNumber } from 'antd';
import ReactECharts from 'echarts-for-react';
import type { ChartFrameData } from '../types';
import styles from '../pages/FrameMonitorPage.module.css';

interface FrameChartProps {
  data: ChartFrameData[];
  maxPoints?: number;
  onChartLengthChange?: (val: number) => void;
}

// 帧字节长度（ChartFrameData 已预计算 byteLength）
const frameByteLength = (d: ChartFrameData): number => d.byteLength;

const CHART_LENGTH_KEY = 'ait-telemetry-frame-monitor-chart-length';

const FrameChart: React.FC<FrameChartProps> = ({
  data,
  maxPoints,
  onChartLengthChange,
}) => {
  const chartWrapperRef = useRef<HTMLDivElement>(null);
  const [chartHeight, setChartHeight] = useState(200);
  const [chartWidth, setChartWidth] = useState(400);
  const latestFrameRef = useRef<ChartFrameData | null>(null);

  // 监听图表容器尺寸变化
  useEffect(() => {
    const el = chartWrapperRef.current;
    if (!el) return;

    const updateSize = () => {
      setChartHeight(Math.max(60, el.clientHeight));
      setChartWidth(Math.max(200, el.clientWidth));
    };

    updateSize();

    const observer = new ResizeObserver(updateSize);
    observer.observe(el);
    return () => observer.disconnect();
  }, []);

  const effectiveMaxPoints = useMemo(() => {
    if (maxPoints) return maxPoints;
    const stored = localStorage.getItem(CHART_LENGTH_KEY);
    const parsed = stored ? parseInt(stored, 10) : 0;
    return parsed > 0 ? parsed : 100;
  }, [maxPoints]);

  // 记录最新进入的帧，用于控制最新柱子的显示动画。
  if (data.length === 0) {
    latestFrameRef.current = null;
  } else if (latestFrameRef.current !== data[0]) {
    latestFrameRef.current = data[0];
  }

  const option = useMemo(() => {
    // 始终显示 effectiveMaxPoints 个刻度位置，不足的用空数据填充
    const rawData = [...data].slice(0, effectiveMaxPoints).reverse();
    const paddingCount = Math.max(0, effectiveMaxPoints - rawData.length);

    // 空数据填充在右侧（未来的刻度位置），新数据从左到右依次填补
    const paddedData: (ChartFrameData | null)[] = [
      ...rawData,
      ...new Array(paddingCount).fill(null),
    ];

    const isError = (d: ChartFrameData | null, idx: number): boolean => {
      if (d === null) return false;
      if (idx === 0) return false;
      const prev = paddedData[idx - 1];
      if (prev === null) return false;
      const prevLen = frameByteLength(prev);
      return Math.abs(frameByteLength(d) - prevLen) > prevLen * 0.5;
    };

    const xLabels = Array.from({ length: effectiveMaxPoints }, (_, i) => String(i + 1));
    const latestDataIndex = rawData.length > 0 ? rawData.length - 1 : -1;
    const seriesData = paddedData.map((d, i) => ({
      value: d ? frameByteLength(d) : null,
      itemStyle: {
        color: isError(d, i) ? '#F56C6C' : '#1677ff',
        opacity: i === latestDataIndex ? 0 : 1,
      },
    }));
    const incomingSeriesData = paddedData.map((d, i) => ({
      value: i === latestDataIndex && d ? frameByteLength(d) : null,
      itemStyle: {
        color: isError(d, i) ? '#F56C6C' : '#1677ff',
      },
    }));

    const needScroll = effectiveMaxPoints > 30;

    // 根据容器宽度和数据量动态计算柱子宽度
    const categoryCount = effectiveMaxPoints || 1;
    const gridPadding = chartWidth * 0.02;
    const availableWidth = chartWidth - gridPadding;
    const barWidth = Math.max(10, Math.min(40, (availableWidth / categoryCount) * 0.7));

    return {
      animation: true,
      tooltip: {
        trigger: 'axis' as const,
        axisPointer: { type: 'shadow' as const },
        formatter: (params: unknown) => {
          const p = (params as Array<{ dataIndex: number; value: number | null }>)[0];
          if (!p) return '';
          const idx = p.dataIndex;
          const frame = paddedData[idx];
          if (!frame) {
            return `刻度: ${idx + 1}<br/>无数据`;
          }
          return [
            `帧号: ${frame.frameIdx ?? '-'}`,
            `帧长: ${p.value} 字节`,
            `时间: ${frame.gatherTime ?? '-'}`,
            isError(frame, idx) ? '<span style="color:#F56C6C">异常帧</span>' : '',
          ]
            .filter(Boolean)
            .join('<br/>');
        },
      },
      grid: {
        left: '1%',
        right: '1%',
        bottom: needScroll ? '15%' : '3%',
        top: '10%',
        containLabel: true,
      },
      dataZoom: needScroll
        ? [
            {
              type: 'inside' as const,
              xAxisIndex: [0],
              start: 0,
              end: 100,
              zoomOnMouseWheel: true,
              moveOnMouseMove: true,
            },
            {
              type: 'slider' as const,
              show: true,
              xAxisIndex: [0],
              start: 0,
              end: 100,
              height: 24,
              bottom: 10,
            },
          ]
        : undefined,
      xAxis: {
        type: 'category' as const,
        data: xLabels,
        name: '序号',
        splitLine: { show: false },
      },
      yAxis: {
        type: 'value' as const,
        name: '帧长(字节)',
        splitNumber: 4,
        splitLine: { show: false },
      },
      series: [
        {
          id: 'frame-length-base',
          name: '帧长',
          type: 'bar',
          data: seriesData,
          barWidth,
          barMinWidth: 10,
          barMaxWidth: 40,
          barCategoryGap: '30%',
          animation: false,
          animationDurationUpdate: 0,
        },
        {
          id: 'frame-length-incoming',
          name: '最新帧',
          type: 'bar',
          data: incomingSeriesData,
          barWidth,
          barMinWidth: 10,
          barMaxWidth: 40,
          barCategoryGap: '30%',
          barGap: '-100%',
          z: 3,
          silent: true,
          // 使用固定 series ID + 更新动画，避免反复销毁重建 series 导致内存泄漏。
          animationDuration: 400,
          animationEasing: 'cubicOut',
          animationDurationUpdate: 400,
        },
      ],
    };
  }, [data, effectiveMaxPoints, chartWidth]);

  return (
    <div className={styles.frameChartContainer}>
      {/* 图表头部 */}
      <div className={styles.chartHeader}>
        <span className={styles.chartTitle}>遥测帧计数柱状图</span>
        <div className={styles.chartHeaderActions}>
          <span className={styles.actionLabel}>图表长度</span>
          <InputNumber
            value={effectiveMaxPoints}
            onChange={(v) => {
              if (v && onChartLengthChange) {
                onChartLengthChange(v);
                localStorage.setItem(CHART_LENGTH_KEY, String(v));
              }
            }}
            min={10}
            max={1000}
            size="small"
            placeholder="请输入"
            style={{ width: 120 }}
          />
        </div>
      </div>

      {/* 图表主体 */}
      <div ref={chartWrapperRef} className={styles.chartWrapper}>
        {data.length === 0 ? (
          <div
            style={{
              height: '100%',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              color: '#999',
              fontSize: 12,
            }}
          >
            暂无帧数据
          </div>
        ) : (
          <ReactECharts
            option={option}
            notMerge={false}
            style={{ height: chartHeight, width: '100%' }}
            opts={{ renderer: 'canvas' }}
          />
        )}
      </div>
    </div>
  );
};

export default FrameChart;

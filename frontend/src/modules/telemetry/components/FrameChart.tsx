import { useEffect, useMemo, useRef, useState } from 'react';
import { InputNumber } from 'antd';
import ReactECharts from 'echarts-for-react';
import type { FrameData } from '../types';
import styles from '../pages/FrameMonitorPage.module.css';

interface FrameChartProps {
  data: FrameData[];
  maxPoints?: number;
  onChartLengthChange?: (val: number) => void;
}

const CHART_LENGTH_KEY = 'ait-telemetry-frame-monitor-chart-length';

const FrameChart: React.FC<FrameChartProps> = ({
  data,
  maxPoints,
  onChartLengthChange,
}) => {
  const chartWrapperRef = useRef<HTMLDivElement>(null);
  const [chartHeight, setChartHeight] = useState(200);

  // 监听图表容器尺寸变化
  useEffect(() => {
    const el = chartWrapperRef.current;
    if (!el) return;

    const updateHeight = () => {
      setChartHeight(Math.max(60, el.clientHeight));
    };

    updateHeight();

    const observer = new ResizeObserver(updateHeight);
    observer.observe(el);
    return () => observer.disconnect();
  }, []);
  const effectiveMaxPoints = useMemo(() => {
    if (maxPoints) return maxPoints;
    const stored = localStorage.getItem(CHART_LENGTH_KEY);
    const parsed = stored ? parseInt(stored, 10) : 0;
    return parsed > 0 ? parsed : 100;
  }, [maxPoints]);

  const option = useMemo(() => {
    const visibleData = data.slice(-effectiveMaxPoints);

    const isError = (d: FrameData, idx: number): boolean => {
      if (idx === 0) return false;
      const prevLen = visibleData[idx - 1].frameLength;
      return Math.abs(d.frameLength - prevLen) > prevLen * 0.5;
    };

    const xLabels = visibleData.map((d, i) => String(i + 1));
    const seriesData = visibleData.map((d, i) => ({
      value: d.frameLength,
      itemStyle: {
        color: isError(d, i) ? '#F56C6C' : '#1677ff',
      },
    }));

    const needScroll = visibleData.length > 30;

    return {
      tooltip: {
        trigger: 'axis' as const,
        axisPointer: { type: 'shadow' as const },
        formatter: (params: unknown) => {
          const p = (params as Array<{ dataIndex: number; value: number }>)[0];
          if (!p) return '';
          const idx = p.dataIndex;
          const frame = visibleData[idx];
          return [
            `帧号: ${frame?.frameNum ?? '-'}`,
            `帧长: ${p.value} 字节`,
            `时间: ${frame?.frameTime ?? '-'}`,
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
      },
      yAxis: {
        type: 'value' as const,
        name: '帧长(字节)',
        splitNumber: 4,
      },
      series: [
        {
          name: '帧长',
          type: 'bar',
          data: seriesData,
          barWidth: 7,
          barMinWidth: 7,
          barCategoryGap: '50%',
        },
      ],
    };
  }, [data, effectiveMaxPoints]);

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
            style={{ height: chartHeight, width: '100%' }}
            opts={{ renderer: 'canvas' }}
          />
        )}
      </div>
    </div>
  );
};

export default FrameChart;

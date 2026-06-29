import { useMemo } from 'react';
import ReactECharts from 'echarts-for-react';
import type { FrameData } from '../types';

const CHART_LENGTH_KEY = 'ait-telemetry-frame-monitor-chart-length';

interface FrameChartProps {
  data: FrameData[];
  height?: number;
  maxPoints?: number;
}

const FrameChart: React.FC<FrameChartProps> = ({ data, height = 200, maxPoints }) => {
  // 从 localStorage 读取或使用默认值
  const effectiveMaxPoints = useMemo(() => {
    if (maxPoints) return maxPoints;
    const stored = localStorage.getItem(CHART_LENGTH_KEY);
    const parsed = stored ? parseInt(stored, 10) : 0;
    return parsed > 0 ? parsed : 100;
  }, [maxPoints]);

  const option = useMemo(() => {
    // 取最新的 maxPoints 条数据
    const visibleData = data.slice(-effectiveMaxPoints);

    // 检测异常帧：帧长与前一帧差异过大视为异常
    const isError = (d: FrameData, idx: number): boolean => {
      if (idx === 0) return false;
      const prevLen = visibleData[idx - 1].frameLength;
      return Math.abs(d.frameLength - prevLen) > prevLen * 0.5;
    };

    const xLabels = visibleData.map((d, i) => String(i + 1));
    const seriesData = visibleData.map((d, i) => ({
      value: d.frameLength,
      itemStyle: {
        color: isError(d, i) ? '#F56C6C' : '#409EFF',
      },
    }));

    const needScroll = visibleData.length > 30;

    return {
      tooltip: {
        trigger: 'axis' as const,
        axisPointer: { type: 'shadow' as const },
        formatter: (params: any) => {
          if (!params || params.length === 0) return '';
          const p = params[0];
          const idx = p.dataIndex;
          const frame = visibleData[idx];
          return [
            `帧号: ${frame?.frameNum ?? '-'}`,
            `帧长: ${p.value} 字节`,
            `时间: ${frame?.frameTime ?? '-'}`,
            isError(frame, idx) ? '<span style="color:#F56C6C">异常帧</span>' : '',
          ].filter(Boolean).join('<br/>');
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

  if (data.length === 0) {
    return (
      <div style={{ height, display: 'flex', alignItems: 'center', justifyContent: 'center', color: '#999' }}>
        暂无帧数据
      </div>
    );
  }

  return (
    <ReactECharts
      option={option}
      style={{ height, width: '100%' }}
      opts={{ renderer: 'canvas' }}
    />
  );
};

export default FrameChart;

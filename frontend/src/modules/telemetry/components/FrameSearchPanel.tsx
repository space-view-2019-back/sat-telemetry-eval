import { InputNumber, Select, Space } from 'antd';
import SatelliteCascader from '@/modules/satellite/components/SatelliteCascader';
import type { ShowType } from '../types';

const CHART_LENGTH_KEY = 'ait-telemetry-frame-monitor-chart-length';

interface FrameSearchPanelProps {
  rowLength: number;
  onRowLengthChange: (val: number) => void;
  showType: ShowType;
  onShowTypeChange: (val: ShowType) => void;
  chartLength?: number;
  onChartLengthChange?: (val: number) => void;
  satelliteIds?: string[][];
  onSatelliteIdsChange?: (ids: string[][]) => void;
}

const FrameSearchPanel: React.FC<FrameSearchPanelProps> = ({
  rowLength,
  onRowLengthChange,
  showType,
  onShowTypeChange,
  chartLength,
  onChartLengthChange,
  satelliteIds,
  onSatelliteIdsChange,
}) => {
  return (
    <Space size={16} style={{ padding: '8px 0' }}>
      <SatelliteCascader value={satelliteIds} onChange={onSatelliteIdsChange} />
      <InputNumber
        value={rowLength}
        onChange={(v) => v && onRowLengthChange(v)}
        min={8}
        max={64}
        addonBefore="每行字节"
        style={{ width: 160 }}
      />
      <Select<ShowType>
        value={showType}
        onChange={onShowTypeChange}
        options={[
          { label: '工程值', value: 'paramValue' },
          { label: '源码值', value: 'rawValue' },
          { label: '工程值+源码值', value: 'paramValueAndRawValue' },
        ]}
        style={{ width: 160 }}
        placeholder="显示类型"
      />
      {onChartLengthChange && (
        <InputNumber
          value={chartLength}
          onChange={(v) => {
            if (v && onChartLengthChange) {
              onChartLengthChange(v);
              localStorage.setItem(CHART_LENGTH_KEY, String(v));
            }
          }}
          min={10}
          max={1000}
          addonBefore="图表长度"
          style={{ width: 160 }}
        />
      )}
    </Space>
  );
};

export default FrameSearchPanel;

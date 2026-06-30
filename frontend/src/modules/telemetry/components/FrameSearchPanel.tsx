import { InputNumber, Select } from 'antd';
import SatelliteCascader from '@/modules/satellite/components/SatelliteCascader';
import type { ShowType } from '../types';

interface FrameSearchPanelProps {
  rowLength: number;
  onRowLengthChange: (val: number) => void;
  showType: ShowType;
  onShowTypeChange: (val: ShowType) => void;
  satelliteIds?: string[][];
  onSatelliteIdsChange?: (ids: string[][]) => void;
}

const FrameSearchPanel: React.FC<FrameSearchPanelProps> = ({
  rowLength,
  onRowLengthChange,
  showType,
  onShowTypeChange,
  satelliteIds,
  onSatelliteIdsChange,
}) => {
  return (
    <>
      {/* 卫星选择 - 占左侧大部分空间 */}
      <div style={{ flex: 1, minWidth: 0 }}>
        <SatelliteCascader
          value={satelliteIds}
          onChange={onSatelliteIdsChange}
          style={{ width: '100%' }}
        />
      </div>

      {/* 行长度 */}
      <div style={{ width: 200, flexShrink: 0 }}>
        <InputNumber
          value={rowLength}
          onChange={(v) => v && onRowLengthChange(v)}
          min={8}
          max={64}
          addonBefore="行长度"
          style={{ width: '100%' }}
        />
      </div>

      {/* 显示类型 */}
      <div style={{ width: 180, flexShrink: 0 }}>
        <Select<ShowType>
          value={showType}
          onChange={onShowTypeChange}
          options={[
            { label: '工程值', value: 'paramValue' },
            { label: '源码值', value: 'rawValue' },
            { label: '工程值+源码值', value: 'paramValueAndRawValue' },
          ]}
          style={{ width: '100%' }}
          placeholder="显示类型"
        />
      </div>
    </>
  );
};

export default FrameSearchPanel;

import { Cascader } from 'antd';
import { useSatelliteStore } from '../store';
import { useEffect } from 'react';

interface SatelliteCascaderProps {
  value?: string[][];
  onChange?: (satelliteIds: string[][]) => void;
}

const SatelliteCascader: React.FC<SatelliteCascaderProps> = ({
  value,
  onChange,
}) => {
  const { satelliteGroups, loading, fetchSatelliteGroups } = useSatelliteStore();

  useEffect(() => {
    fetchSatelliteGroups();
  }, [fetchSatelliteGroups]);

  return (
    <Cascader<any, any>
      options={satelliteGroups}
      value={value}
      onChange={(values) => {
        if (Array.isArray(values)) {
          const stringValues = (values as unknown[][]).map((v) =>
            Array.isArray(v) ? v.map(String) : [String(v)],
          );
          onChange?.(stringValues);
        }
      }}
      multiple
      placeholder="请选择卫星"
      loading={loading}
      style={{ width: '100%' }}
      showSearch
      aria-label="卫星级联选择器"
    />
  );
};

export default SatelliteCascader;

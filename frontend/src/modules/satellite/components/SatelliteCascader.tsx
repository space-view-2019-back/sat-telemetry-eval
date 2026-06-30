import { Cascader } from "antd";
import { useSatelliteStore } from "../store";
import { useEffect } from "react";

const { SHOW_CHILD } = Cascader;
interface SatelliteCascaderProps {
  value?: string[][];
  onChange?: (satelliteIds: string[][]) => void;
  style?: React.CSSProperties;
  className?: string;
}

const SatelliteCascader: React.FC<SatelliteCascaderProps> = ({
  value,
  onChange,
  style,
  className,
  
}) => {
  const { satelliteGroups, loading, fetchSatelliteGroups } =
    useSatelliteStore();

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
      showCheckedStrategy={SHOW_CHILD}
      multiple
      placeholder="请选择卫星"
      loading={loading}
      style={{ width: "100%", ...style }}
      className={className}
      showSearch
      aria-label="卫星级联选择器"
    />
  );
};

export default SatelliteCascader;

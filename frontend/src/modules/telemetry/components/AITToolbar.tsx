import { Select, Switch } from 'antd';
import SatelliteCascader from '@/modules/satellite/components/SatelliteCascader';
import { useSatelliteStore } from '@/modules/satellite/store';
import { useTelemetryStore } from '../store';
import type { ShowType } from '../types';
import styles from '../pages/TelemetryPage.module.css';

const SHOW_TYPE_OPTIONS: Array<{ label: string; value: ShowType }> = [
  { label: '工程值', value: 'paramValue' },
  { label: '源码值', value: 'rawValue' },
  { label: '工程值 + 源码值', value: 'paramValueAndRawValue' },
];

/**
 * AIT 多星遥测顶部工具栏
 * 对齐 Vue DragSplit.vue 工具栏：卫星选择 + 遥测类型 Switch + 显示类型 Select
 */
const AITToolbar: React.FC = () => {
  const selectedSatelliteIds = useSatelliteStore((s) => s.selectedSatelliteIds);
  const setSelectedSatelliteIds = useSatelliteStore((s) => s.setSelectedSatelliteIds);

  const telemetryType = useTelemetryStore((s) => s.telemetryType);
  const setTelemetryType = useTelemetryStore((s) => s.setTelemetryType);
  const showType = useTelemetryStore((s) => s.showType);
  const setShowType = useTelemetryStore((s) => s.setShowType);

  return (
    <div className={styles.toolbar}>
      {/* 卫星选择 */}
      <div className={styles.toolbarItem} style={{ flex: 1, maxWidth: 'calc(100% - 400px)' }}>
        <div className={styles.toolbarLabel}>卫星</div>
        <div className={styles.toolbarControl} style={{ flex: 1 }}>
          <SatelliteCascader
            value={selectedSatelliteIds}
            onChange={setSelectedSatelliteIds}
            style={{ width: '100%' }}
          />
        </div>
      </div>

      {/* 遥测类型 Switch */}
      <div className={styles.toolbarItem} style={{ width: 180 }}>
        <div className={styles.toolbarLabel}>遥测类型</div>
        <div className={styles.toolbarControl} style={{ width: 100 }}>
          <Switch
            checked={telemetryType}
            onChange={setTelemetryType}
            checkedChildren="实时"
            unCheckedChildren="延时"
          />
        </div>
      </div>

      {/* 显示类型 Select */}
      <div className={styles.toolbarItem} style={{ width: 180 }}>
        <div className={styles.toolbarLabel}>显示类型</div>
        <div className={styles.toolbarControl} style={{ width: 140 }}>
          <Select<ShowType>
            value={showType}
            onChange={setShowType}
            options={SHOW_TYPE_OPTIONS}
            size="small"
            style={{ width: '100%' }}
          />
        </div>
      </div>
    </div>
  );
};

export default AITToolbar;

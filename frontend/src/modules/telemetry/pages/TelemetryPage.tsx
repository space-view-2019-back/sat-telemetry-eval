import { PageContainer } from '@ant-design/pro-components';
import { Select, Collapse, Splitter } from 'antd';
import { useLocation } from 'react-router-dom';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { useTelemetryStore } from '../store';
import { useWebSocket } from '../hooks/useWebSocket';
import { useSatelliteStore } from '@/modules/satellite/store';
import PackageList from '../components/PackageList';
import RealtimeWindow from '../components/RealtimeWindow';
import { DragSplitContainer } from '../components/DragSplit';
import type { DragSplitHandle, WindowConfig } from '../components/DragSplit';
import SurveillanceTable from '../components/SurveillanceTable';
import FrameInterruptAlarmTable from '../components/FrameInterruptAlarmTable';
import SatelliteCascader from '@/modules/satellite/components/SatelliteCascader';
import {
  WSMessageType,
  type ServerMessage,
  type InstructionData,
  type FrameInterruptData,
  type PackageData,
  type ShowType,
} from '../types';
import { getWebSocketUrl, WS_AIT_INFO_PATH } from '../utils';

const EMPTY_SAT_IDS: string[] = [];

const TelemetryPage: React.FC = () => {
  const location = useLocation();
  const satelliteIds = (location.state as Record<string, string[]>)?.satelliteIds || EMPTY_SAT_IDS;

  const showType = useTelemetryStore((s) => s.showType);
  const setShowType = useTelemetryStore((s) => s.setShowType);
  const surveillanceData = useTelemetryStore((s) => s.surveillanceData);
  const frameInterruptAlarmData = useTelemetryStore((s) => s.frameInterruptAlarmData);
  const selectedPackages = useTelemetryStore((s) => s.selectedPackages);
  const setSelectedPackages = useTelemetryStore((s) => s.setSelectedPackages);
  const addSurveillanceData = useTelemetryStore((s) => s.addSurveillanceData);
  const addFrameInterruptAlarmData = useTelemetryStore((s) => s.addFrameInterruptAlarmData);
  const updateRealtimeData = useTelemetryStore((s) => s.updateRealtimeData);
  const selectedSatIds = useSatelliteStore((s) => s.selectedSatelliteIds);
  const setSelectedSatIds = useSatelliteStore((s) => s.setSelectedSatelliteIds);

  const dragSplitRef = useRef<DragSplitHandle>(null);
  const [activeTabKey, setActiveTabKey] = useState('');

  // 将级联选择的二维数组展平为卫星ID列表
  const flatSatIds = useMemo(
    () => selectedSatIds.map((ids) => ids[ids.length - 1] || ''),
    [selectedSatIds],
  );

  // 初始化卫星选择
  useEffect(() => {
    if (satelliteIds.length > 0 && flatSatIds.length === 0) {
      setSelectedSatIds(satelliteIds.map((id) => [id]));
    }
  }, [satelliteIds]);

  const activeSatIds = useMemo(
    () => (flatSatIds.length > 0 ? flatSatIds : satelliteIds),
    [flatSatIds, satelliteIds],
  );

  const windowConfigs = useMemo(() => {
    const configs: WindowConfig[] = [];
    for (const group of selectedPackages) {
      for (const pkg of group.packageGroups) {
        configs.push({
          key: pkg.pkgCode,
          label: pkg.pkgCode,
        });
      }
    }
    return configs;
  }, [selectedPackages]);

  const handleMessage = useCallback(
    (msg: ServerMessage) => {
      switch (msg.type) {
        case WSMessageType.Instruction:
          addSurveillanceData(msg.data as InstructionData);
          break;
        case WSMessageType.FrameJumpAlert:
          addFrameInterruptAlarmData(msg.data as FrameInterruptData);
          break;
        case WSMessageType.TelemetryPackage:
        case WSMessageType.DelayedPackage:
        case WSMessageType.PackageData:
        case WSMessageType.DelayedPkgData:
          updateRealtimeData(msg.data.packageId || msg.data.pkgCode, msg.data as PackageData);
          break;
      }
    },
    [addSurveillanceData, addFrameInterruptAlarmData, updateRealtimeData],
  );

  const { send } = useWebSocket({
    url: getWebSocketUrl(WS_AIT_INFO_PATH),
    onMessage: handleMessage,
    onOpen: () => {
      if (activeSatIds.length > 0) {
        const params = activeSatIds.join(',');
        send({ type: WSMessageType.Instruction, params });
        send({ type: WSMessageType.TelemetryPackage, params });
        send({ type: WSMessageType.PackageData, params });
        send({ type: WSMessageType.FrameJumpAlert, params });
      }
    },
  });

  // 卫星选择变化时重新订阅
  const activeSatKey = JSON.stringify(activeSatIds);
  useEffect(() => {
    if (activeSatIds.length > 0) {
      const params = activeSatIds.join(',');
      send({ type: WSMessageType.Instruction, params });
      send({ type: WSMessageType.TelemetryPackage, params });
      send({ type: WSMessageType.PackageData, params });
      send({ type: WSMessageType.FrameJumpAlert, params });
    }
  }, [activeSatKey]);

  // 监听 PackageList 的窗口激活事件
  useEffect(() => {
    const handler = (e: Event) => {
      const { pkgCode } = (e as CustomEvent).detail;
      dragSplitRef.current?.activeTab(pkgCode);
    };
    window.addEventListener('telemetry:activate-tab', handler);
    return () => window.removeEventListener('telemetry:activate-tab', handler);
  }, []);

  // 处理窗口关闭
  const handleCloseWindow = useCallback(
    (win: WindowConfig) => {
      const current = useTelemetryStore.getState().selectedPackages;
      const newPackages = current
        .map((group) => ({
          ...group,
          packageGroups: group.packageGroups.filter((pkg) => pkg.pkgCode !== win.key),
        }))
        .filter((group) => group.packageGroups.length > 0);
      setSelectedPackages(newPackages);
    },
    [setSelectedPackages],
  );

  // 刷新所有窗口
  const refreshAllWindows = useCallback(() => {
    useTelemetryStore.getState().incrementRefreshCounter();
  }, []);

  return (
    <PageContainer
      title="AIT多星遥测"
      extra={
        <div style={{ display: 'flex', gap: 16, alignItems: 'center' }}>
          <SatelliteCascader value={selectedSatIds} onChange={setSelectedSatIds} />
          <Select<ShowType>
            value={showType}
            onChange={setShowType}
            options={[
              { label: '工程值', value: 'paramValue' },
              { label: '源码值', value: 'rawValue' },
              { label: '工程值+源码值', value: 'paramValueAndRawValue' },
            ]}
            style={{ width: 160 }}
            placeholder="显示类型"
          />
        </div>
      }
    >
      <Splitter style={{ height: 'calc(100vh - 220px)', background: '#fff', borderRadius: 8 }}>
        <Splitter.Panel defaultSize={280} min={200} collapsible>
          <div style={{ height: '100%', padding: 8 }}>
            <PackageList
              satelliteIds={activeSatIds}
              onSelectionChange={setSelectedPackages}
            />
          </div>
        </Splitter.Panel>
        <Splitter.Panel>
          <div style={{ display: 'flex', flexDirection: 'column', height: '100%', gap: 8, padding: '0 8px' }}>
            <div style={{ flex: 1, overflow: 'hidden', borderRadius: 8, border: '1px solid #f0f0f0' }}>
              <DragSplitContainer
                ref={dragSplitRef}
                windows={windowConfigs}
                activeKey={activeTabKey}
                onActiveKeyChange={setActiveTabKey}
                onWindowsChange={() => {}}
                onCloseWindow={handleCloseWindow}
                onResize={refreshAllWindows}
                onDragEnd={refreshAllWindows}
                renderTab={(win) => <span>{win.label}</span>}
                renderContent={(win) => {
                  const pkg = selectedPackages
                    .flatMap((g) => g.packageGroups)
                    .find((p) => p.pkgCode === win.key);
                  const satId = activeSatIds[0] || '';
                  const packageId = pkg?.pkgId?.[satId] || `${satId}_${win.key}`;
                  return (
                    <RealtimeWindow
                      packageId={packageId}
                      satelliteId={satId}
                      pkgCode={win.key}
                    />
                  );
                }}
                placeholder={<span>点击遥测包新增窗口</span>}
              />
            </div>
            <Collapse
              defaultActiveKey={['surveillance', 'frameAlarm']}
              size="small"
              items={[
                {
                  key: 'surveillance',
                  label: '监视信息',
                  children: <SurveillanceTable data={surveillanceData} height={200} />,
                },
                {
                  key: 'frameAlarm',
                  label: '帧中断报警',
                  children: <FrameInterruptAlarmTable data={frameInterruptAlarmData} height={200} />,
                },
              ]}
            />
          </div>
        </Splitter.Panel>
      </Splitter>
    </PageContainer>
  );
};

export default TelemetryPage;

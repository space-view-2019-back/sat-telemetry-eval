import { Splitter, Select, Switch } from 'antd';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { useTelemetryStore } from '../store';
import { useSatelliteStore } from '@/modules/satellite/store';
import { useLocation } from 'react-router-dom';
import PackageList from '../components/PackageList';
import WindowContent from '../components/WindowContent';
import SurveillancePanel from '../components/SurveillancePanel';
import SatelliteCascader from '@/modules/satellite/components/SatelliteCascader';
import { DragSplitContainer } from '../components/DragSplit';
import type { DragSplitHandle, WindowConfig } from '../components/DragSplit';
import { useAITWebSocket } from '../hooks/useAITWebSocket';
import { useSurveillanceWebSocket } from '../hooks/useSurveillanceWebSocket';
import { useFrameInterruptWebSocket } from '../hooks/useFrameInterruptWebSocket';
import type { ShowType } from '../types';
import styles from './TelemetryPage.module.css';

const EMPTY_SAT_IDS: string[] = [];

const SHOW_TYPE_OPTIONS: Array<{ label: string; value: ShowType }> = [
  { label: '工程值', value: 'paramValue' },
  { label: '源码值', value: 'rawValue' },
  { label: '工程值 + 源码值', value: 'paramValueAndRawValue' },
];

const TelemetryPage: React.FC = () => {
  const location = useLocation();
  const navSatelliteIds = (location.state as Record<string, string[]>)?.satelliteIds || EMPTY_SAT_IDS;

  // === Store ===
  const selectedPackages = useTelemetryStore((s) => s.selectedPackages);
  const setSelectedPackages = useTelemetryStore((s) => s.setSelectedPackages);
  const showType = useTelemetryStore((s) => s.showType);
  const setShowType = useTelemetryStore((s) => s.setShowType);
  const telemetryType = useTelemetryStore((s) => s.telemetryType);
  const setTelemetryType = useTelemetryStore((s) => s.setTelemetryType);
  const subscribedPackages = useTelemetryStore((s) => s.subscribedPackages);
  const setSubscribedPackages = useTelemetryStore((s) => s.setSubscribedPackages);

  const selectedSatIds = useSatelliteStore((s) => s.selectedSatelliteIds);
  const setSelectedSatIds = useSatelliteStore((s) => s.setSelectedSatelliteIds);
  const satelliteNameMap = useSatelliteStore((s) => s.satelliteNameMap);

  const setSelectedSatelliteList = useTelemetryStore((s) => s.setSelectedSatelliteList);

  // === DragSplit ===
  const dragSplitRef = useRef<DragSplitHandle>(null);
  const [activeTabKey, setActiveTabKey] = useState('');

  // === 左侧面板高度追踪 ===
  const leftPanelRef = useRef<HTMLDivElement>(null);
  const [leftPanelHeight, setLeftPanelHeight] = useState(0);
  useEffect(() => {
    const el = leftPanelRef.current;
    if (!el) return;
    const observer = new ResizeObserver((entries) => {
      for (const entry of entries) {
        setLeftPanelHeight(entry.contentRect.height);
      }
    });
    observer.observe(el);
    return () => observer.disconnect();
  }, []);

  // === 卫星 ID 处理 ===
  const flatSatIds = useMemo(
    () => selectedSatIds.map((ids) => ids[ids.length - 1] || ''),
    [selectedSatIds],
  );

  // 初始化卫星选择（从导航 state 恢复，优先级高于 localStorage 缓存）
  useEffect(() => {
    if (navSatelliteIds.length > 0 && flatSatIds.length === 0) {
      setSelectedSatIds(navSatelliteIds.map((id) => [id]));
    }
  }, [navSatelliteIds]); // eslint-disable-line react-hooks/exhaustive-deps

  // 构建 selectedSatelliteList 写入 telemetry store（供 WindowContent 使用）
  useEffect(() => {
    const list = flatSatIds
      .filter((id) => id)
      .map((id) => ({ value: id, label: satelliteNameMap[id] || id }));
    setSelectedSatelliteList(list);
  }, [flatSatIds, satelliteNameMap, setSelectedSatelliteList]);

  const activeSatIds = useMemo(
    () => (flatSatIds.length > 0 ? flatSatIds : navSatelliteIds),
    [flatSatIds, navSatelliteIds],
  );

  // === 根据 selectedPackages + 卫星 ID 自动计算订阅关系 ===
  useEffect(() => {
    const newSubscribed: Record<string, string[]> = {};
    for (const group of selectedPackages) {
      for (const pkg of group.packageGroups) {
        for (const satId of flatSatIds) {
          if (!satId) continue;
          const pkgId = pkg.pkgId?.[satId];
          if (pkgId) {
            if (!newSubscribed[satId]) newSubscribed[satId] = [];
            if (!newSubscribed[satId].includes(pkgId)) {
              newSubscribed[satId].push(pkgId);
            }
          }
        }
      }
    }
    setSubscribedPackages(newSubscribed);
  }, [selectedPackages, flatSatIds, setSubscribedPackages]);

  // === 计算已订阅的包 ID 列表 ===
  const subscribedPkgIds = useMemo(() => {
    return Object.values(subscribedPackages).flat();
  }, [subscribedPackages]);

  // === WebSocket 连接 ===
  useAITWebSocket(subscribedPkgIds);
  useSurveillanceWebSocket(activeSatIds);
  useFrameInterruptWebSocket(activeSatIds);

  // === windowConfigs 从 selectedPackages 派生 ===
  const windowConfigs = useMemo(() => {
    const configs: WindowConfig[] = [];
    for (const group of selectedPackages) {
      for (const pkg of group.packageGroups) {
        configs.push({
          key: pkg.pkgCode,
          label: pkg.pkgCode,
          value: pkg.pkgCode,
        });
      }
    }
    return configs;
  }, [selectedPackages]);

  // === 窗口关闭 ===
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

  // === 监听 PackageList 窗口激活事件 ===
  useEffect(() => {
    const handler = (e: Event) => {
      const { pkgCode } = (e as CustomEvent).detail;
      dragSplitRef.current?.activeTab(pkgCode);
    };
    window.addEventListener('telemetry:activate-tab', handler);
    return () => window.removeEventListener('telemetry:activate-tab', handler);
  }, []);

  // === 渲染 ===
  const renderContent = useCallback((win: WindowConfig) => {
    return <WindowContent win={win} />;
  }, []);

  const renderTab = useCallback((win: WindowConfig) => {
    return <span style={{ fontSize: 12 }}>{win.label}</span>;
  }, []);

  return (
    <div className={styles.aitPage}>
      <Splitter className={styles.mainSplitter}>
        {/* 左侧：参数包列表 */}
        <Splitter.Panel defaultSize={280} min={200} collapsible resizable={false}>
          <div className={styles.leftPanel}>
            <div ref={leftPanelRef} className={styles.leftPanelInner}>

              <PackageList
                satelliteIds={activeSatIds}
                onSelectionChange={setSelectedPackages}
                containerHeight={leftPanelHeight}
              />
            </div>
          </div>
        </Splitter.Panel>

        {/* 右侧：工具栏 + DragSplit + 监视面板 */}
        <Splitter.Panel>
          <div className={styles.rightPanel}>
            {/* 工具栏 - 对齐 Vue DragSplit.vue */}
            <div className={styles.toolbar}>
              <div className={styles.toolbarItem} style={{ flex: 1, maxWidth: 'calc(100% - 380px)' }}>
                <div className={styles.toolbarLabel}>卫星</div>
                <div className={styles.toolbarControl} style={{ flex: 1 }}>
                  <SatelliteCascader
                    value={selectedSatIds}
                    onChange={setSelectedSatIds}
                    style={{ width: '100%' }}
                  />
                </div>
              </div>

              <div className={styles.toolbarItem} style={{ width: 160 }}>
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

              <div className={styles.toolbarItem} style={{ width: 230 }}>
                <div className={styles.toolbarLabel}>显示类型</div>
                <div className={styles.toolbarControl} style={{ width: 190 }}>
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

            {/* 垂直分割：DragSplit + 监视面板 */}
            <Splitter layout="vertical" className={styles.verticalSplitter}>
              <Splitter.Panel>
                <div className={styles.dragSplitArea}>
                  <DragSplitContainer
                    ref={dragSplitRef}
                    windows={windowConfigs}
                    activeKey={activeTabKey}
                    onActiveKeyChange={setActiveTabKey}
                    onWindowsChange={() => {}}
                    onCloseWindow={handleCloseWindow}
                    renderTab={renderTab}
                    renderContent={renderContent}
                    placeholder={
                      <div className={styles.placeholder}>
                        <div>点击遥测包新增窗口</div>
                      </div>
                    }
                  />
                </div>
              </Splitter.Panel>

              <Splitter.Panel defaultSize={200} min={0} collapsible>
                <div className={styles.surveillanceArea}>
                  <SurveillancePanel />
                </div>
              </Splitter.Panel>
            </Splitter>
          </div>
        </Splitter.Panel>
      </Splitter>
    </div>
  );
};

export default TelemetryPage;

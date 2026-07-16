import { Select, Switch } from 'antd';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { useTelemetryStore } from '../store';
import { useSatelliteStore } from '@/modules/satellite/store';
import { useLocation } from 'react-router-dom';
import PackageList from '../components/PackageList';
import WindowContent from '../components/WindowContent';
import SurveillancePanel from '../components/SurveillancePanel';
import SatelliteCascader from '@/modules/satellite/components/SatelliteCascader';
import { Layout, Model, Actions, DockLocation, TabNode, TabSetNode, Action } from 'flexlayout-react';
import 'flexlayout-react/style/light.css';
import { useAITWebSocket } from '../hooks/useAITWebSocket';
import { useSurveillanceWebSocket } from '../hooks/useSurveillanceWebSocket';
import { useFrameInterruptWebSocket } from '../hooks/useFrameInterruptWebSocket';
import type { ShowType } from '../types';
import type { WindowConfig } from '../components/DragSplit/types';
import styles from './TelemetryFlexPage.module.css';

const EMPTY_SAT_IDS: string[] = [];

const SHOW_TYPE_OPTIONS: Array<{ label: string; value: ShowType }> = [
  { label: '工程值', value: 'paramValue' },
  { label: '源码值', value: 'rawValue' },
  { label: '工程值 + 源码值', value: 'paramValueAndRawValue' },
];

// flexlayout 初始布局 JSON
const FLEX_LAYOUT_JSON = {
  global: {
    tabSetEnableMaximize: true,
    tabSetEnableClose: false,
    tabEnableClose: true,
    tabEnableDrag: true,
    borderEnableDrop: false,
  },
  layout: {
    type: 'row' as const,
    children: [
      {
        type: 'tabset' as const,
        id: 'main_tabset',
        children: [] as any[],
      },
    ],
  },
};

const TelemetryFlexPage: React.FC = () => {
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

  // === flexlayout Model ===
  const [model, setModel] = useState(() => Model.fromJson(FLEX_LAYOUT_JSON));

  // 用 ref 追踪当前 model，避免 Tab 同步 effect 对 model 的直接依赖导致无限循环
  const modelRef = useRef(model);
  modelRef.current = model;

  // pkgCode → flexlayout tabId 映射
  const tabMapRef = useRef<Map<string, string>>(new Map());

  // === 左侧面板高度追踪（PackageList containerHeight） ===
  const leftPanelRef = useRef<HTMLDivElement>(null);
  const [leftPanelHeight, setLeftPanelHeight] = useState(400);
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

  // === 底部监视面板高度拖拽 ===
  const [bottomPanelHeight, setBottomPanelHeight] = useState(200);
  const rightAreaRef = useRef<HTMLDivElement>(null);
  const handleDragStart = useCallback((e: React.MouseEvent) => {
    e.preventDefault();
    const startY = e.clientY;
    const startHeight = bottomPanelHeight;
    const onMouseMove = (moveEvent: MouseEvent) => {
      const delta = startY - moveEvent.clientY;
      const containerHeight = rightAreaRef.current?.clientHeight ?? 800;
      const maxH = Math.floor(containerHeight * 0.7);
      setBottomPanelHeight(Math.min(maxH, Math.max(0, startHeight + delta)));
    };
    const onMouseUp = () => {
      document.removeEventListener('mousemove', onMouseMove);
      document.removeEventListener('mouseup', onMouseUp);
      document.body.style.cursor = '';
      document.body.style.userSelect = '';
    };
    document.body.style.cursor = 'ns-resize';
    document.body.style.userSelect = 'none';
    document.addEventListener('mousemove', onMouseMove);
    document.addEventListener('mouseup', onMouseUp);
  }, [bottomPanelHeight]);

  // === 卫星 ID 处理 ===
  const flatSatIds = useMemo(
    () => selectedSatIds.map((ids) => ids[ids.length - 1] || ''),
    [selectedSatIds],
  );

  // 初始化卫星选择（从导航 state 恢复）
  useEffect(() => {
    if (navSatelliteIds.length > 0 && flatSatIds.length === 0) {
      setSelectedSatIds(navSatelliteIds.map((id) => [id]));
    }
  }, [navSatelliteIds]); // eslint-disable-line react-hooks/exhaustive-deps

  // 构建 selectedSatelliteList（useMemo 保证同步计算，cascader 变化立即反映）
  const selectedSatelliteList = useMemo(
    () =>
      flatSatIds
        .filter((id: string) => id)
        .map((id: string) => ({ value: id, label: satelliteNameMap[id] || id })),
    [flatSatIds, satelliteNameMap],
  );

  // 同步到 store（供 WindowContent 等其他组件使用）
  useEffect(() => {
    setSelectedSatelliteList(selectedSatelliteList);
  }, [selectedSatelliteList, setSelectedSatelliteList]);

  const activeSatIds = useMemo(
    () => (flatSatIds.length > 0 ? flatSatIds : navSatelliteIds),
    [flatSatIds, navSatelliteIds],
  );

  // === 根据 selectedPackages + 卫星 ID 计算订阅关系 ===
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

  // === 动态 Tab 同步：selectedPackages → flexlayout Tabs ===
  // 注意：通过 modelRef 读取 model，避免将 model 放入依赖数组
  // （setModel 重置模型后若 effect 因 model 变化再次触发，会产生无限循环）
  useEffect(() => {
    const m = modelRef.current;

    // 计算当前应有的 pkgCode 集合
    const currentPkgCodes = new Set<string>();
    for (const group of selectedPackages) {
      for (const pkg of group.packageGroups) {
        currentPkgCodes.add(pkg.pkgCode);
      }
    }

    // 当所有包被清空时，重置布局模型以清除所有空 tabset 容器
    if (currentPkgCodes.size === 0) {
      tabMapRef.current.clear();
      setModel(Model.fromJson(JSON.parse(JSON.stringify(FLEX_LAYOUT_JSON))));
      return;
    }

    // 已存在的 tab pkgCode 集合
    const existingPkgCodes = new Set(tabMapRef.current.keys());

    // 新增：在 selectedPackages 中但不在 flexlayout 中
    for (const pkgCode of currentPkgCodes) {
      if (!existingPkgCodes.has(pkgCode)) {
        const tabNode = m.doAction(
          Actions.addTab(
            {
              name: pkgCode,
              component: 'telemetryWindow',
              config: { key: pkgCode, label: pkgCode, value: pkgCode },
              enableClose: true,
            },
            'main_tabset',
            DockLocation.CENTER,
            -1,
            true,
          ),
        );
        // 记录映射
        if (tabNode) {
          tabMapRef.current.set(pkgCode, tabNode.getId());
        }
      }
    }

    // 移除：在 flexlayout 中但不在 selectedPackages 中
    for (const [pkgCode, tabId] of tabMapRef.current) {
      if (!currentPkgCodes.has(pkgCode)) {
        m.doAction(Actions.deleteTab(tabId));
        tabMapRef.current.delete(pkgCode);
      }
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [selectedPackages]);

  // === 清理空的 tabset（保留 main_tabset） ===
  const cleanupEmptyTabsets = useCallback(() => {
    setTimeout(() => {
      try {
        model.visitNodes((node) => {
          if (
            node.getType() === 'tabset' &&
            node.getId() !== 'main_tabset' &&
            node.getChildren().length === 0
          ) {
            model.doAction(Actions.deleteTabset(node.getId()));
          }
        });
      } catch {
        // tabset 可能已被自动清理，忽略错误
      }
    }, 0);
  }, [model]);

  // === onAction 拦截：处理 Tab 关闭 + 清理空容器 ===
  const handleAction = useCallback(
    (action: Action): Action | undefined => {
      if (action.type === Actions.DELETE_TAB) {
        const tabId = action.data.node as string;
        // 找到对应的 pkgCode
        for (const [pkgCode, id] of tabMapRef.current) {
          if (id === tabId) {
            // 从 selectedPackages 中移除该包
            const current = useTelemetryStore.getState().selectedPackages;
            const newPackages = current
              .map((group) => ({
                ...group,
                packageGroups: group.packageGroups.filter((pkg) => pkg.pkgCode !== pkgCode),
              }))
              .filter((group) => group.packageGroups.length > 0);
            setSelectedPackages(newPackages);
            tabMapRef.current.delete(pkgCode);
            break;
          }
        }

        // 执行 action 后，清理空的 tabset
        cleanupEmptyTabsets();
      }

      // 处理 Tab 移动（分屏合并）：清理可能产生的空 tabset
      if (action.type === Actions.MOVE_NODE) {
        cleanupEmptyTabsets();
      }

      return action;
    },
    [setSelectedPackages, model, cleanupEmptyTabsets],
  );

  // === factory 函数 ===
  const factory = useCallback(
    (node: TabNode) => {
      const component = node.getComponent();
      switch (component) {
        case 'telemetryWindow': {
          const config = node.getConfig() as WindowConfig;
          return <WindowContent win={config} />;
        }
        default:
          return null;
      }
    },
    [],
  );

  // === 空 TabSet 占位 ===
  const handleTabSetPlaceHolder = useCallback((_node: TabSetNode) => {
    return (
      <div className={styles.placeholder}>
        <div>点击遥测包新增窗口</div>
      </div>
    );
  }, []);

  // === 渲染 ===
  return (
    <div className={styles.flexPage}>
      {/* 工具栏 */}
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

      {/* 主内容区：左侧参数包 + 右侧 flexlayout + 底部监视面板 */}
      <div className={styles.contentArea}>
        {/* 左侧参数包面板（始终可见，无 tab 按钮） */}
        <div ref={leftPanelRef} className={styles.leftPanel}>
          <PackageList
            satelliteIds={activeSatIds}
            onSelectionChange={setSelectedPackages}
            containerHeight={leftPanelHeight}
          />
        </div>

        {/* 右侧：flexlayout + 底部监视面板 */}
        <div ref={rightAreaRef} className={styles.rightArea}>
          <div className={styles.layoutArea}>
            <Layout
              model={model}
              factory={factory}
              onAction={handleAction}
              onTabSetPlaceHolder={handleTabSetPlaceHolder}
            />
          </div>

          {/* 拖拽手柄 */}
          <div className={styles.dragHandle} onMouseDown={handleDragStart} />

          {/* 底部监视面板（高度可拖拽调节） */}
          <div className={styles.bottomPanel} style={{ height: bottomPanelHeight }}>
            <SurveillancePanel selectedSatelliteList={selectedSatelliteList} />
          </div>
        </div>
      </div>
    </div>
  );
};

export default TelemetryFlexPage;

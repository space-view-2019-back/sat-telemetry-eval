// frontend/src/modules/telemetry/components/DragSplit/DragSplitContainer.tsx
import React, {
  useState,
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useImperativeHandle,
  forwardRef,
} from 'react';
import { Empty } from 'antd';
import type {
  LayoutNode,
  TabGroupNode,
  WindowConfig,
  DragState,
  DropPosition,
  DragSplitHandle,
} from './types';
import { LAYOUT_STORAGE_KEY } from './constants';
import {
  insertTab,
  removeTab,
  moveTab,
  setActiveTab,
  updateRatio,
  collectTabKeys,
  findTabGroup,
  serializeLayout,
  deserializeLayout,
  getGroupId,
} from './tree-operations';
import SplitPane from './SplitPane';

interface DragSplitContainerProps {
  windows: WindowConfig[];
  activeKey: string;
  onActiveKeyChange: (key: string) => void;
  onWindowsChange: (windows: WindowConfig[]) => void;
  onCloseWindow: (win: WindowConfig) => void;
  onResize?: () => void;
  onDragEnd?: () => void;
  renderTab: (win: WindowConfig) => React.ReactNode;
  renderContent: (win: WindowConfig) => React.ReactNode;
  placeholder?: React.ReactNode;
}

const DragSplitContainer = forwardRef<DragSplitHandle, DragSplitContainerProps>(
  (
    {
      windows,
      activeKey,
      onActiveKeyChange,
      onWindowsChange,
      onCloseWindow,
      onResize,
      onDragEnd,
      renderTab,
      renderContent,
      placeholder,
    },
    ref,
  ) => {
    // 从 localStorage 恢复布局
    const [layout, setLayout] = useState<LayoutNode | null>(() => {
      try {
        const saved = localStorage.getItem(LAYOUT_STORAGE_KEY);
        return deserializeLayout(saved);
      } catch {
        return null;
      }
    });

    const [dragState, setDragState] = useState<DragState>({
      dragSourceKey: null,
      sourceGroupId: null,
      dropTargetGroupId: null,
      dropPosition: null,
    });

    const [refreshCounter, setRefreshCounter] = useState(0);

    // 构建 windowConfigs Map
    const windowConfigs = useMemo(() => {
      const map = new Map<string, WindowConfig>();
      for (const win of windows) {
        map.set(win.key, win);
      }
      return map;
    }, [windows]);

    // 同步 windows 变化到布局树
    const prevWindowKeysRef = useRef<string>('');
    const pendingActiveKeyRef = useRef<string | null>(null);

    useEffect(() => {
      const currentKeys = windows.map((w) => w.key).sort().join(',');
      if (currentKeys === prevWindowKeysRef.current) return;
      prevWindowKeysRef.current = currentKeys;

      pendingActiveKeyRef.current = null;

      if (windows.length === 0) {
        setLayout(null);
        return;
      }

      setLayout((prev) => {
        if (!prev) {
          const initial: TabGroupNode = {
            type: 'tabs',
            tabs: windows.map((w) => w.key),
            activeTab: windows[0].key,
          };
          return initial;
        }

        const existingKeys = new Set(collectTabKeys(prev));
        const newKeys = windows.map((w) => w.key);
        const addedKeys = newKeys.filter((k) => !existingKeys.has(k));
        const removedKeys = [...existingKeys].filter(
          (k) => !newKeys.includes(k),
        );

        let newLayout = prev;

        for (const key of removedKeys) {
          newLayout = removeTab(newLayout, key);
        }

        // 移除后无剩余 tab → 清空布局
        if (collectTabKeys(newLayout).length === 0) return null;

        for (const key of addedKeys) {
          const tabGroups = collectTabKeys(newLayout);
          if (tabGroups.length === 0) {
            newLayout = { type: 'tabs', tabs: [key], activeTab: key };
          } else {
            const firstGroup = findFirstTabGroup(newLayout);
            if (firstGroup) {
              newLayout = insertTab(newLayout, key, getGroupId(firstGroup));
            }
          }
        }

        // 新增的 tab 自动激活
        if (addedKeys.length > 0) {
          const lastAdded = addedKeys[addedKeys.length - 1];
          newLayout = setActiveTab(newLayout, lastAdded);
          pendingActiveKeyRef.current = lastAdded;
        }

        return newLayout;
      });

      // 在 setLayout 外部触发 activeKey 变更
      if (pendingActiveKeyRef.current) {
        onActiveKeyChange(pendingActiveKeyRef.current);
        pendingActiveKeyRef.current = null;
      }
    }, [windows]); // eslint-disable-line react-hooks/exhaustive-deps

    // 持久化布局到 localStorage
    useEffect(() => {
      const serialized = serializeLayout(layout);
      if (serialized) {
        localStorage.setItem(LAYOUT_STORAGE_KEY, serialized);
      } else {
        localStorage.removeItem(LAYOUT_STORAGE_KEY);
      }
    }, [layout]);

    // 暴露方法
    useImperativeHandle(ref, () => ({
      newWindow: (config?: WindowConfig) => {
        if (!config) return;
        if (!layout) {
          setLayout({ type: 'tabs', tabs: [config.key], activeTab: config.key });
        } else {
          const firstGroup = findFirstTabGroup(layout);
          if (firstGroup) {
            setLayout(insertTab(layout, config.key, getGroupId(firstGroup)));
          }
        }
      },
      closeWindow: (key: string) => {
        setLayout((prev) => {
          if (!prev) return null;
          const updated = removeTab(prev, key);
          return collectTabKeys(updated).length === 0 ? null : updated;
        });
        const config = windowConfigs.get(key);
        if (config) onCloseWindow(config);
      },
      activeTab: (key: string) => {
        setLayout((prev) => (prev ? setActiveTab(prev, key) : null));
        onActiveKeyChange(key);
      },
    }));

    // 标签点击
    const handleTabClick = useCallback(
      (tabKey: string) => {
        setLayout((prev) => (prev ? setActiveTab(prev, tabKey) : null));
        onActiveKeyChange(tabKey);
      },
      [onActiveKeyChange],
    );

    // 标签关闭
    const handleTabClose = useCallback(
      (tabKey: string) => {
        setLayout((prev) => {
          if (!prev) return null;
          const updated = removeTab(prev, tabKey);
          // 移除后无剩余 tab → 清空布局以显示占位符
          return collectTabKeys(updated).length === 0 ? null : updated;
        });
        const config = windowConfigs.get(tabKey);
        if (config) onCloseWindow(config);
      },
      [windowConfigs, onCloseWindow],
    );

    // 拖拽开始
    const handleDragStart = useCallback((tabKey: string, groupId: string) => {
      setDragState({
        dragSourceKey: tabKey,
        sourceGroupId: groupId,
        dropTargetGroupId: null,
        dropPosition: null,
      });
    }, []);

    // 拖拽经过
    const handleDragOver = useCallback(
      (groupId: string, position: DropPosition) => {
        setDragState((prev) => ({
          ...prev,
          dropTargetGroupId: groupId,
          dropPosition: position,
        }));
      },
      [],
    );

    // 放置
    const handleDrop = useCallback(
      (sourceKey: string, targetGroupId: string, position: DropPosition) => {
        setLayout((prev) => {
          if (!prev) return null;

          let newLayout: LayoutNode;
          if (position === 'inner') {
            newLayout = moveTab(prev, sourceKey, targetGroupId);
          } else {
            const direction =
              position === 'left' || position === 'right'
                ? 'horizontal'
                : 'vertical';
            const removed = removeTab(prev, sourceKey);
            const newTabGroup: TabGroupNode = {
              type: 'tabs',
              tabs: [sourceKey],
              activeTab: sourceKey,
            };

            if (position === 'left' || position === 'top') {
              newLayout = {
                type: 'split',
                direction,
                ratio: 50,
                first: newTabGroup,
                second: removed,
              };
            } else {
              newLayout = {
                type: 'split',
                direction,
                ratio: 50,
                first: removed,
                second: newTabGroup,
              };
            }
          }

          return newLayout;
        });

        setDragState({
          dragSourceKey: null,
          sourceGroupId: null,
          dropTargetGroupId: null,
          dropPosition: null,
        });

        onDragEnd?.();
        setRefreshCounter((c) => c + 1);
      },
      [onDragEnd],
    );

    // 拖拽结束
    const handleDragEnd = useCallback(() => {
      setDragState({
        dragSourceKey: null,
        sourceGroupId: null,
        dropTargetGroupId: null,
        dropPosition: null,
      });
    }, []);

    // 分割比例变化
    const handleRatioChange = useCallback(
      (path: number[], newRatio: number) => {
        setLayout((prev) => (prev ? updateRatio(prev, path, newRatio) : null));
        onResize?.();
        setRefreshCounter((c) => c + 1);
      },
      [onResize],
    );

    // 空状态
    if (!layout || windows.length === 0) {
      return (
        <div
          style={{
            display: 'flex',
            justifyContent: 'center',
            alignItems: 'center',
            height: '100%',
          }}
        >
          {placeholder || <Empty description="点击遥测包新增窗口" />}
        </div>
      );
    }

    return (
      <div style={{ height: '100%', width: '100%', minWidth: 0, overflow: 'hidden' }}>
        <SplitPane
          node={layout}
          windowConfigs={windowConfigs}
          dragState={dragState}
          onTabClick={handleTabClick}
          onTabClose={handleTabClose}
          onDragStart={handleDragStart}
          onDragOver={handleDragOver}
          onDrop={handleDrop}
          onDragEnd={handleDragEnd}
          onRatioChange={handleRatioChange}
          renderContent={renderContent}
          refreshCounter={refreshCounter}
        />
      </div>
    );
  },
);

DragSplitContainer.displayName = 'DragSplitContainer';

// 辅助：查找第一个标签组
function findFirstTabGroup(node: LayoutNode): TabGroupNode | null {
  if (node.type === 'tabs') return node;
  return findFirstTabGroup(node.first) || findFirstTabGroup(node.second);
}

export default DragSplitContainer;

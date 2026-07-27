import React, { useCallback, useRef } from 'react';
import { CloseOutlined } from '@ant-design/icons';
import type { TabGroupNode, WindowConfig, DropPosition, DragState } from './types';
import { DROP_ZONE_THRESHOLD } from './constants';
import { getGroupId } from './tree-operations';
import DropOverlay from './DropOverlay';

interface TabPanelProps {
  node: TabGroupNode;
  windowConfigs: Map<string, WindowConfig>;
  dragState: DragState;
  onTabClick: (tabKey: string) => void;
  onTabClose: (tabKey: string) => void;
  onDragStart: (tabKey: string, groupId: string) => void;
  onDragOver: (groupId: string, position: DropPosition) => void;
  onDrop: (tabKey: string, groupId: string, position: DropPosition) => void;
  onDragEnd: () => void;
  renderContent: (win: WindowConfig) => React.ReactNode;
  refreshCounter: number;
}

const TabPanel: React.FC<TabPanelProps> = ({
  node,
  windowConfigs,
  dragState,
  onTabClick,
  onTabClose,
  onDragStart,
  onDragOver,
  onDrop,
  onDragEnd,
  renderContent,
  refreshCounter,
}) => {
  const containerRef = useRef<HTMLDivElement>(null);
  const groupId = getGroupId(node);

  const activeConfig = windowConfigs.get(node.activeTab);

  // 判定拖拽放置位置
  const calcDropPosition = useCallback(
    (e: React.DragEvent): DropPosition => {
      const rect = containerRef.current?.getBoundingClientRect();
      if (!rect) return 'inner';

      const x = (e.clientX - rect.left) / rect.width;
      const y = (e.clientY - rect.top) / rect.height;

      // 标签栏区域 → inner
      const tabBarHeight = 48;
      if (e.clientY - rect.top < tabBarHeight) return 'inner';

      // 内容区三等分
      const contentY = (e.clientY - rect.top - tabBarHeight) / (rect.height - tabBarHeight);

      if (x < DROP_ZONE_THRESHOLD) return 'left';
      if (x > 1 - DROP_ZONE_THRESHOLD) return 'right';
      if (contentY < DROP_ZONE_THRESHOLD) return 'top';
      if (contentY > 1 - DROP_ZONE_THRESHOLD) return 'bottom';

      return 'inner';
    },
    [],
  );

  const handleDragOver = useCallback(
    (e: React.DragEvent) => {
      e.preventDefault();
      e.dataTransfer.dropEffect = 'move';
      const position = calcDropPosition(e);
      onDragOver(groupId, position);
    },
    [groupId, calcDropPosition, onDragOver],
  );

  const handleDrop = useCallback(
    (e: React.DragEvent) => {
      e.preventDefault();
      const sourceKey = dragState.dragSourceKey;
      if (!sourceKey) return;
      const position = calcDropPosition(e);
      onDrop(sourceKey, groupId, position);
    },
    [dragState.dragSourceKey, groupId, calcDropPosition, onDrop],
  );

  const handleTabDragStart = useCallback(
    (e: React.DragEvent, tabKey: string) => {
      e.dataTransfer.effectAllowed = 'move';
      e.dataTransfer.setData('text/plain', tabKey);
      onDragStart(tabKey, groupId);
    },
    [groupId, onDragStart],
  );

  const isDropTarget = dragState.dropTargetGroupId === groupId;

  return (
    <div
      ref={containerRef}
      onDragOver={handleDragOver}
      onDrop={handleDrop}
      style={{
        display: 'flex',
        flexDirection: 'column',
        height: '100%',
        width: '100%',
        minWidth: 0,
        position: 'relative',
        borderRadius: 8,
        overflow: 'hidden',
        background: 'var(--ant-color-bg-container, #fff)',
      }}
    >
      {/* 标签栏 */}
      <div
        style={{
          padding: '4px 8px 0',
          height: 48,
          background: 'var(--ant-color-bg-container, #fff)',
          borderBottom: '1px solid var(--ant-color-border, #d9d9d9)',
          borderRadius: '8px 8px 0 0',
          overflowX: 'auto',
          display: 'flex',
          alignItems: 'center',
          gap: 8,
        }}
      >
        {node.tabs.map((tabKey) => {
          const config = windowConfigs.get(tabKey);
          const isActive = tabKey === node.activeTab;
          return (
            <div
              key={tabKey}
              draggable
              onDragStart={(e) => handleTabDragStart(e, tabKey)}
              onClick={() => onTabClick(tabKey)}
              style={{
                display: 'flex',
                justifyContent: 'space-between',
                alignItems: 'center',
                minWidth: 160,
                height: 28,
                padding: '0 8px',
                border: `1px solid ${isActive ? 'var(--ant-color-primary, #1890ff)' : 'var(--ant-color-border, #d9d9d9)'}`,
                borderRadius: 4,
                cursor: 'pointer',
                fontSize: 12,
                whiteSpace: 'nowrap',
                overflow: 'hidden',
                textOverflow: 'ellipsis',
                color: isActive ? '#fff' : 'inherit',
                background: isActive ? 'var(--ant-color-primary, #1890ff)' : 'transparent',
                transition: 'all 0.2s',
              }}
            >
              <span style={{ overflow: 'hidden', textOverflow: 'ellipsis' }}>
                {config?.label || tabKey}
              </span>
              <CloseOutlined
                style={{
                  fontSize: 10,
                  marginLeft: 4,
                  opacity: 0.6,
                  padding: 4,
                  borderRadius: '50%',
                  transition: 'all 0.2s',
                }}
                className="tab-close-btn"
                onClick={(e) => {
                  e.stopPropagation();
                  onTabClose(tabKey);
                }}
              />
            </div>
          );
        })}
      </div>

      {/* 内容区 */}
      <div
        style={{
          flex: 1,
          overflow: 'hidden',
          minWidth: 0,
          borderRadius: '0 0 8px 8px',
          background: 'var(--ant-color-bg-container, #fff)',
        }}
      >
        {activeConfig ? renderContent(activeConfig) : null}
      </div>

      {/* 拖拽放置遮罩 */}
      {isDropTarget && dragState.dropPosition && (
        <DropOverlay
          position={dragState.dropPosition}
          containerRect={containerRef.current?.getBoundingClientRect() || null}
        />
      )}
    </div>
  );
};

export default TabPanel;

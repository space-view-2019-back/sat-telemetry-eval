import React, { useCallback } from 'react';
import type { LayoutNode, WindowConfig, DropPosition, DragState, SplitNode } from './types';
import TabPanel from './TabPanel';
import Resizer from './Resizer';

interface SplitPaneProps {
  node: LayoutNode;
  windowConfigs: Map<string, WindowConfig>;
  dragState: DragState;
  onTabClick: (tabKey: string) => void;
  onTabClose: (tabKey: string) => void;
  onDragStart: (tabKey: string, groupId: string) => void;
  onDragOver: (groupId: string, position: DropPosition) => void;
  onDrop: (tabKey: string, groupId: string, position: DropPosition) => void;
  onDragEnd: () => void;
  onRatioChange: (path: number[], newRatio: number) => void;
  renderContent: (win: WindowConfig) => React.ReactNode;
  refreshCounter: number;
  path?: number[];
}

const SplitPane: React.FC<SplitPaneProps> = ({
  node,
  windowConfigs,
  dragState,
  onTabClick,
  onTabClose,
  onDragStart,
  onDragOver,
  onDrop,
  onDragEnd,
  onRatioChange,
  renderContent,
  refreshCounter,
  path = [],
}) => {
  // 叶子节点：标签组
  if (node.type === 'tabs') {
    return (
      <TabPanel
        node={node}
        windowConfigs={windowConfigs}
        dragState={dragState}
        onTabClick={onTabClick}
        onTabClose={onTabClose}
        onDragStart={onDragStart}
        onDragOver={onDragOver}
        onDrop={onDrop}
        onDragEnd={onDragEnd}
        renderContent={renderContent}
        refreshCounter={refreshCounter}
      />
    );
  }

  // 分割节点
  const splitNode = node as SplitNode;
  const isHorizontal = splitNode.direction === 'horizontal';
  const ratio = splitNode.ratio / 100;

  const handleResize = useCallback(
    (deltaPercent: number) => {
      onRatioChange(path, splitNode.ratio + deltaPercent);
    },
    [path, splitNode.ratio, onRatioChange],
  );

  return (
    <div
      style={{
        display: 'flex',
        flexDirection: isHorizontal ? 'row' : 'column',
        height: '100%',
        width: '100%',
        minWidth: 0,
        overflow: 'hidden',
      }}
    >
      <div style={{ flex: `0 0 ${ratio * 100}%`, overflow: 'hidden', minWidth: 0 }}>
        <SplitPane
          node={splitNode.first}
          windowConfigs={windowConfigs}
          dragState={dragState}
          onTabClick={onTabClick}
          onTabClose={onTabClose}
          onDragStart={onDragStart}
          onDragOver={onDragOver}
          onDrop={onDrop}
          onDragEnd={onDragEnd}
          onRatioChange={onRatioChange}
          renderContent={renderContent}
          refreshCounter={refreshCounter}
          path={[...path, 0]}
        />
      </div>
      <Resizer direction={splitNode.direction} onResize={handleResize} />
      <div style={{ flex: 1, overflow: 'hidden', minWidth: 0 }}>
        <SplitPane
          node={splitNode.second}
          windowConfigs={windowConfigs}
          dragState={dragState}
          onTabClick={onTabClick}
          onTabClose={onTabClose}
          onDragStart={onDragStart}
          onDragOver={onDragOver}
          onDrop={onDrop}
          onDragEnd={onDragEnd}
          onRatioChange={onRatioChange}
          renderContent={renderContent}
          refreshCounter={refreshCounter}
          path={[...path, 1]}
        />
      </div>
    </div>
  );
};

export default SplitPane;

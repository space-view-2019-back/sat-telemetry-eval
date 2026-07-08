# AIT 多星遥测自研 DragSplit 拖拽窗口功能实现计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 替换 `react-mosaic-component`，自研数据驱动的标签页式分栏组件 `DragSplit`，复刻原项目 `vue-drag-split` 的拖拽排列、拆分、合并、关闭完整交互。

**Architecture:** 纯数据驱动的布局树（`SplitNode | TabGroupNode`）+ 纯函数树操作模块 + 递归 React 组件渲染。HTML5 原生 Drag & Drop 实现标签拖拽，无第三方拖拽依赖。

**Tech Stack:** React 18, Zustand, Ant Design 5, TypeScript, UmiJS Max

---

## 文件结构

| 文件 | 操作 | 说明 |
|------|------|------|
| `components/DragSplit/types.ts` | **新增** | 类型定义 |
| `components/DragSplit/constants.ts` | **新增** | 常量 |
| `components/DragSplit/tree-operations.ts` | **新增** | 纯函数树操作模块 |
| `components/DragSplit/DropOverlay.tsx` | **新增** | 拖拽放置指示遮罩 |
| `components/DragSplit/Resizer.tsx` | **新增** | 分割条组件 |
| `components/DragSplit/TabPanel.tsx` | **新增** | 标签组组件 |
| `components/DragSplit/SplitPane.tsx` | **新增** | 分割面板递归组件 |
| `components/DragSplit/DragSplitContainer.tsx` | **新增** | 容器层（对外接口） |
| `components/DragSplit/styles.module.css` | **新增** | 样式 |
| `components/DragSplit/index.ts` | **新增** | 导出 |
| `components/MosaicContainer.tsx` | **删除** | 替换为 DragSplitContainer |
| `components/PackageList.tsx` | **修改** | 移除 draggable，改为纯点击 |
| `pages/TelemetryPage.tsx` | **修改** | 集成 DragSplitContainer |
| `store.ts` | **修改** | 替换 mosaicLayout 为 dragSplitLayout + refreshCounter |
| `frontend/config/config.ts` | **修改** | 移除 react-dnd alias 补丁 |
| `utils/patch-dnd-backend.ts` | **删除** | 不再需要 |
| `utils/invariant-patch.ts` | **删除** | 不再需要 |
| `frontend/package.json` | **修改** | 移除 react-mosaic-component |

---

### Task 1: 类型定义和常量

**Files:**
- Create: `frontend/src/modules/telemetry/components/DragSplit/types.ts`
- Create: `frontend/src/modules/telemetry/components/DragSplit/constants.ts`

- [ ] **Step 1: 创建 types.ts**

```typescript
// frontend/src/modules/telemetry/components/DragSplit/types.ts

// 分割面板节点
export interface SplitNode {
  type: 'split';
  direction: 'horizontal' | 'vertical';
  ratio: number; // 左/上面板占比 (20-80)
  first: LayoutNode;
  second: LayoutNode;
}

// 标签组节点（叶子节点）
export interface TabGroupNode {
  type: 'tabs';
  tabs: string[]; // 窗口 key 列表（pkgCode）
  activeTab: string; // 当前激活的标签 key
}

// 布局节点类型
export type LayoutNode = SplitNode | TabGroupNode;

// 窗口配置（由外部传入，对应一个参数包）
export interface WindowConfig {
  key: string; // 唯一标识（pkgCode）
  label: string; // 标签显示文本
  value?: string; // 业务关联值
}

// 放置位置
export type DropPosition = 'inner' | 'top' | 'bottom' | 'left' | 'right';

// 拖拽状态
export interface DragState {
  dragSourceKey: string | null;
  sourceGroupId: string | null;
  dropTargetGroupId: string | null;
  dropPosition: DropPosition | null;
}

// DragSplitContainer 暴露的方法
export interface DragSplitHandle {
  newWindow: (config?: WindowConfig) => void;
  closeWindow: (key: string) => void;
  activeTab: (key: string) => void;
}
```

- [ ] **Step 2: 创建 constants.ts**

```typescript
// frontend/src/modules/telemetry/components/DragSplit/constants.ts

export const MIN_RATIO = 20; // 最小面板占比 %
export const MAX_RATIO = 80; // 最大面板占比 %

export const DIRECTION = {
  HORIZONTAL: 'horizontal',
  VERTICAL: 'vertical',
} as const;

export const DROP_POSITION = {
  INNER: 'inner',
  TOP: 'top',
  BOTTOM: 'bottom',
  LEFT: 'left',
  RIGHT: 'right',
} as const;

// localStorage 持久化 key
export const LAYOUT_STORAGE_KEY = 'telemetry_drag_split_layout';

// 拖拽区域比例阈值（内容区三等分）
export const DROP_ZONE_THRESHOLD = 1 / 3;
```

- [ ] **Step 3: 创建目录和 index.ts 骨架**

```typescript
// frontend/src/modules/telemetry/components/DragSplit/index.ts
export { default as DragSplitContainer } from './DragSplitContainer';
export type { WindowConfig, DragSplitHandle, LayoutNode, SplitNode, TabGroupNode } from './types';
```

- [ ] **Step 4: 验证类型无误**

```bash
cd d:/UseWorkSpace/WorkspaceForGo/sat-telemetry-eval/frontend && npx tsc --noEmit --skipLibCheck
```

Expected: 无新增错误

---

### Task 2: 树操作函数（纯函数模块）

**Files:**
- Create: `frontend/src/modules/telemetry/components/DragSplit/tree-operations.ts`

- [ ] **Step 1: 创建 tree-operations.ts**

```typescript
// frontend/src/modules/telemetry/components/DragSplit/tree-operations.ts
import type { LayoutNode, SplitNode, TabGroupNode } from './types';
import { DIRECTION } from './constants';

// 查找标签所在的标签组
export function findTabGroup(tree: LayoutNode, tabKey: string): TabGroupNode | null {
  if (tree.type === 'tabs') {
    return tree.tabs.includes(tabKey) ? tree : null;
  }
  return findTabGroup(tree.first, tabKey) || findTabGroup(tree.second, tabKey);
}

// 收集所有叶子标签 key
export function collectTabKeys(tree: LayoutNode): string[] {
  if (tree.type === 'tabs') return [...tree.tabs];
  return [...collectTabKeys(tree.first), ...collectTabKeys(tree.second)];
}

// 扁平化：合并只有一个子节点的 SplitNode
export function flattenTree(tree: LayoutNode): LayoutNode {
  if (tree.type === 'tabs') return tree;

  const first = flattenTree(tree.first);
  const second = flattenTree(tree.second);

  // 如果某一边是空的 tabs 节点，返回另一边
  if (first.type === 'tabs' && first.tabs.length === 0) return second;
  if (second.type === 'tabs' && second.tabs.length === 0) return first;

  return { ...tree, first, second };
}

// 在指定标签组中添加标签
export function insertTab(tree: LayoutNode, tabKey: string, targetGroupId: string): LayoutNode {
  if (tree.type === 'tabs') {
    if (getGroupId(tree) === targetGroupId) {
      if (tree.tabs.includes(tabKey)) return tree;
      return { ...tree, tabs: [...tree.tabs, tabKey] };
    }
    return tree;
  }
  return {
    ...tree,
    first: insertTab(tree.first, tabKey, targetGroupId),
    second: insertTab(tree.second, tabKey, targetGroupId),
  };
}

// 移除标签，空组自动清理
export function removeTab(tree: LayoutNode, tabKey: string): LayoutNode {
  if (tree.type === 'tabs') {
    const newTabs = tree.tabs.filter((t) => t !== tabKey);
    if (newTabs.length === 0) return tree; // 返回空节点，由 flattenTree 清理
    const newActiveTab = tree.activeTab === tabKey ? newTabs[0] : tree.activeTab;
    return { ...tree, tabs: newTabs, activeTab: newActiveTab };
  }
  return flattenTree({
    ...tree,
    first: removeTab(tree.first, tabKey),
    second: removeTab(tree.second, tabKey),
  });
}

// 移动标签到目标组（合并）
export function moveTab(tree: LayoutNode, tabKey: string, targetGroupId: string): LayoutNode {
  const withoutTab = removeTab(tree, tabKey);
  return insertTab(withoutTab, tabKey, targetGroupId);
}

// 将标签拆分到新面板
export function splitPanel(
  tree: LayoutNode,
  tabKey: string,
  direction: 'horizontal' | 'vertical',
  newTabKey: string,
): LayoutNode {
  const sourceGroup = findTabGroup(tree, tabKey);
  if (!sourceGroup) return tree;

  const withoutTab = removeTab(tree, tabKey);
  const newTabGroup: TabGroupNode = { type: 'tabs', tabs: [newTabKey], activeTab: newTabKey };

  // 如果移除后树为空，直接返回新标签组
  const remainingKeys = collectTabKeys(withoutTab);
  if (remainingKeys.length === 0) return newTabGroup;

  // 根据方向创建新的分割节点
  const isLeftOrTop = direction === 'horizontal' || direction === 'vertical';
  // 修正：horizontal 的 first 在左，vertical 的 first 在上
  // dropPosition left/right → horizontal, top/bottom → vertical
  // 新面板放在 first 位置（左/上）还是 second 位置（右/下）
  // 这里根据调用者传入的 newTabKey 位置决定，统一放 first
  const newNode: SplitNode = {
    type: 'split',
    direction,
    ratio: 50,
    first: newTabGroup,
    second: withoutTab,
  };

  return newNode;
}

// 设置激活标签
export function setActiveTab(tree: LayoutNode, tabKey: string): LayoutNode {
  if (tree.type === 'tabs') {
    if (tree.tabs.includes(tabKey)) {
      return { ...tree, activeTab: tabKey };
    }
    return tree;
  }
  return {
    ...tree,
    first: setActiveTab(tree.first, tabKey),
    second: setActiveTab(tree.second, tabKey),
  };
}

// 更新分割比例
export function updateRatio(tree: LayoutNode, path: number[], newRatio: number): LayoutNode {
  if (path.length === 0) {
    if (tree.type === 'split') {
      return { ...tree, ratio: Math.min(80, Math.max(20, newRatio)) };
    }
    return tree;
  }
  if (tree.type === 'tabs') return tree;

  const [head, ...rest] = path;
  if (head === 0) {
    return { ...tree, first: updateRatio(tree.first, rest, newRatio) };
  }
  return { ...tree, second: updateRatio(tree.second, rest, newRatio) };
}

// 序列化布局到 JSON
export function serializeLayout(tree: LayoutNode | null): string | null {
  if (!tree) return null;
  return JSON.stringify(tree);
}

// 从 JSON 反序列化布局
export function deserializeLayout(json: string | null): LayoutNode | null {
  if (!json) return null;
  try {
    const parsed = JSON.parse(json);
    if (isValidLayoutNode(parsed)) return parsed;
    return null;
  } catch {
    return null;
  }
}

// 验证布局节点结构
function isValidLayoutNode(node: unknown): node is LayoutNode {
  if (!node || typeof node !== 'object') return false;
  const obj = node as Record<string, unknown>;
  if (obj.type === 'tabs') {
    return Array.isArray(obj.tabs) && typeof obj.activeTab === 'string';
  }
  if (obj.type === 'split') {
    return (
      (obj.direction === 'horizontal' || obj.direction === 'vertical') &&
      typeof obj.ratio === 'number' &&
      isValidLayoutNode(obj.first) &&
      isValidLayoutNode(obj.second)
    );
  }
  return false;
}

// 生成标签组 ID（用于 DOM 标识）
let groupIdCounter = 0;
const groupIdMap = new Map<TabGroupNode, string>();

export function getGroupId(node: TabGroupNode): string {
  let id = groupIdMap.get(node);
  if (!id) {
    id = `tabgroup_${++groupIdCounter}`;
    groupIdMap.set(node, id);
  }
  return id;
}

export function resetGroupIdCounter(): void {
  groupIdCounter = 0;
  groupIdMap.clear();
}
```

- [ ] **Step 2: 验证类型无误**

```bash
cd d:/UseWorkSpace/WorkspaceForGo/sat-telemetry-eval/frontend && npx tsc --noEmit --skipLibCheck
```

Expected: 无新增错误

---

### Task 3: DropOverlay 和 Resizer 基础组件

**Files:**
- Create: `frontend/src/modules/telemetry/components/DragSplit/DropOverlay.tsx`
- Create: `frontend/src/modules/telemetry/components/DragSplit/Resizer.tsx`

- [ ] **Step 1: 创建 DropOverlay.tsx**

```tsx
// frontend/src/modules/telemetry/components/DragSplit/DropOverlay.tsx
import React from 'react';
import type { DropPosition } from './types';

interface DropOverlayProps {
  position: DropPosition | null;
  containerRect: DOMRect | null;
}

const DropOverlay: React.FC<DropOverlayProps> = ({ position, containerRect }) => {
  if (!position || position === 'inner' || !containerRect) return null;

  const { width, height } = containerRect;
  const third = 1 / 3;

  let style: React.CSSProperties = {
    position: 'absolute',
    background: 'rgba(24, 144, 255, 0.15)',
    border: '2px dashed var(--ant-color-primary, #1890ff)',
    borderRadius: 4,
    pointerEvents: 'none',
    zIndex: 100,
    transition: 'all 0.15s ease',
  };

  switch (position) {
    case 'top':
      style = { ...style, top: 0, left: 0, width: '100%', height: `${third * 100}%` };
      break;
    case 'bottom':
      style = { ...style, bottom: 0, left: 0, width: '100%', height: `${third * 100}%` };
      break;
    case 'left':
      style = { ...style, top: 0, left: 0, width: `${third * 100}%`, height: '100%' };
      break;
    case 'right':
      style = { ...style, top: 0, right: 0, width: `${third * 100}%`, height: '100%' };
      break;
  }

  return <div style={style} />;
};

export default DropOverlay;
```

- [ ] **Step 2: 创建 Resizer.tsx**

```tsx
// frontend/src/modules/telemetry/components/DragSplit/Resizer.tsx
import React, { useCallback, useRef } from 'react';

interface ResizerProps {
  direction: 'horizontal' | 'vertical';
  onResize: (deltaPercent: number) => void;
}

const Resizer: React.FC<ResizerProps> = ({ direction, onResize }) => {
  const startRef = useRef<{ x: number; y: number }>({ x: 0, y: 0 });
  const isDraggingRef = useRef(false);

  const handleMouseDown = useCallback(
    (e: React.MouseEvent) => {
      e.preventDefault();
      isDraggingRef.current = true;
      startRef.current = { x: e.clientX, y: e.clientY };

      const handleMouseMove = (ev: MouseEvent) => {
        if (!isDraggingRef.current) return;
        const deltaX = ev.clientX - startRef.current.x;
        const deltaY = ev.clientY - startRef.current.y;
        // 转换为百分比变化（基于父容器尺寸）
        const parent = (e.target as HTMLElement).parentElement;
        if (!parent) return;
        const parentSize =
          direction === 'horizontal' ? parent.clientWidth : parent.clientHeight;
        const delta = direction === 'horizontal' ? deltaX : deltaY;
        const deltaPercent = (delta / parentSize) * 100;
        onResize(deltaPercent);
        startRef.current = { x: ev.clientX, y: ev.clientY };
      };

      const handleMouseUp = () => {
        isDraggingRef.current = false;
        document.removeEventListener('mousemove', handleMouseMove);
        document.removeEventListener('mouseup', handleMouseUp);
      };

      document.addEventListener('mousemove', handleMouseMove);
      document.addEventListener('mouseup', handleMouseUp);
    },
    [direction, onResize],
  );

  const isHorizontal = direction === 'horizontal';

  return (
    <div
      onMouseDown={handleMouseDown}
      style={{
        flexShrink: 0,
        background: 'transparent',
        border: '1px solid transparent',
        cursor: isHorizontal ? 'col-resize' : 'row-resize',
        width: isHorizontal ? 4 : '100%',
        height: isHorizontal ? '100%' : 4,
      }}
    />
  );
};

export default Resizer;
```

- [ ] **Step 3: 验证类型无误**

```bash
cd d:/UseWorkSpace/WorkspaceForGo/sat-telemetry-eval/frontend && npx tsc --noEmit --skipLibCheck
```

Expected: 无新增错误

---

### Task 4: TabPanel 标签组组件

**Files:**
- Create: `frontend/src/modules/telemetry/components/DragSplit/TabPanel.tsx`

- [ ] **Step 1: 创建 TabPanel.tsx**

```tsx
// frontend/src/modules/telemetry/components/DragSplit/TabPanel.tsx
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

      return 'inner'; // 中间区域默认为合并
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
                style={{ fontSize: 10, marginLeft: 4, opacity: 0.6 }}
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
```

- [ ] **Step 2: 验证类型无误**

```bash
cd d:/UseWorkSpace/WorkspaceForGo/sat-telemetry-eval/frontend && npx tsc --noEmit --skipLibCheck
```

Expected: 无新增错误

---

### Task 5: SplitPane 分割面板递归组件

**Files:**
- Create: `frontend/src/modules/telemetry/components/DragSplit/SplitPane.tsx`

- [ ] **Step 1: 创建 SplitPane.tsx**

```tsx
// frontend/src/modules/telemetry/components/DragSplit/SplitPane.tsx
import React, { useCallback } from 'react';
import type { LayoutNode, WindowConfig, DropPosition, DragState } from './types';
import type { SplitNode, TabGroupNode } from './types';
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
      }}
    >
      <div style={{ flex: `0 0 ${ratio * 100}%`, overflow: 'hidden' }}>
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
      <div style={{ flex: 1, overflow: 'hidden' }}>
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
```

- [ ] **Step 2: 验证类型无误**

```bash
cd d:/UseWorkSpace/WorkspaceForGo/sat-telemetry-eval/frontend && npx tsc --noEmit --skipLibCheck
```

Expected: 无新增错误

---

### Task 6: DragSplitContainer 容器层（核心）

**Files:**
- Create: `frontend/src/modules/telemetry/components/DragSplit/DragSplitContainer.tsx`

- [ ] **Step 1: 创建 DragSplitContainer.tsx**

```tsx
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
  splitPanel,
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
    useEffect(() => {
      const currentKeys = windows.map((w) => w.key).sort().join(',');
      if (currentKeys === prevWindowKeysRef.current) return;
      prevWindowKeysRef.current = currentKeys;

      if (windows.length === 0) {
        setLayout(null);
        return;
      }

      setLayout((prev) => {
        if (!prev) {
          // 创建初始布局：所有窗口放在一个标签组
          const initial: TabGroupNode = {
            type: 'tabs',
            tabs: windows.map((w) => w.key),
            activeTab: windows[0].key,
          };
          return initial;
        }

        // 找出新增和移除的窗口
        const existingKeys = new Set(collectTabKeys(prev));
        const newKeys = windows.map((w) => w.key);
        const addedKeys = newKeys.filter((k) => !existingKeys.has(k));
        const removedKeys = [...existingKeys].filter(
          (k) => !newKeys.includes(k),
        );

        let newLayout = prev;

        // 移除已不存在的窗口
        for (const key of removedKeys) {
          newLayout = removeTab(newLayout, key);
        }

        // 添加新窗口到第一个标签组
        for (const key of addedKeys) {
          const tabGroups = collectTabKeys(newLayout);
          if (tabGroups.length === 0) {
            newLayout = { type: 'tabs', tabs: [key], activeTab: key };
          } else {
            // 插入到第一个标签组
            const firstGroup = findFirstTabGroup(newLayout);
            if (firstGroup) {
              newLayout = insertTab(newLayout, key, getGroupId(firstGroup));
            }
          }
        }

        return newLayout;
      });
    }, [windows]);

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
        setLayout((prev) => (prev ? removeTab(prev, key) : null));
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
        setLayout((prev) => (prev ? removeTab(prev, tabKey) : null));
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
            // 拆分：从源移除，在目标位置创建新面板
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
      <div style={{ height: '100%', width: '100%' }}>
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
```

- [ ] **Step 2: 验证类型无误**

```bash
cd d:/UseWorkSpace/WorkspaceForGo/sat-telemetry-eval/frontend && npx tsc --noEmit --skipLibCheck
```

Expected: 无新增错误

---

### Task 7: 样式文件和导出

**Files:**
- Create: `frontend/src/modules/telemetry/components/DragSplit/styles.module.css`
- Modify: `frontend/src/modules/telemetry/components/DragSplit/index.ts`

- [ ] **Step 1: 创建 styles.module.css**

```css
/* frontend/src/modules/telemetry/components/DragSplit/styles.module.css */

.tabBar {
  padding: 4px 8px 0;
  height: 48px;
  background: var(--ant-color-bg-container);
  border-bottom: 1px solid var(--ant-color-border);
  border-radius: 8px 8px 0 0;
  overflow-x: auto;
  display: flex;
  align-items: center;
  gap: 8px;
}

.tab {
  display: flex;
  justify-content: space-between;
  align-items: center;
  min-width: 160px;
  height: 28px;
  padding: 0 8px;
  border: 1px solid var(--ant-color-border);
  border-radius: 4px;
  cursor: pointer;
  font-size: 12px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  transition: all 0.2s;
}

.tabActive {
  color: #fff;
  background: var(--ant-color-primary);
  border-color: var(--ant-color-primary);
}

.content {
  flex: 1;
  overflow: hidden;
  border-radius: 0 0 8px 8px;
  background: var(--ant-color-bg-container);
}

.resizer {
  background: transparent;
  border: 1px solid transparent;
  flex-shrink: 0;
}

.resizerHorizontal {
  width: 4px;
  cursor: col-resize;
}

.resizerVertical {
  height: 4px;
  cursor: row-resize;
}

.dropOverlay {
  position: absolute;
  background: rgba(24, 144, 255, 0.15);
  border: 2px dashed var(--ant-color-primary);
  border-radius: 4px;
  pointer-events: none;
  z-index: 100;
  transition: all 0.15s ease;
}

.placeholder {
  display: flex;
  justify-content: center;
  align-items: center;
  height: 100%;
  font-size: 12px;
  color: var(--ant-color-text-secondary);
}
```

- [ ] **Step 2: 更新 index.ts 完整导出**

```typescript
// frontend/src/modules/telemetry/components/DragSplit/index.ts
export { default as DragSplitContainer } from './DragSplitContainer';
export { default as SplitPane } from './SplitPane';
export { default as TabPanel } from './TabPanel';
export { default as Resizer } from './Resizer';
export { default as DropOverlay } from './DropOverlay';
export type {
  WindowConfig,
  DragSplitHandle,
  LayoutNode,
  SplitNode,
  TabGroupNode,
  DropPosition,
  DragState,
} from './types';
```

---

### Task 8: 集成到 TelemetryPage，修改 PackageList 和 Store

**Files:**
- Modify: `frontend/src/modules/telemetry/store.ts`
- Modify: `frontend/src/modules/telemetry/components/PackageList.tsx`
- Modify: `frontend/src/modules/telemetry/pages/TelemetryPage.tsx`

- [ ] **Step 1: 修改 store.ts — 替换 mosaicLayout 为 dragSplitLayout + refreshCounter**

在 `store.ts` 中：
1. 移除 `import type { MosaicNode } from 'react-mosaic-component'`
2. 移除 `mosaicLayout`、`setMosaicLayout`、`removeMosaicWindow`
3. 新增 `dragSplitLayout`、`setDragSplitLayout`、`refreshCounter`、`incrementRefreshCounter`

```typescript
// store.ts 新增部分
import type { LayoutNode } from './components/DragSplit/types';

interface TelemetryState {
  // ... 现有字段保留
  dragSplitLayout: LayoutNode | null;
  setDragSplitLayout: (layout: LayoutNode | null) => void;
  refreshCounter: number;
  incrementRefreshCounter: () => void;
}

// 在 create 中添加：
dragSplitLayout: null,
setDragSplitLayout: (layout) => set({ dragSplitLayout: layout }),
refreshCounter: 0,
incrementRefreshCounter: () => set((s) => ({ refreshCounter: s.refreshCounter + 1 })),
```

- [ ] **Step 2: 修改 PackageList.tsx — 移除 draggable，添加已选中激活逻辑**

移除 `draggable` 和 `onDragStart` 相关代码。修改 `handleClick`：
- 已选中 → 派发 `CustomEvent('telemetry:activate-tab', { detail: { pkgCode } })` 激活窗口
- 未选中 → 添加到 selectedPackages（逻辑不变）

```tsx
// PackageList.tsx 关键改动

// 移除 handleDragStart 函数
// 移除 draggable 和 onDragStart 属性

// 修改 handleClick：
const handleClick = useCallback(
  (item: PackageGroup, sysCode: string) => {
    const currentPackages = useTelemetryStore.getState().selectedPackages;
    const isSelected = currentPackages.some((g) =>
      g.packageGroups.some((p) => p.pkgCode === item.pkgCode),
    );

    if (isSelected) {
      // 已选中，激活对应窗口
      window.dispatchEvent(
        new CustomEvent('telemetry:activate-tab', {
          detail: { pkgCode: item.pkgCode },
        }),
      );
      return;
    }

    // 未选中，添加到选中列表（逻辑不变）
    const existingGroup = currentPackages.find((g) => g.sysCode === sysCode);
    let newPackages: ParamGroupRes[];
    if (existingGroup) {
      newPackages = currentPackages.map((g) =>
        g.sysCode === sysCode
          ? { ...g, packageGroups: [...g.packageGroups, item] }
          : g,
      );
    } else {
      newPackages = [...currentPackages, { sysCode, packageGroups: [item] }];
    }
    onSelectionChange(newPackages);
  },
  [onSelectionChange],
);
```

- [ ] **Step 3: 修改 TelemetryPage.tsx — 集成 DragSplitContainer**

替换 `MosaicContainer` 为 `DragSplitContainer`：

```tsx
// TelemetryPage.tsx 关键改动

import { DragSplitContainer } from '../components/DragSplit';
import type { DragSplitHandle, WindowConfig } from '../components/DragSplit';

// 在组件内：
const dragSplitRef = useRef<DragSplitHandle>(null);

// 从 selectedPackages 构建 windowConfigs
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

// 监听 PackageList 的激活事件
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

// 处理拖拽/resize 后刷新
const refreshAllWindows = useCallback(() => {
  useTelemetryStore.getState().incrementRefreshCounter();
}, []);

// 替换 JSX 中的 MosaicContainer：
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
```

- [ ] **Step 4: 验证类型无误**

```bash
cd d:/UseWorkSpace/WorkspaceForGo/sat-telemetry-eval/frontend && npx tsc --noEmit --skipLibCheck
```

Expected: 无新增错误

---

### Task 9: 清理旧代码和依赖

**Files:**
- Delete: `frontend/src/modules/telemetry/components/MosaicContainer.tsx`
- Delete: `frontend/src/modules/telemetry/utils/patch-dnd-backend.ts` (如存在)
- Delete: `frontend/src/modules/telemetry/utils/invariant-patch.ts` (如存在)
- Modify: `frontend/config/config.ts` — 移除 react-dnd alias 补丁
- Modify: `frontend/package.json` — 移除 react-mosaic-component 依赖

- [ ] **Step 1: 删除 MosaicContainer.tsx**

```bash
rm "d:/UseWorkSpace/WorkspaceForGo/sat-telemetry-eval/frontend/src/modules/telemetry/components/MosaicContainer.tsx"
```

- [ ] **Step 2: 删除猴子补丁文件（如存在）**

```bash
rm -f "d:/UseWorkSpace/WorkspaceForGo/sat-telemetry-eval/frontend/src/modules/telemetry/utils/patch-dnd-backend.ts"
rm -f "d:/UseWorkSpace/WorkspaceForGo/sat-telemetry-eval/frontend/src/modules/telemetry/utils/invariant-patch.ts"
```

- [ ] **Step 3: 修改 config.ts 移除 react-dnd alias**

检查 `frontend/config/config.ts` 中是否有 `alias` 配置包含 `react-dnd` 或 `react-dnd-html5-backend`，如有则移除。

- [ ] **Step 4: 移除 react-mosaic-component 依赖**

```bash
cd d:/UseWorkSpace/WorkspaceForGo/sat-telemetry-eval/frontend && npm uninstall react-mosaic-component
```

- [ ] **Step 5: 最终类型检查**

```bash
cd d:/UseWorkSpace/WorkspaceForGo/sat-telemetry-eval/frontend && npx tsc --noEmit --skipLibCheck
```

Expected: 无错误

- [ ] **Step 6: 启动开发服务器验证**

```bash
cd d:/UseWorkSpace/WorkspaceForGo/sat-telemetry-eval/frontend && npm run dev
```

验证项：
1. 点击参数包 → 右侧创建窗口
2. 标签页切换正常
3. 拖拽标签到标签栏 → 合并
4. 拖拽标签到内容区四方向 → 拆分
5. 分割条调整大小（20%-80%）
6. 关闭窗口 → PackageList 同步取消选中
7. 点击已选中包 → 激活窗口
8. 空状态显示占位
9. 刷新页面 → 布局恢复

# AIT 多星遥测拖拽窗口功能设计

## 概述

复刻原项目 `aitMultipleRealTimeTelemetry` 的 `vue-drag-split` 多窗口拖拽功能，在 React 中自研一套数据驱动的标签页式分栏组件（`DragSplit`），替代当前项目的 `react-mosaic-component`，实现参数包拖拽排列、拆分、合并、关闭的完整交互。

## 技术栈

- **当前项目**: React 18 + Zustand + Ant Design 5 + TypeScript + UmiJS Max
- **原项目**: Vue 3 + Pinia + Element Plus + vue-drag-split v0.0.5
- **移除依赖**: `react-mosaic-component`（及其 react-dnd 猴子补丁）
- **无新增第三方依赖**：自研 DragSplit 组件

## 架构设计

```
┌─────────────────────────────────────────────────────────────┐
│                    TelemetryPage                             │
│  ┌──────────────┐  ┌─────────────────────────────────────┐  │
│  │ PackageList   │  │ DragSplitContainer                   │  │
│  │ (左侧280px)   │  │                                     │  │
│  │              │  │  ┌─标签栏─┐ ┌─标签栏─────────────┐   │  │
│  │  [系统分类]   │  │  │ 包A ✓ │ │ 包C   │ 包D ✓  │   │  │
│  │    ├─ 包A ✓  │──▶│  ├───────┤ ├───────┴────────┤   │  │
│  │    ├─ 包C ✓  │  │  │Realtime│ │ Realtime Window │   │  │
│  │    └─ 包D ✓  │  │  │Window  │ │ (包D激活)       │   │  │
│  │              │  │  └────────┘ └─────────────────┘   │  │
│  └──────────────┘  └─────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────┘
```

## 数据结构设计

### 布局树节点

```typescript
// 布局节点类型 — 表示整个嵌套分割布局
type LayoutNode = SplitNode | TabGroupNode;

// 分割面板节点
interface SplitNode {
  type: 'split';
  direction: 'horizontal' | 'vertical';  // 水平分割(左右) 或 垂直分割(上下)
  ratio: number;                          // 左/上面板占比 (20-80)
  first: LayoutNode;                      // 左/上面板
  second: LayoutNode;                     // 右/下面板
}

// 标签组节点（叶子节点）
interface TabGroupNode {
  type: 'tabs';
  tabs: string[];           // 窗口 key 列表（pkgCode）
  activeTab: string;        // 当前激活的标签 key
}
```

**布局树示例**：
```
SplitNode(horizontal, 50%/50%)
├── TabGroupNode([包A, 包B], activeTab=包A)   ← 左侧面板，两个标签
└── SplitNode(vertical, 60%/40%)
    ├── TabGroupNode([包C], activeTab=包C)     ← 右上
    └── TabGroupNode([包D], activeTab=包D)     ← 右下
```

### 窗口配置

```typescript
// 窗口配置（由外部传入，对应一个参数包）
interface WindowConfig {
  key: string;       // 唯一标识（pkgCode）
  label: string;     // 标签显示文本
  value?: string;    // 业务关联值
}
```

### 树操作函数

独立模块 `tree-operations.ts`，纯函数，无副作用：

| 函数 | 签名 | 说明 |
|------|------|------|
| `insertTab` | `(tree, tabKey, targetGroupId) => LayoutNode` | 在指定标签组中添加标签 |
| `removeTab` | `(tree, tabKey) => LayoutNode` | 移除标签，空组自动清理并扁平化 |
| `moveTab` | `(tree, tabKey, targetGroupId) => LayoutNode` | 移动标签到目标组（合并） |
| `splitPanel` | `(tree, tabKey, direction, newTabKey) => LayoutNode` | 将标签拆分到新面板 |
| `flattenTree` | `(tree) => LayoutNode` | 合并只有一个子节点的 SplitNode |
| `collectTabKeys` | `(tree) => string[]` | 收集所有叶子标签 key |
| `findTabGroup` | `(tree, tabKey) => TabGroupNode \| null` | 查找标签所在的标签组 |

## 组件设计

### 1. DragSplitContainer（容器层 — 对外接口）

**路径**: `frontend/src/modules/telemetry/components/DragSplit/DragSplitContainer.tsx`

**Props**:
```typescript
interface DragSplitContainerProps {
  windows: WindowConfig[];                            // 窗口列表
  activeKey: string;                                  // 当前激活标签 key
  onActiveKeyChange: (key: string) => void;           // 激活变更回调
  onWindowsChange: (windows: WindowConfig[]) => void; // 窗口列表变更回调
  onCloseWindow: (win: WindowConfig) => void;         // 关闭回调
  onResize?: () => void;                              // resize 回调
  onDragEnd?: () => void;                             // 拖拽结束回调
  renderTab: (win: WindowConfig) => React.ReactNode;  // 标签渲染
  renderContent: (win: WindowConfig) => React.ReactNode; // 内容渲染
  placeholder?: React.ReactNode;                      // 空状态占位
}
```

**暴露方法**（`React.forwardRef` + `useImperativeHandle`）：
```typescript
interface DragSplitHandle {
  newWindow: (config?: WindowConfig) => void;  // 创建新窗口
  closeWindow: (key: string) => void;          // 关闭指定窗口
  activeTab: (key: string) => void;            // 激活指定标签
}
```

**职责**：
- 管理布局树状态 (`LayoutNode | null`)
- 拖拽状态管理（`dragSourceKey`、`dropTargetGroupId`、`dropPosition`）
- 从 `windows` prop 同步到布局树（新增/移除窗口）
- 布局持久化到 localStorage（key: `telemetry_drag_split_layout`）
- 暴露 `newWindow` / `closeWindow` / `activeTab` 方法供外部调用

### 2. SplitPane（分割面板递归组件）

**路径**: `frontend/src/modules/telemetry/components/DragSplit/SplitPane.tsx`

**职责**：
- 递归渲染 `SplitNode`
- 渲染分割条（`Resizer`）
- 根据 `direction` 选择横向或纵向 flex 布局
- 分割条拖拽调整 `ratio`

### 3. TabPanel（标签组组件）

**路径**: `frontend/src/modules/telemetry/components/DragSplit/TabPanel.tsx`

**职责**：
- 渲染标签栏（标签可拖拽）
- 渲染内容区（显示 `activeTab` 对应的内容）
- 标签栏作为 drop target（接收 `inner` 放置 — 标签移动/合并）
- 内容区作为 drop target（接收 `top/bottom/left/right` 放置 — 拆分）
- 标签点击切换 activeTab
- 标签关闭按钮

### 4. Resizer（分割条组件）

**路径**: `frontend/src/modules/telemetry/components/DragSplit/Resizer.tsx`

**职责**：
- 渲染可拖拽的分割条
- 鼠标拖拽计算百分比（约束 20%~80%）
- 触发 `onResize` 回调

### 5. DropOverlay（拖拽放置指示遮罩）

**路径**: `frontend/src/modules/telemetry/components/DragSplit/DropOverlay.tsx`

**职责**：
- 拖拽时在目标区域显示半透明遮罩
- 根据 `dropPosition` 计算遮罩位置和大小

### 文件结构

```
frontend/src/modules/telemetry/components/DragSplit/
├── DragSplitContainer.tsx   -- 容器层（对外接口 + 状态管理）
├── SplitPane.tsx            -- 分割面板递归组件
├── TabPanel.tsx             -- 标签组组件
├── Resizer.tsx              -- 分割条组件
├── DropOverlay.tsx          -- 拖拽放置指示遮罩
├── types.ts                 -- 类型定义
├── tree-operations.ts       -- 树操作函数（纯函数）
├── constants.ts             -- 常量（最小比例、方向枚举等）
├── styles.module.css        -- 样式
└── index.ts                 -- 导出
```

## 拖拽交互逻辑

完全复刻 vue-drag-split 的三阶段拖拽模型。

### 阶段一：dragstart

```
用户开始拖拽标签
  → 记录 dragSourceKey（被拖拽的标签 key）
  → 记录 sourceGroupId（来源标签组 ID）
  → 设置 dataTransfer.effectAllowed = 'move'
```

### 阶段二：dragover（判定放置意图）

持续检测鼠标位置，判定 `dropPosition`：

```
┌─────────────────────────────────────┐
│  标签栏 (Tab Bar)  ← "inner"        │
├─────────────────────────────────────┤
│           │                         │
│  "left"   │  内容区中间  │  "right" │
│  (左1/3)  │  (无操作)    │  (右1/3) │
│           │              │          │
├───────────┼──────────────┼──────────┤
│           │  "bottom"    │          │
│           │  (下1/3)     │          │
└───────────┴──────────────┴──────────┘
```

| dropPosition | 触发条件 | 树操作 |
|-------------|---------|--------|
| `inner` | 拖到标签栏上 | `moveTab` — 标签移动到该标签组 |
| `top` | 内容区上 1/3 | `splitPanel(direction='vertical')` — 新面板在上 |
| `bottom` | 内容区下 1/3 | `splitPanel(direction='vertical')` — 新面板在下 |
| `left` | 内容区左 1/3 | `splitPanel(direction='horizontal')` — 新面板在左 |
| `right` | 内容区右 1/3 | `splitPanel(direction='horizontal')` — 新面板在右 |

拖拽时显示 `DropOverlay` 遮罩指示放置区域。

### 阶段三：drop（执行操作）

```
drop 事件触发
  → 根据 dropPosition 执行树操作
  → flattenTree 清理空节点
  → 更新布局树状态
  → 触发 onDragEnd 回调
  → refreshCounter 递增
```

### resize 分割条

```
mousedown on Resizer
  → 记录 startX/startY 和 startRatio
mousemove
  → 计算新百分比（约束 20%~80%）
  → 更新 SplitNode.ratio
mouseup
  → 结束拖拽
  → 触发 onResize 回调
```

## 数据流

```
PackageList 点击参数包 (未选中)
    ↓
setSelectedPackages([...prev, newPkg])
    ↓
DragSplitContainer 接收 windows prop
    ↓
useEffect 检测新增窗口 → insertTab 到布局树
    ↓
SplitPane 递归渲染 → TabPanel 渲染标签和内容
    ↓
每个 TabPanel 内 RealtimeWindow 显示实时数据
```

```
标签拖拽到另一面板标签栏 (inner)
    ↓
moveTab(tree, dragKey, targetGroupId)
    ↓
源 TabGroup 变空 → flattenTree 移除空节点
    ↓
更新布局树 + onDragEnd 回调
    ↓
refreshCounter 递增 → RealtimeWindow 重渲染
```

```
窗口关闭按钮点击
    ↓
removeTab(tree, tabKey) → 布局树更新
    ↓
onCloseWindow(win) → TelemetryPage 更新 selectedPackages
    ↓
PackageList 监听 store 变化 → 取消对应选中态
```

## 集成方案

### 文件变更清单

| 文件 | 操作 | 说明 |
|------|------|------|
| `components/DragSplit/` (目录) | **新增** | 自研拖拽分栏组件（8 个文件） |
| `components/MosaicContainer.tsx` | **删除** | 替换为 DragSplitContainer |
| `components/PackageList.tsx` | **修改** | 移除 draggable/dragStart，改为纯点击交互 |
| `pages/TelemetryPage.tsx` | **修改** | 集成 DragSplitContainer，移除原生 DnD |
| `store.ts` | **修改** | 替换 mosaicLayout 为 dragSplitLayout + refreshCounter |
| `config/config.ts` | **修改** | 移除 react-dnd alias 补丁 |
| `utils/patch-dnd-backend.ts` | **删除** | 不再需要 |
| `utils/invariant-patch.ts` | **删除** | 不再需要 |
| `package.json` | **修改** | 移除 react-mosaic-component 依赖 |

### TelemetryPage 改造

```tsx
// 替换前
<MosaicContainer
  packages={selectedPackages}
  onRemovePackage={handleRemovePackage}
  onAddPackage={handleAddPackage}
/>

// 替换后
<DragSplitContainer
  ref={dragSplitRef}
  windows={windowConfigs}
  activeKey={activeTabKey}
  onActiveKeyChange={setActiveTabKey}
  onWindowsChange={handleWindowsChange}
  onCloseWindow={handleCloseWindow}
  onResize={refreshAllWindows}
  onDragEnd={refreshAllWindows}
  renderTab={(win) => <span>{win.label}</span>}
  renderContent={(win) => (
    <RealtimeWindow
      packageId={...}
      satelliteId={...}
      pkgCode={win.key}
    />
  )}
  placeholder={<span>点击遥测包新增窗口</span>}
/>
```

### PackageList 改造

移除 `draggable` 和 `onDragStart`，改为纯点击交互：
- **点击未选中** → 添加到 `selectedPackages`（DragSplitContainer 自动创建窗口）
- **点击已选中** → 通过 ref 调用 `dragSplitRef.current.activeTab(pkgCode)` 激活窗口
- **关闭窗口** → 通过 store 事件同步取消 PackageList 选中态

### Store 改造

```typescript
interface TelemetryState {
  // 替换
  dragSplitLayout: LayoutNode | null;   // 替代 mosaicLayout
  setDragSplitLayout: (layout: LayoutNode | null) => void;
  refreshCounter: number;
  incrementRefreshCounter: () => void;
}
```

### 布局持久化

localStorage key: `telemetry_drag_split_layout`
存储: JSON 序列化的 `LayoutNode` 树结构

## 样式设计

完全复刻原项目视觉风格，使用 antd 5 CSS 变量：

```css
/* 标签栏容器 */
.drag-split-label-wrapper {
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

/* 单个标签 */
.drag-split-tab {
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

/* 激活标签 */
.drag-split-tab.active {
  color: #fff;
  background: var(--ant-color-primary);
  border-color: var(--ant-color-primary);
}

/* 内容区 */
.drag-split-content-wrapper {
  flex: 1;
  overflow: hidden;
  border-radius: 0 0 8px 8px;
  background: var(--ant-color-bg-container);
}

/* 分割条 */
.drag-split-resizer {
  background: transparent;
  border: 1px solid transparent;
  flex-shrink: 0;
}

.drag-split-resizer.horizontal { width: 4px; cursor: col-resize; }
.drag-split-resizer.vertical { height: 4px; cursor: row-resize; }

/* 拖拽放置遮罩 */
.drag-split-drop-overlay {
  position: absolute;
  background: rgba(24, 144, 255, 0.15);
  border: 2px dashed var(--ant-color-primary);
  border-radius: 4px;
  pointer-events: none;
  z-index: 100;
  transition: all 0.15s ease;
}

/* 占位符 */
.drag-split-placeholder {
  display: flex;
  justify-content: center;
  align-items: center;
  height: 100%;
  font-size: 12px;
  color: var(--ant-color-text-secondary);
}
```

## 验收标准

| # | 验收项 | 说明 |
|---|--------|------|
| 1 | 点击参数包创建窗口 | 左侧 PackageList 点击 → 右侧 DragSplit 出现对应窗口 |
| 2 | 标签页切换 | 多标签时点击标签切换内容显示 |
| 3 | 标签拖拽合并 | 拖拽标签到另一个面板的标签栏 → 合并为多标签组 |
| 4 | 标签拖拽拆分 | 拖拽标签到内容区四方向 → 拆分出新面板 |
| 5 | 分割条调整大小 | 拖拽分割条调整面板比例（20%~80%） |
| 6 | 关闭窗口 | 点击关闭按钮 → 移除窗口 + PackageList 同步取消选中 |
| 7 | 点击已选中包激活窗口 | 点击已选中的参数包 → 对应窗口标签激活 |
| 8 | 空状态占位 | 无窗口时显示 "点击遥测包新增窗口" |
| 9 | 布局持久化 | 刷新页面后恢复之前的窗口布局 |
| 10 | refreshCounter | 拖拽/resize/关闭后 RealtimeWindow 正确重渲染 |
| 11 | 移除 react-dnd 依赖 | 无猴子补丁文件，控制台无 DnD 冲突警告 |
| 12 | 与原项目交互一致 | 整体交互体验与 vue-drag-split 版本一致 |

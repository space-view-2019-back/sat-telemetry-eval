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

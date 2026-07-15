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
    if (newTabs.length === 0) return { ...tree, tabs: [], activeTab: '' };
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

  const remainingKeys = collectTabKeys(withoutTab);
  if (remainingKeys.length === 0) return newTabGroup;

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

# 实施计划：AIT多星遥测 type=2 数据处理对齐 Vue

## 概述

React 版本的 AIT 多星遥测页面已实现了 type=2 WebSocket 数据的核心处理逻辑（`useAITWebSocket.ts`、`store.ts`），但在**数据回显**层面与 Vue 版本存在 3 处差异。本计划聚焦于将回显行为完全对齐 Vue 参考实现。

## 架构决策

- **全局 zustand 架构保持不变**：Vue 用组件局部 ref，React 用全局 zustand。这是框架差异导致的合理设计，无需改变。问题通过"打开窗口时重置该包数据"解决。
- **FlashText 组件复用**：已有 [FlashText.tsx](frontend/src/modules/telemetry/components/FlashText.tsx)，直接使用。
- **最小改动原则**：只改与回显直接相关的代码，不动 WebSocket 连接、订阅逻辑等无关部分。

## 任务列表

### Phase 1：FlashText 回显（问题1）

- [ ] **Task 1**：在 WindowContent 单元格渲染中使用 FlashText
  - 文件：[WindowContent.tsx:179-195](frontend/src/modules/telemetry/components/WindowContent.tsx#L179-L195)
  - 修改：`return <span>{value}</span>` → value.length >= 2 时用 `<FlashText value={value} title={value} />`
  - 依赖：无
  - 范围：S（1 文件）

### Phase 2：数据残留修复（问题2）

- [ ] **Task 2**：在 store 中新增 resetPackageData action
  - 文件：[store.ts](frontend/src/modules/telemetry/store.ts)
  - 新增：`resetPackageData(paramIds: string[])` — 将指定 paramId 重置为 `{ paramValue: '-', rawValue: '' }`
  - 依赖：无
  - 范围：S（1 文件）

- [ ] **Task 3**：WindowContent 挂载时调用 resetPackageData
  - 文件：[WindowContent.tsx](frontend/src/modules/telemetry/components/WindowContent.tsx)
  - 修改：在 `useEffect([tableData])` 中，强制将当前包所有 paramId 重置为 `-`（覆盖旧数据），而非仅填充不存在的 key
  - 依赖：Task 2
  - 范围：S（1 文件）

### Phase 3：初始化时机修复（问题3）

- [ ] **Task 4**：将 dataMap 初始化从 useEffect 改为 useLayoutEffect
  - 文件：[WindowContent.tsx](frontend/src/modules/telemetry/components/WindowContent.tsx)
  - 修改：`useEffect` → `useLayoutEffect`，确保在 DOM 绘制前完成 dataMap 初始化，消除首帧空白
  - 依赖：Task 3
  - 范围：XS（1 文件，改一行）

## Checkpoint：全部完成

- [ ] TypeScript 编译无报错
- [ ] 手动验证：打开遥测包，参数值变化时有蓝色闪烁效果
- [ ] 手动验证：关闭再重新打开包，参数值先显示 `-` 再更新为实时值
- [ ] 手动验证：切换遥测类型（实时/延时），数据清空后重新加载正常

## 风险

| 风险 | 影响 | 缓解 |
|------|------|------|
| FlashText 频繁重渲染影响性能 | 低 | 虚拟表格已限制可见行数，FlashText 开销可控 |
| useLayoutEffect 在大数据量时阻塞渲染 | 低 | 仅初始化阶段执行一次，后续由 WS 驱动 |

## 不在本次范围内

- WebSocket 连接/重连逻辑（已正确实现）
- 订阅消息发送逻辑（已正确实现）
- 列配置 / 列宽调整
- 监视面板 / 帧中断相关逻辑

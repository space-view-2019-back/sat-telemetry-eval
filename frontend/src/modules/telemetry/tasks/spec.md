# Spec: AIT多星遥测 type=2 数据回显对齐 Vue

## Objective

将 React 版 AIT多星遥测页面的数据回显行为与 Vue 参考实现完全对齐。核心 WS 消息处理（`useAITWebSocket.ts`）已正确实现 type=2 数据的接收和存储，本次变更聚焦于**显示层**的 3 处差异修复。

## 变更规格

### 变更 1：FlashText 闪烁效果

**目标：** 参数值变化时，单元格短暂高亮后渐隐（对齐 Vue `useTableColumns.ts:135-142`）

**当前行为：**
```tsx
// WindowContent.tsx:194
return <span title={value}>{value}</span>;
```

**目标行为：**
```tsx
// 对齐 Vue: value.length >= 2 时用 FlashText，否则用 span
if (value.length < 2) {
  return <span title={value}>{value}</span>;
}
return <FlashText value={value} title={value} />;
```

**验收标准：**
- [ ] 参数值更新时，单元格文字背景短暂变蓝（~600ms）后恢复透明
- [ ] 值为 `-` 或单字符时不触发闪烁

---

### 变更 2：dataMap 数据残留修复

**目标：** 重新打开已关闭的遥测包时，参数值先显示 `-` 再更新为实时值（对齐 Vue 组件卸载自动清理行为）

**当前行为：**
```tsx
// WindowContent.tsx:111-123 — 仅填充不存在的 key，旧数据被保留
for (const pid of Object.values(row.paramIdMap)) {
  if (!dataMap[pid]) {  // ← 跳过已存在的（可能是旧数据）
    defaults[pid] = { paramValue: '-', rawValue: '' };
  }
}
```

**目标行为：**
```tsx
// 强制覆盖所有当前包的 paramId，消除旧数据
const allParamIds = tableData.flatMap(row => Object.values(row.paramIdMap));
resetPackageData(allParamIds);  // store action: 批量设为 { paramValue: '-', rawValue: '' }
```

**store.ts 新增：**
```ts
// interface
resetPackageData: (paramIds: string[]) => void;

// implementation
resetPackageData: (paramIds) =>
  set((state) => {
    const newDataMap = { ...state.dataMap };
    for (const id of paramIds) {
      newDataMap[id] = { paramValue: '-', rawValue: '' };
    }
    return { dataMap: newDataMap };
  }),
```

**验收标准：**
- [ ] 关闭遥测包再重新打开，参数列先全部显示 `-`，WS 数据到达后逐行更新为实际值
- [ ] 不影响其他已打开窗口的数据显示

---

### 变更 3：初始化时机修复

**目标：** 消除首帧空白闪烁（对齐 Vue `watch({immediate:true})` 行为）

**当前行为：**
```tsx
useEffect(() => {
  // dataMap 初始化...
}, [tableData]); // ← 首次渲染后才执行，首帧可能空白
```

**目标行为：**
```tsx
useLayoutEffect(() => {
  // dataMap 初始化...
}, [tableData]); // ← DOM 绘制前执行，用户看不到空白帧
```

**验收标准：**
- [ ] 打开遥测包后，参数列直接显示 `-`，无空白闪烁

---

## 技术栈

- React 19 + TypeScript
- zustand（全局状态管理）
- Ant Design Table（虚拟滚动模式）
- FlashText 组件（已存在）

## 命令

```bash
Build:  cd frontend && npm run build
TypeCheck: cd frontend && npx tsc --noEmit
Dev:    cd frontend && npm run dev
```

## 文件清单

| 文件 | 变更类型 | 说明 |
|------|---------|------|
| `frontend/src/modules/telemetry/components/WindowContent.tsx` | 修改 | FlashText + useLayoutEffect + 强制重置 |
| `frontend/src/modules/telemetry/store.ts` | 修改 | 新增 resetPackageData action |
| `frontend/src/modules/telemetry/hooks/useAITWebSocket.ts` | **不改** | type=2 处理已正确 |
| `frontend/src/modules/telemetry/components/FlashText.tsx` | **不改** | 已存在，直接使用 |

## 边界

- **Always：** 只改与回显直接相关的代码
- **Never：** 不修改 WebSocket 连接/订阅逻辑、不修改 watch/effect 的无关选项
- **Never：** 不重构现有架构（zustand 全局 vs Vue 局部 ref 是合理的框架差异）

## 成功标准

1. TypeScript 编译无错误（`npx tsc --noEmit`）
2. 打开遥测包：参数列立即显示 `-`（无空白帧）
3. WS 数据到达：参数值更新时有蓝色闪烁效果
4. 关闭再打开包：参数先重置为 `-`，再显示新数据
5. 切换实时/延时：数据清空后重新加载正常

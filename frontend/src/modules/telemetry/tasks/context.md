# 上下文配置：AIT多星遥测 type=2 数据回显对齐

## 实现前必读文件（按顺序）

### 1. 修改目标文件
- `frontend/src/modules/telemetry/components/WindowContent.tsx` — 主要修改
- `frontend/src/modules/telemetry/store.ts` — 新增 resetPackageData action

### 2. 参考接口（只读）
- `frontend/src/modules/telemetry/components/FlashText.tsx` — props: `{value, title?, className?}`

### 3. Vue 参考代码（只读，对齐目标）
- `h:/proCode/H5-SpaceFusion/.../hooks/useTableColumns.ts:117-142` — FlashText 用法
- `h:/proCode/H5-SpaceFusion/.../hooks/useTableData.ts:59-74` — dataMap 初始化

## 实现上下文摘要

```
TASK: 对齐 AIT多星遥测 type=2 数据回显与 Vue 实现

FILES TO MODIFY:
1. WindowContent.tsx — 3处修改：
   - 引入 FlashText，单元格 value.length >= 2 时用它渲染
   - useEffect → useLayoutEffect（消除首帧闪烁）
   - 初始化逻辑改为强制覆盖所有 paramId 为 '-'（消除旧数据残留）

2. store.ts — 1处新增：
   - resetPackageData(paramIds: string[]) action

CONSTRAINTS:
- 不改 useAITWebSocket.ts（type=2 处理已正确）
- 不改 FlashText.tsx（已存在）
- 最小改动原则，不碰无关代码
```

## 已加载到上下文的关键代码片段

### Vue FlashText 用法（useTableColumns.ts:135-142）
```ts
if (value.length < 2) {
  return h('span', { title: value }, value)
}
return h(FlashText, { value, title: value })
```

### Vue dataMap 初始化（useTableData.ts:59-74）
```ts
watch([() => props.tableData.value], () => {
  props.tableData.value.forEach((i) => {
    Object.values(i.paramIdMap).forEach((valKey) => {
      dataMap.value[valKey] = { paramValue: '-', rawValue: '' }
    })
  })
}, { immediate: true })
```

### React FlashText props（FlashText.tsx）
```ts
interface FlashTextProps {
  value: string;
  title?: string;
  className?: string;
}
```

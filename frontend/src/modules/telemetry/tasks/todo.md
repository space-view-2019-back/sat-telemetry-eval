# 任务清单：AIT多星遥测 type=2 数据处理对齐 Vue

## Phase 1：FlashText 回显

- [ ] **Task 1**：WindowContent 单元格引入 FlashText 组件
  - [ ] 在文件顶部 import FlashText
  - [ ] 修改卫星列 cell render：`value.length >= 2` 时 `<FlashText value={value} title={value} />`，否则 `<span>{value}</span>`
  - [ ] TypeScript 编译通过

## Phase 2：数据残留修复

- [ ] **Task 2**：store 新增 resetPackageData action
  - [ ] 在 TelemetryState interface 中声明 `resetPackageData: (paramIds: string[]) => void`
  - [ ] 实现：将指定 paramId 批量设为 `{ paramValue: '-', rawValue: '' }`

- [ ] **Task 3**：WindowContent 挂载时重置当前包数据
  - [ ] import `resetPackageData`
  - [ ] 修改 `useEffect([tableData])` 逻辑：强制覆盖所有 paramId 为 `-`（不再跳过已存在的 key）

## Phase 3：初始化时机

- [ ] **Task 4**：useEffect → useLayoutEffect
  - [ ] 将 Task 3 中的 `useEffect` 改为 `useLayoutEffect`
  - [ ] import 中补充 `useLayoutEffect`

## 验证

- [ ] `npm run build` 无 TypeScript 错误
- [ ] 手动：打开遥测包，参数值变化有蓝色闪烁
- [ ] 手动：关闭再打开包，参数先显示 `-` 再刷新为实时值
- [ ] 手动：切换实时/延时，数据清空重新加载正常

# 遥测参数判读实现概述

本文说明每日遥测报告（`dailyreport`）模块中参数规则的判读流程，以及如何在配置库中维护算法脚本。

## 判读流程

```mermaid
flowchart LR
    A[读取配置勾选项] --> B[查询规则详情]
    B --> C[GetAlgorithms 加载算法脚本]
    C --> D[按 AlgorithmGUID 映射 AlgorithmFun]
    D --> E[同步执行每条规则]
    E --> F{脚本结果}
    F -->|通过| G[passedCnt++]
    F -->|失败/异常| H[failedCnt++]
    G --> I[汇总 status 与摘要]
    H --> I
    I --> J[finishRun 落库]
```

### 步骤说明

1. **获取规则**：从 PostgreSQL 读取 `daily_report_config_item` 勾选项，经 `judge.GetParamRulesByItemGUIDs` 拉取 SQL Server 中的 `B_JUDGE_ITEM` 聚合信息（含 `VALUE01`～`VALUE20`、`AlgorithmGUID`）。
2. **加载算法**：调用 `judge.GetAlgorithms()`，将 `B_ALGORITHM` 中 `AlgorithmFun` 非空的记录映射为 `map[AlgorithmGUID]string`。
   - **注意**：`ALGORITHM_FUN` 在配置库中通常是 **legacy 函数名**（如 `LNSRangeCheck`），不是 JS 源码；系统会路由到 Go 内置算法执行器。
   - 若字段内容为 JS 源码（含 `function`/`var`/`return` 等），则仍由 goja 执行。
3. **编译执行**：
   - 使用 `goja.Compile("algorithm.js", AlgorithmFun, false)` 编译脚本；
   - 创建独立 `goja.Runtime`，注入 `rule.Values`（键名如 `VALUE01`、`VALUE02`）；
   - 运行脚本；无异常且未设置 `result` 时默认 **通过**；若脚本设置 `var result = true/false`，则读取布尔值。
4. **统计结果**：维护 `passedCnt`、`failedCnt`；缺失算法记 `Warn` 并计入失败；编译/运行错误记 `Error` 并计入失败。
5. **完成报告**：`status` 为 `success`（全部通过）或 `failed`（存在失败）；摘要格式：`规则判读完成：勾选 N / 全集 M，成功 X 条，失败 Y 条`。

实现位置：

- 执行入口：`backend/internal/modules/dailyreport/service.go` → `ExecuteReport`
- 判读循环：`backend/internal/modules/dailyreport/judge_rules.go` → `judgeParamRules`
- 执行器接口：`backend/internal/modules/ruleengine/param_judge_executor.go`

## 算法维护（judge / B_ALGORITHM）

算法定义存放在 SQL Server 配置库主库表 **`B_ALGORITHM`**（`HT2_GLOBAL` 数据源），关键字段：

| 字段 | 说明 |
|------|------|
| `ALGORITHM_GUID` | 算法主键，与 `B_JUDGE_ITEM.ALGORITHM_GUID` 关联 |
| `ALGORITHM_NAME` | 算法名称（展示用） |
| `ALGORITHM_FUN` | 算法标识：通常为 legacy 函数名（`LNSRangeCheck` 等），少数为 JS 源码 |
| `ALGORITHM_USETYPE` | 使用类型 |
| `ALGORITHM_DESC` | 说明 |

### 新增或修改算法

1. 在 `B_ALGORITHM` 中插入或更新记录，填写 `ALGORITHM_FUN` 脚本。
2. 脚本约定：
   - 可使用判读项注入的 `VALUE01`～`VALUE20` 变量（字符串，需自行 `parseFloat` 等转换）；
   - 通过 `var result = true` 或 `var result = false` 显式返回判读结果；
   - 未设置 `result` 且无运行时异常时，视为判读 **通过**。
3. 示例（阈值判断）：

```javascript
var v = parseFloat(VALUE01);
var limit = parseFloat(VALUE02);
var result = v >= limit;
```

4. 修改后无需重启后端：`judge.Service` 在首次调用时缓存算法列表；若需立即生效，可重启服务或后续增加缓存刷新机制。

### 判读项与算法绑定

参数判读项在分库表 **`B_JUDGE_ITEM`** 中通过 `ALGORITHM_GUID` 引用算法；`VALUE01`～`VALUE20` 存放阈值、参数代号等配置。每日报告配置仅勾选 `ItemGUID`，执行时按 GUID 回查规则与算法。

## 扩展：Go / Python 等执行器

`ruleengine.ParamAlgorithmExecutor` 为统一接口；`ParamJudgeRunner.Register(algorithmGUID, executor)` 可为特定 GUID 注册非 JS 实现（如 Go 原生算法）。`ExecuteReport` 仅通过 `AlgorithmGUID` 选择执行器，业务统计逻辑不变。

当前为 **单线程同步** 判读，便于调试；后续可在 `judgeParamRules` 内改为按 `runtime.NumCPU()` 并发，而不改动统计与落库逻辑。

# 动态规则引擎设计规格说明

## 1. 概述

### 1.1 目标

实现一个高性能的动态规则引擎，支持25个标准算法，规则热更新，运行时纯内存执行。

### 1.2 核心原则

- 算法编码固定，规则参数动态配置
- 发布时校验和编译
- 运行时只执行内存计划
- 热路径禁止数据库、Redis、网络查询

---

## 2. 模块结构

```
internal/modules/ruleengine/
├── algorithm/              # 25个标准算法执行器
│   ├── registry.go         # 执行器注册表
│   ├── executor.go         # 接口定义
│   ├── count/              # 计数类算法
│   ├── change/             # 变化类算法
│   ├── trend/              # 趋势类算法
│   ├── status/             # 状态类算法
│   ├── threshold/          # 阈值类算法
│   ├── stat/               # 统计类算法
│   └── multiparam/         # 多参数计算类算法
├── model.go                # 数据模型
├── dto.go                  # 数据传输对象
├── repository.go           # 数据访问层
├── service.go              # 业务逻辑层
├── handler.go              # HTTP处理器
├── routes.go               # 路由注册
├── snapshot.go             # 运行时快照管理
└── compiler.go             # 规则编译器
```

---

## 3. 数据库设计

### 3.1 rule_set 表

```sql
CREATE TABLE rule_set (
    id               BIGSERIAL PRIMARY KEY,
    code             VARCHAR(128) NOT NULL UNIQUE,
    name             VARCHAR(255) NOT NULL,
    algorithm_code   VARCHAR(64) NOT NULL,
    current_version  BIGINT,
    status           VARCHAR(32) NOT NULL DEFAULT 'DISABLED',
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

### 3.2 rule_version 表

```sql
CREATE TABLE rule_version (
    id            BIGSERIAL PRIMARY KEY,
    rule_set_id   BIGINT NOT NULL REFERENCES rule_set(id),
    version       BIGINT NOT NULL,
    definition    JSONB NOT NULL,
    generated_js  TEXT,
    checksum      VARCHAR(64) NOT NULL,
    status        VARCHAR(32) NOT NULL,
    created_by    VARCHAR(128),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(rule_set_id, version)
);
```

### 3.3 状态枚举

- rule_set.status: `DISABLED`, `ENABLED`
- rule_version.status: `DRAFT`, `VALIDATED`, `PUBLISHED`, `ARCHIVED`

---

## 4. API设计

### 4.1 管理接口（需要admin或特定角色）

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/rule-engine/definitions` | 获取全部25个算法定义 |
| GET | `/api/rule-engine/rule-sets` | 获取规则集列表 |
| GET | `/api/rule-engine/rule-sets/:code` | 获取规则集详情 |
| PUT | `/api/rule-engine/rule-sets/:code/draft` | 保存草稿 |
| POST | `/api/rule-engine/rule-sets/:code/validate` | 校验规则 |
| POST | `/api/rule-engine/rule-sets/:code/test` | 测试规则 |
| POST | `/api/rule-engine/rule-sets/:code/publish` | 发布规则 |
| POST | `/api/rule-engine/rule-sets/:code/rollback` | 回滚到指定版本 |
| GET | `/api/rule-engine/rule-sets/:code/versions` | 获取版本历史 |

### 4.2 执行接口（所有已登录用户）

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/rule-engine/evaluate` | 执行单个规则 |
| POST | `/api/rule-engine/evaluate/batch` | 批量执行规则 |

---

## 5. 核心接口设计

### 5.1 算法执行器接口

```go
type AlgorithmCode string

type AlgorithmExecutor interface {
    Code() AlgorithmCode
    Validate(def RuleDefinition) error
    Compile(def RuleDefinition, slots *SlotTable) (CompiledAlgorithm, error)
    Evaluate(compiled CompiledAlgorithm, facts *Facts) EvalResult
    EmitJavaScript(compiled CompiledAlgorithm) (string, error)
}
```

### 5.2 核心数据结构

```go
// Facts 运行时数据
type Facts struct {
    Inputs        map[string]Value
    Variables     map[string]Value
    DynamicValues map[string]Value
    Series        map[string][]Value
    Timestamp     int64
}

// EvalResult 评估结果
type EvalResult struct {
    Matched bool
    Code    string
    Message string
    Details map[string]Value
}

// CompiledRule 已编译规则
type CompiledRule struct {
    Code          string
    AlgorithmCode AlgorithmCode
    Version       int64
    Algorithm     CompiledAlgorithm
}

// EngineSnapshot 运行时快照
type EngineSnapshot struct {
    Version int64
    Rules   map[string]*CompiledRule
}
```

---

## 6. 标准算法清单

### 6.1 计数类
- `COUNT_MOD_ADD` - 计数模加判定
- `COUNT_FRAME_INTERRUPT` - 帧中断判定
- `COUNT_PACKET_INTERRUPT` - 包中断判定
- `COUNT_ACCUMULATED_INTERRUPT` - 累加值中断判定
- `COUNT_SECOND_PULSE` - 秒脉冲判定

### 6.2 变化类
- `CHANGE_DELTA` - 变化量判定
- `CHANGE_DIGITAL_VALUE` - 数字量变化判定
- `CHANGE_CYCLIC` - 循环变化判定
- `CHANGE_PACKET_STOP` - 包停止判定

### 6.3 趋势类
- `TREND_INCREASING` - 递增趋势判定
- `TREND_DECREASING` - 递减趋势判定
- `TREND_UNCHANGED` - 趋势不变判定

### 6.4 状态类
- `STATUS_IN_VALUES` - 给定值命中判定
- `STATUS_NOT_IN_VALUES` - 给定值未命中判定

### 6.5 阈值类
- `THRESHOLD_GTE` - 大于等于阈值判定
- `THRESHOLD_LTE` - 小于等于阈值判定
- `THRESHOLD_IN_RANGE` - 范围内阈值判定
- `THRESHOLD_OUT_OF_RANGE` - 范围外阈值判定

### 6.6 统计类
- `STAT_SLOPE_CHANGE` - 斜率变化判定
- `STAT_PARAMETER_AGGREGATION` - 参数统计判定

### 6.7 多参数计算类
- `MULTI_PARAM_RANGE_CHECK` - 多参数范围检测判定
- `MULTI_PARAM_ARITHMETIC_EVAL` - 双参数算术计算判定
- `MULTI_PARAM_CONDITION_EVAL` - 多参数条件判定
- `MULTI_PARAM_COMPARE_EVAL` - 双参数比较判定

---

## 7. 权限设计

- 管理接口：admin和特定角色可访问
- 执行接口：所有已登录用户可访问

---

## 8. 验收标准

1. 25个标准算法全部注册
2. 每个算法都有参数Schema
3. 每个算法都有Validate、Compile、Evaluate和EmitJavaScript
4. 每个算法至少包含正常、边界、异常三类测试
5. Go和JavaScript测试结果一致
6. 规则执行过程中不访问数据库、Redis或外部服务
7. 规则发布后无需重启服务
8. 任一标准算法执行器缺失时，服务禁止启动

---

## 9. 实现进度

### 9.1 已完成

- [x] 模块目录结构创建 (`internal/modules/ruleengine/`)
- [x] 数据模型 (`model.go`) - RuleSet, RuleVersion, 状态枚举
- [x] 数据传输对象 (`dto.go`) - 所有请求/响应结构体
- [x] 核心类型定义 (`algorithm/executor.go`) - Facts, EvalResult, CompiledRule, EngineSnapshot
- [x] 算法注册表 (`algorithm/registry.go`) - Register, Get, GetAll, ValidateAll
- [x] 算法基础工具 (`algorithm/base.go`) - 参数解析辅助方法
- [x] 数据访问层 (`repository.go`) - 规则集和版本的CRUD操作
- [x] 业务逻辑层 (`service.go`) - 管理接口(草稿/校验/测试/发布/回滚) + 执行接口
- [x] HTTP处理器 (`handler.go`) - 全部11个API端点
- [x] 路由注册 (`routes.go`) - 管理接口(需admin) + 执行接口(已登录用户)
- [x] 运行时快照 (`snapshot.go`) - 热加载、无锁读取
- [x] 规则编译器 (`compiler.go`) - 校验+编译+JS生成
- [x] 服务初始化 (`init.go`) - 注册全部算法、组装服务
- [x] 数据库迁移SQL (`platform/rule_engine_tables.sql`)
- [x] **25个标准算法全部实现**:
  - 计数类(5): COUNT_MOD_ADD, COUNT_FRAME_INTERRUPT, COUNT_PACKET_INTERRUPT, COUNT_ACCUMULATED_INTERRUPT, COUNT_SECOND_PULSE
  - 变化类(4): CHANGE_DELTA, CHANGE_DIGITAL_VALUE, CHANGE_CYCLIC, CHANGE_PACKET_STOP
  - 趋势类(3): TREND_INCREASING, TREND_DECREASING, TREND_UNCHANGED
  - 状态类(2): STATUS_IN_VALUES, STATUS_NOT_IN_VALUES
  - 阈值类(4): THRESHOLD_GTE, THRESHOLD_LTE, THRESHOLD_IN_RANGE, THRESHOLD_OUT_OF_RANGE
  - 统计类(2): STAT_SLOPE_CHANGE, STAT_PARAMETER_AGGREGATION
  - 多参数类(4): MULTI_PARAM_RANGE_CHECK, MULTI_PARAM_ARITHMETIC_EVAL, MULTI_PARAM_CONDITION_EVAL, MULTI_PARAM_COMPARE_EVAL

### 9.2 待完成

- [x] 将模块集成到主应用（路由注册、依赖注入）- 已完成
- [x] 运行数据库迁移SQL - 已创建 `005_create_rule_engine_tables.sql`，服务启动时自动执行
- [x] 每个算法的单元测试（正常、边界、异常三类）- 已完成，共 9 个测试文件
- [x] Go和JavaScript执行结果一致性测试 - 已完成，28个用例全部通过
- [x] 前端管理页面 - 已完成，包含规则集列表、详情编辑、版本历史、测试功能

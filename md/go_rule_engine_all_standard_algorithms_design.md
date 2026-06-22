# Go 动态规则引擎设计方案（全量标准算法版）

## 1. 目标与范围

本方案严格按照《判定算法标准名称清单》实现全部 25 个标准算法。

保留：

- 规则草稿、校验、测试、发布、回滚。
- Go 内存执行。
- 规则热更新。
- JavaScript 生成。
- 全部计数、变化、趋势、状态、阈值、统计和多参数算法。

删除：

- Outbox 事件表。
- 动态值表。
- MQ 强依赖。
- 规则执行过程中的数据库、Redis 和网络查询。

核心原则：

```text
算法编码固定
规则参数动态配置
发布时校验和编译
运行时只执行内存计划
```

---

## 2. 标准算法清单

系统只允许使用以下标准算法编码。

| 分类 | 标准中文算法名称 | 标准算法编码 |
|---|---|---|
| 计数类 | 计数模加判定 | `COUNT_MOD_ADD` |
| 计数类 | 帧中断判定 | `COUNT_FRAME_INTERRUPT` |
| 计数类 | 包中断判定 | `COUNT_PACKET_INTERRUPT` |
| 计数类 | 累加值中断判定 | `COUNT_ACCUMULATED_INTERRUPT` |
| 计数类 | 秒脉冲判定 | `COUNT_SECOND_PULSE` |
| 变化类 | 变化量判定 | `CHANGE_DELTA` |
| 变化类 | 数字量变化判定 | `CHANGE_DIGITAL_VALUE` |
| 变化类 | 循环变化判定 | `CHANGE_CYCLIC` |
| 变化类 | 包停止判定 | `CHANGE_PACKET_STOP` |
| 趋势类 | 递增趋势判定 | `TREND_INCREASING` |
| 趋势类 | 递减趋势判定 | `TREND_DECREASING` |
| 趋势类 | 趋势不变判定 | `TREND_UNCHANGED` |
| 状态类 | 给定值命中判定 | `STATUS_IN_VALUES` |
| 状态类 | 给定值未命中判定 | `STATUS_NOT_IN_VALUES` |
| 阈值类 | 大于等于阈值判定 | `THRESHOLD_GTE` |
| 阈值类 | 小于等于阈值判定 | `THRESHOLD_LTE` |
| 阈值类 | 范围内阈值判定 | `THRESHOLD_IN_RANGE` |
| 阈值类 | 范围外阈值判定 | `THRESHOLD_OUT_OF_RANGE` |
| 统计类 | 斜率变化判定 | `STAT_SLOPE_CHANGE` |
| 统计类 | 参数统计判定 | `STAT_PARAMETER_AGGREGATION` |
| 多参数计算类 | 多参数范围检测判定 | `MULTI_PARAM_RANGE_CHECK` |
| 多参数计算类 | 双参数算术计算判定 | `MULTI_PARAM_ARITHMETIC_EVAL` |
| 多参数计算类 | 多参数条件判定 | `MULTI_PARAM_CONDITION_EVAL` |
| 多参数计算类 | 双参数比较判定 | `MULTI_PARAM_COMPARE_EVAL` |

规则中的 `algorithmCode` 必须来自上述清单，禁止临时增加非标准编码。

---

## 3. 精简架构

```text
管理后台
   │
   ▼
Rule Admin API
   │
   ▼
PostgreSQL
 rule_set
 rule_version
   │
   ├── 发布节点立即加载
   └── 其他节点轮询 current_version
              │
              ▼
       EngineSnapshot
       atomic.Pointer
              │
              ▼
         Evaluate API
```

运行数据来源：

- 当前值由请求方传入。
- 前值、计数值、时间戳和时间序列由调用方或 FactBuilder 一次性传入。
- 动态阈值由请求方或已有配置中心读取后传入。
- 算法执行器内部不查询数据库或外部服务。

---

## 4. 统一规则结构

```json
{
  "code": "rule_temperature_high",
  "name": "温度大于等于阈值",
  "algorithmCode": "THRESHOLD_GTE",
  "enabled": true,
  "definition": {
    "valueType": "NUMBER",
    "inputs": {
      "value": {"source": "INPUT", "key": "temperature"}
    },
    "params": {
      "threshold": {"source": "DYNAMIC", "key": "temperature_limit"}
    }
  }
}
```

操作数来源：

| 来源 | 说明 |
|---|---|
| `CONST` | 规则中的固定常量 |
| `INPUT` | 当前请求数据 |
| `VARIABLE` | 前值、时间戳、统计结果等上下文变量 |
| `DYNAMIC` | 调用方注入的动态阈值或集合 |

统一约束：

- `algorithmCode` 决定执行器。
- `definition.inputs` 描述参与计算的数据。
- `definition.params` 描述算法参数。
- 发布时把字符串 Key 编译为数组 Slot。
- 运行时只做数组读取、类型转换和算法计算。

---

## 5. 算法执行器模型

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

执行器注册表：

```go
type ExecutorRegistry map[AlgorithmCode]AlgorithmExecutor
```

启动时必须注册全部 25 个执行器。缺少任意标准算法时服务启动失败。

```go
func ValidateRegistry(registry ExecutorRegistry) error {
    for _, code := range AllStandardAlgorithmCodes {
        if _, ok := registry[code]; !ok {
            return fmt.Errorf("algorithm executor not registered: %s", code)
        }
    }
    return nil
}
```

---

## 6. 全量算法业务定义

## 6.1 计数类

### `COUNT_MOD_ADD`：计数模加判定

用途：判断当前计数值是否符合按步长循环累加。

必需输入：

```text
previousValue
currentValue
```

必需参数：

```text
step
modulus
```

判定：

```text
expected = (previousValue + step) % modulus
matched = currentValue == expected
```

可选参数：

```text
allowReset：是否允许计数器复位
resetValue：复位值
```

### `COUNT_FRAME_INTERRUPT`：帧中断判定

用途：根据帧序号判断是否发生丢帧或帧序号不连续。

必需输入：

```text
previousFrameNo
currentFrameNo
```

参数：

```text
step
modulus
maxMissingFrames
```

判定：

```text
expected = (previousFrameNo + step) % modulus
missingCount = 计算 expected 到 currentFrameNo 的偏移量
matched = missingCount > maxMissingFrames
```

返回结果应包含：

```text
expectedFrameNo
actualFrameNo
missingCount
```

### `COUNT_PACKET_INTERRUPT`：包中断判定

用途：根据包序号判断是否发生数据包中断。

必需输入：

```text
previousPacketNo
currentPacketNo
```

参数：

```text
step
modulus
maxMissingPackets
```

判定方式与帧中断一致，但使用独立算法编码和独立配置。

### `COUNT_ACCUMULATED_INTERRUPT`：累加值中断判定

用途：判断累加值是否出现不符合预期的跳变、回退或断点。

必需输入：

```text
previousValue
currentValue
```

参数：

```text
minIncrement
maxIncrement
allowReset
resetMin
resetMax
```

判定：

```text
delta = currentValue - previousValue
normal = minIncrement <= delta <= maxIncrement
reset = allowReset 且 currentValue 位于复位区间
matched = !normal && !reset
```

### `COUNT_SECOND_PULSE`：秒脉冲判定

用途：判断相邻脉冲时间间隔是否符合秒周期要求。

必需输入：

```text
previousTimestamp
currentTimestamp
```

参数：

```text
expectedIntervalMs
toleranceMs
```

判定：

```text
interval = currentTimestamp - previousTimestamp
matched = abs(interval - expectedIntervalMs) <= toleranceMs
```

如果业务定义为“异常命中”，可通过统一参数控制：

```text
matchMode = NORMAL | ABNORMAL
```

---

## 6.2 变化类

### `CHANGE_DELTA`：变化量判定

必需输入：

```text
previousValue
currentValue
```

参数：

```text
operator
threshold
absolute
```

计算：

```text
delta = currentValue - previousValue
absolute=true 时使用 abs(delta)
```

再按 `operator` 与 `threshold` 比较。

### `CHANGE_DIGITAL_VALUE`：数字量变化判定

必需输入：

```text
previousValue
currentValue
```

参数：

```text
changeMode = ANY | RISING | FALLING | FROM_TO
fromValue
toValue
```

判定：

```text
ANY      ：previousValue != currentValue
RISING   ：0 -> 1
FALLING  ：1 -> 0
FROM_TO  ：fromValue -> toValue
```

### `CHANGE_CYCLIC`：循环变化判定

用途：判断循环编码或循环计数是否按预期变化。

必需输入：

```text
previousValue
currentValue
```

参数：

```text
step
minValue
maxValue
direction = ASC | DESC
```

示例：

```text
ASC: 0,1,2,3,0,1
DESC: 3,2,1,0,3,2
```

### `CHANGE_PACKET_STOP`：包停止判定

用途：判断数据包是否超过允许时间未更新。

必需输入：

```text
lastPacketTimestamp
evaluationTimestamp
```

参数：

```text
timeoutMs
```

判定：

```text
matched = evaluationTimestamp - lastPacketTimestamp >= timeoutMs
```

---

## 6.3 趋势类

趋势类统一输入：

```text
series：按时间升序排列的数值序列
```

统一参数：

```text
windowSize
minValidPoints
tolerance
```

### `TREND_INCREASING`：递增趋势判定

判定模式：

```text
STRICT：每个值严格大于前值
NON_DECREASING：允许在 tolerance 范围内相等
```

### `TREND_DECREASING`：递减趋势判定

判定模式：

```text
STRICT：每个值严格小于前值
NON_INCREASING：允许在 tolerance 范围内相等
```

### `TREND_UNCHANGED`：趋势不变判定

判定：

```text
max(series) - min(series) <= tolerance
```


## 6.4 状态类

### `STATUS_IN_VALUES`：给定值命中判定

输入：

```text
value
```

参数：

```text
values
caseSensitive
```

判定：

```text
value ∈ values
```

### `STATUS_NOT_IN_VALUES`：给定值未命中判定

判定：

```text
value ∉ values
```

缺失值或类型错误统一返回不匹配，不能因取反而命中。

---

## 6.5 阈值类

### `THRESHOLD_GTE`：大于等于阈值判定

```text
value >= threshold
```

### `THRESHOLD_LTE`：小于等于阈值判定

```text
value <= threshold
```

### `THRESHOLD_IN_RANGE`：范围内阈值判定

参数：

```text
min
max
includeMin
includeMax
```

默认：

```text
includeMin = true
includeMax = true
```

### `THRESHOLD_OUT_OF_RANGE`：范围外阈值判定

判定为 `THRESHOLD_IN_RANGE` 的逻辑补集，但缺失值和类型错误仍返回不匹配。

---

## 6.6 统计类

### `STAT_SLOPE_CHANGE`：斜率变化判定

输入：

```text
series
timestamps
```

参数：

```text
method = FIRST_LAST | LINEAR_REGRESSION
operator
threshold
absolute
```

计算：

```text
FIRST_LAST:
slope = (lastValue - firstValue) / (lastTime - firstTime)

LINEAR_REGRESSION:
使用最小二乘法计算斜率
```

再按 `operator` 与 `threshold` 比较。

### `STAT_PARAMETER_AGGREGATION`：参数统计判定

输入：

```text
series
```

参数：

```text
aggregation = COUNT | SUM | AVG | MIN | MAX | STDDEV
operator
threshold
```

处理过程：

```text
1. 对 series 执行统计聚合
2. 使用 operator 比较聚合结果与 threshold
```

---

## 6.7 多参数计算类

### `MULTI_PARAM_RANGE_CHECK`：多参数范围检测判定

输入：

```text
多个命名参数
```

每个参数配置独立范围：

```json
{
  "temperature": {"min": 0, "max": 80},
  "pressure": {"min": 10, "max": 20}
}
```

参数：

```text
logic = ALL | ANY
```

判定：

```text
ALL：所有参数均在各自范围内
ANY：至少一个参数在范围内
```

### `MULTI_PARAM_ARITHMETIC_EVAL`：双参数算术计算判定

输入：

```text
left
right
```

参数：

```text
arithmetic = ADD | SUB | MUL | DIV | MOD
compareOperator
target
zeroDivisionPolicy
```

判定：

```text
result = left arithmetic right
matched = result compareOperator target
```

禁止执行任意脚本，只允许白名单算术操作。

### `MULTI_PARAM_CONDITION_EVAL`：多参数条件判定

使用受控条件树：

```text
AND
OR
NOT
```

叶子条件支持：

```text
EQ
NEQ
GT
GTE
LT
LTE
IN
NOT_IN
BETWEEN
NOT_BETWEEN
```

示例：

```text
temperature >= 80
AND
pressure BETWEEN 10 AND 20
```

### `MULTI_PARAM_COMPARE_EVAL`：双参数比较判定

输入：

```text
left
right
```

参数：

```text
operator = EQ | NEQ | GT | GTE | LT | LTE
```

判定：

```text
left operator right
```

---

## 7. 数据类型和异常规则

统一值类型：

```go
type ValueKind uint8

const (
    KindMissing ValueKind = iota
    KindInt
    KindDecimal
    KindString
    KindBool
    KindTimestamp
    KindList
)
```

规则：

- 字段缺失返回不匹配。
- 类型错误返回不匹配。
- 除零返回不匹配并记录错误码。
- 时间序列长度不足返回不匹配。
- `NOT_IN`、`OUT_OF_RANGE` 不对错误结果直接取反。
- 金额和高精度值使用整数最小单位或 Decimal。
- 时间统一使用 Unix 毫秒或 UTC 时间戳。
- 浮点比较必须支持 `epsilon`。

统一结果：

```go
type EvalResult struct {
    Matched bool
    Code    string
    Message string
    Details map[string]Value
}
```

正常请求只返回 `Matched`；调试模式才返回 `Details`。

---

## 8. 数据库设计

只保留两张表。

### 8.1 `rule_set`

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

### 8.2 `rule_version`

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

约束：

```text
rule_set.algorithm_code 必须是标准算法编码
同一规则集的算法编码不允许随版本改变
如需更换算法，创建新的 rule_set
```

---

## 9. 发布与热更新

发布流程：

```text
1. 保存草稿
2. 校验 algorithmCode 是否在标准清单中
3. 调用对应执行器 Validate
4. 编译操作数 Slot
5. 编译算法执行计划
6. 生成 JavaScript
7. 执行算法测试用例
8. 校验 Go 与 JavaScript 结果一致
9. 写入 rule_version
10. 更新 rule_set.current_version
11. 当前节点原子替换快照
12. 其他节点定时检查版本并加载
```

多实例默认每 3～10 秒检查：

```text
rule_set.current_version
rule_set.updated_at
```

无需 Outbox 和 MQ。

---

## 10. 运行时快照

```go
type CompiledRule struct {
    Code          string
    AlgorithmCode AlgorithmCode
    Version       int64
    Algorithm     CompiledAlgorithm
}

type EngineSnapshot struct {
    Version int64
    Rules   map[string]*CompiledRule
}
```

运行流程：

```text
1. 读取 EngineSnapshot
2. 根据 ruleCode 获取规则
3. 构建 Facts
4. 根据 algorithmCode 获取已编译执行计划
5. 执行 Evaluate
6. 返回 matched 和 ruleVersion
```

热路径禁止：

```text
查询数据库
查询 Redis
网络调用
解析规则 JSON
编译表达式
生成 JavaScript
```

---

## 11. API

### 11.1 管理接口

```text
PUT  /v1/rule-sets/{code}/draft
POST /v1/rule-sets/{code}/validate
POST /v1/rule-sets/{code}/test
POST /v1/rule-sets/{code}/publish
POST /v1/rule-sets/{code}/rollback
GET  /v1/algorithm-definitions
```

`GET /v1/algorithm-definitions` 返回全部 25 个算法及其输入参数定义，供管理端动态生成表单。

### 11.2 计算请求

```json
{
  "ruleCode": "rule_temperature_high",
  "inputs": {
    "temperature": 86
  },
  "variables": {
    "previousValue": 80
  },
  "dynamicValues": {
    "temperature_limit": 85
  },
  "series": {},
  "evaluationTimestamp": 1781524800000,
  "debug": false
}
```

返回：

```json
{
  "ruleCode": "rule_temperature_high",
  "algorithmCode": "THRESHOLD_GTE",
  "ruleVersion": 3,
  "matched": true
}
```

---

## 12. JavaScript 生成

每个标准算法执行器都必须实现 `EmitJavaScript`。

生成原则：

- 只生成白名单算法。
- 不拼接未经转义的用户输入。
- Go 和 JavaScript 使用相同的缺失值规则。
- Go 和 JavaScript 使用相同的边界、精度和时间单位。
- 统计和趋势算法使用固定模板函数生成。

发布测试至少覆盖：

```text
正常值
边界值
缺失值
类型错误
除零
时间序列不足
循环边界
计数器复位
```

---

## 13. 验收标准

系统上线前必须满足：

1. 25 个标准算法全部注册。
2. 每个算法都有参数 Schema。
3. 每个算法都有 `Validate`、`Compile`、`Evaluate` 和 `EmitJavaScript`。
4. 每个算法至少包含正常、边界、异常三类测试。
5. Go 和 JavaScript 测试结果一致。
6. 规则执行过程中不访问数据库、Redis 或外部服务。
7. 规则发布后无需重启服务。
8. 任一标准算法执行器缺失时，服务禁止启动。

---

## 14. 需要业务确认的语义

以下算法名称本身不足以唯一确定业务口径，实现前需要确认参数默认值，但不影响执行器整体设计：

- `COUNT_FRAME_INTERRUPT`：中断是“序号不连续”还是“超时未到帧”。
- `COUNT_PACKET_INTERRUPT`：中断是“包号缺失”还是“包到达超时”。
- `COUNT_SECOND_PULSE`：命中表示脉冲正常还是脉冲异常。
- `COUNT_ACCUMULATED_INTERRUPT`：是否允许设备重启导致累加值复位。
- `TREND_LAYERED_RAW_CONTINUOUS_CHANGE`：层级映射表和允许跨层步长。

这些口径全部通过规则参数表达，不新增算法编码。

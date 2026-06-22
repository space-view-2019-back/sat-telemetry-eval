# Go 动态规则引擎设计方案（全量标准算法版）

## 1. 目标与范围

本方案严格按照《判定算法标准名称清单》实现全部 24 个标准算法。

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

### 2. 标准算法清单

系统只允许使用以下标准算法编码。

> 说明：
>
> * 参数代号统一使用 `K01`、`K02`、`K03`……表示。
> * 系统运行时根据 `K` 字段配置的参数代号读取对应参数值。
> * 普通配置属性统一使用 `V01`、`V02`、`V03`……表示。
> * `TREND_LAYERED_RAW_CONTINUOUS_CHANGE` 不纳入标准算法清单。
> * `算法编码缩写` 基于 `标准算法编码` 生成，用于页面展示、日志简写、配置引用或内部快速识别。
> * 缩写生成规则：默认取标准算法编码中各英文单词的首字母；若存在冲突，则保留关键业务词进行消歧。例如 `MULTI_PARAM_CONDITION_EVAL` 缩写为 `MPCOND`，`MULTI_PARAM_COMPARE_EVAL` 缩写为 `MPCMP`。

| 分类     | 标准中文算法名称  | 标准算法编码                        | 算法编码缩写   | 统一接口/参数信息                                                                                              | 必选的输出信息格式                                                                                                                                                |
| ------ | --------- | ----------------------------- | -------- | ------------------------------------------------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 计数类    | 计数模加判定    | `COUNT_MOD_ADD`               | `CMA`    | K01：参数代号；<br>V01：步长；<br>V02：范围下限值；<br>V03：范围上限值。                                                       | 成功：`[成功]模加，XS0003:[64->65]`<br>失败：`[失败]模加，XS0003:[64->64]`                                                                                               |
| 计数类    | 帧中断判定     | `COUNT_FRAME_INTERRUPT`       | `CFI`    | V01：固定为 `DRAW_31`；<br>V02：范围下限值；<br>V03：范围上限值；<br>V04：帧位置偏移；<br>V05：帧计数占字节长度；<br>V06：高低字节交换，`0` 表示不交换。 | 成功：无信息<br>失败：`[失败]帧计数中断，帧计数:[1->5]`                                                                                                                      |
| 计数类    | 包中断判定     | `COUNT_PACKET_INTERRUPT`      | `CPI`    | V01：包识别ID，十六进制。                                                                                        | 成功：无信息<br>失败：`[失败]帧计数中断，YY001:[1->5]`                                                                                                                    |
| 计数类    | 累加值中断判定   | `COUNT_ACCUMULATED_INTERRUPT` | `CAI`    | K01：参数代号；<br>V01：步长。                                                                                   | 成功：无信息<br>失败：`[失败]累加值中断，YY001:[1->4]`                                                                                                                    |
| 计数类    | 秒脉冲判定     | `COUNT_SECOND_PULSE`          | `CSP`    | K01：参数代号；<br>V01：脉冲个数。                                                                                 | 成功：`[成功]秒脉冲，YY001[0->1][5](计数次数)`<br>失败：`[失败]秒脉冲，YY001:[0->0][5](出错索引值)`                                                                                 |
| 变化类    | 变化量判定     | `CHANGE_DELTA`                | `CD`     | K01：参数代号；<br>V01：变化量下限；<br>V02：变化量上限。                                                                  | 成功：`[成功]变化量，XS001:[70.000000->78.000000]∈[7.000000,9.000000]`<br>失败：`[失败]变化量，XS0001:[166.000000->238.000000]∉[6.000000,7.000000]`                        |
| 变化类    | 数字量变化判定   | `CHANGE_DIGITAL_VALUE`        | `CDV`    | K01：参数代号。                                                                                              | 成功：无信息<br>失败：`[失败]数字量变化，XS0001:[1->2]`                                                                                                                   |
| 变化类    | 循环变化判定    | `CHANGE_CYCLIC`               | `CC`     | K01：参数代号；<br>V01~V19：状态配置，每个代表一种状态，格式为 `最小值,最大值/状态名称`；<br>最多支持 19 个状态。                                 | 成功：`[成功]循环变化，NS001:[3.6->4.8]`<br>失败：`[失败]循环变化，NS001:[1.2->1.2]`                                                                                         |
| 变化类    | 包停止判定     | `CHANGE_PACKET_STOP`          | `CPS`    | V01：包识别ID，十六进制；<br>V02：超时时间。                                                                           | 成功：无信息<br>失败：`[失败]包停止，YY包超[3000]未更新`                                                                                                                     |
| 趋势类    | 递增趋势判定    | `TREND_INCREASING`            | `TI`     | K01：参数代号。                                                                                              | 成功：无信息<br>失败：`[失败]递增，ZB0011:[1.1->1.0]`                                                                                                                  |
| 趋势类    | 递减趋势判定    | `TREND_DECREASING`            | `TD`     | K01：参数代号。                                                                                              | 成功：无信息<br>失败：`[失败]递减，ZB0011:[1.1->1.2]`                                                                                                                  |
| 趋势类    | 趋势不变判定    | `TREND_UNCHANGED`             | `TU`     | K01：参数代号。                                                                                              | 成功：无信息<br>失败：`[失败]不变，ZB0011:[1->2]`                                                                                                                      |
| 状态类    | 给定值命中判定   | `STATUS_IN_VALUES`            | `SIV`    | K01：参数代号；<br>V01：设定值。                                                                                  | 成功：`[成功]状态在给定值中，XS0017:[0-禁止]`<br>失败：`[失败]状态在给定值中，XS0017:[1-使能]≠[0-禁止]`                                                                                  |
| 状态类    | 给定值未命中判定  | `STATUS_NOT_IN_VALUES`        | `SNIV`   | K01：参数代号；<br>V01：设定值。                                                                                  | 成功：`[成功]不状态在给定值中，XS0017:[1-使能]≠[0-禁止]`<br>失败：`[失败]不状态在给定值中，XS0017:[1-使能]`                                                                                |
| 阈值类    | 大于等于阈值判定  | `THRESHOLD_GTE`               | `TGTE`   | K01：参数代号；<br>V01：设定值。                                                                                  | 成功：`[成功]大于等于,GD008：[6878200]≥ [6878137]`<br>失败：`[失败]大于等于,GD008：[6878132]＜ [6878137]]`                                                                    |
| 阈值类    | 小于等于阈值判定  | `THRESHOLD_LTE`               | `TLTE`   | K01：参数代号；<br>V01：设定值。                                                                                  | 成功：`[成功]小于等于,GD008：[6878132]≤ [6878137]`<br>失败：`[失败]小于等于,GD008：[6878200]＞ [6878137]]`                                                                    |
| 阈值类    | 范围内阈值判定   | `THRESHOLD_IN_RANGE`          | `TIR`    | K01：参数代号；<br>V01：范围下限值；<br>V02：范围上限值。                                                                  | 成功：`[成功]区间范围内，XS0020：[255]∈[254, 256]`<br>失败：`[失败]区间范围内，XS0020：[225]∉[254, 256]`                                                                         |
| 阈值类    | 范围外阈值判定   | `THRESHOLD_OUT_OF_RANGE`      | `TOR`    | K01：参数代号；<br>V01：范围下限值；<br>V02：范围上限值。                                                                  | 成功：`[成功]区间范围外，XS0020：[225]∉[254, 256]`<br>失败：`[失败]区间范围外，XS0020：[255]∈[254, 256]`                                                                         |
| 统计类    | 斜率变化判定    | `STAT_SLOPE_CHANGE`           | `SSC`    | K01：参数代号1；<br>K02：参数代号2；<br>V01：统计数量；<br>V02：斜率下限；<br>V03：斜率上限。                                        | 成功：`[成功]斜率变化，NS001：[0.5]∈[0.2,0.7]`<br>失败：`[失败]斜率变化，NS001：[0.1]∉[0.2,0.7]`                                                                               |
| 统计类    | 参数统计判定    | `STAT_PARAMETER_AGGREGATION`  | `SPA`    | K01：参数代号；<br>V01：计算类型，支持平均值、标准差、方差；<br>V02：统计数量；<br>V03：计算结果下限；<br>V04：计算结果上限。                         | 成功：`[成功]参数统计，NS001：[1.5]∈[1.2,1.8]`<br>失败：`[失败]参数统计，NS001：[1.1]∉[1.2,1.8]`                                                                               |
| 多参数计算类 | 多参数范围检测判定 | `MULTI_PARAM_RANGE_CHECK`     | `MPRC`   | 实现方式不一样，不进行接口统一。                                                                                       | 成功：`[成功]多参数范围检测，XS0002:123456792∈[123456791, 123456793]，XS0017:0-禁止`<br>失败：`[失败]多参数范围检测，XS0009:1-链路2,XS0002:123456792.000∉[123456793.000,123456794.000]` |
| 多参数计算类 | 双参数算术计算判定 | `MULTI_PARAM_ARITHMETIC_EVAL` | `MPAE`   | K01：参数代号1；<br>K02：参数代号2；<br>V01：算术运算符号，支持加、减、乘、除等；<br>V02：运算结果上限；<br>V03：运算结果下限。                       | 成功：`[成功]双参数算术计算判读，XS0002-XS0003=0.000∈[-1.000,1.000]`<br>失败：`[失败]双参数算术计算判读，XS0002-XS0003=2.000∉[-1.000,1.000]`                                           |
| 多参数计算类 | 多参数条件判定   | `MULTI_PARAM_CONDITION_EVAL`  | `MPCOND` | 实现方式不一样，不进行接口统一。                                                                                       | 成功：`[成功]条件判读，NS001:0.2∈[0.1,0.3]`<br>失败：`[失败]条件判读，NS001:0.4∉[0.1,0.3]`                                                                                   |
| 多参数计算类 | 双参数比较判定   | `MULTI_PARAM_COMPARE_EVAL`    | `MPCMP`  | K01：参数1代号；<br>K02：参数2代号；<br>V01：比较符号，支持大于、小于、等于、大于等于、小于等于。                                             | 成功：`[成功]双参数比较判读，XS0002[0.1]=XS0003[0.1]`<br>失败：`[失败]双参数比较判读，XS0002[0.1]≤XS0003[0.3]`                                                                     |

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

补充约束：

- `definition.params` 支持直接使用 `K01`、`K02` 和 `V01`、`V02` 作为标准算法参数键。
- `Kxx` 表示参数代号配置，发布编译阶段应映射到运行时数据 Slot。
- `Vxx` 表示固定配置属性，发布编译阶段应完成类型校验、范围校验和枚举校验。
- 旧的 `inputs`/`params` 结构可以保留，但标准算法配置应优先采用 `K/V` 参数模型。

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

启动时必须注册全部 24 个执行器。缺少任意标准算法时服务启动失败。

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

## 6. 全量算法业务定义，规则结构

> 本节统一采用 `K` / `V` 参数结构描述规则定义：
>
> - `K01`、`K02`：参数代号配置项，运行时根据参数代号读取当前值、前值、历史序列或统计值。
> - `V01`、`V02`：固定配置属性，例如步长、范围上下限、设定值、超时时间、运算符号等。
> - `outputFormat.success` 和 `outputFormat.failure` 用于描述必选输出信息格式。
> - 输出为“无信息”时，表示该算法成功判定时不要求输出业务文案。

## 6.1 计数类

### `COUNT_MOD_ADD`：计数模加判定

用途：判断参数值是否按指定步长在指定范围内循环累加。

统一接口/参数信息：

```text
K01：参数代号
V01：步长
V02：范围下限值
V03：范围上限值
```

规则结构：

```json
{
  "algorithmCode": "COUNT_MOD_ADD",
  "params": {
    "K01": "XS0003",
    "V01": 1,
    "V02": 0,
    "V03": 100
  },
  "outputFormat": {
    "success": "[成功]模加，{K01}:[{previousValue}->{currentValue}]",
    "failure": "[失败]模加，{K01}:[{previousValue}->{currentValue}]"
  }
}
```

判定逻辑：

```text
expected = previousValue + V01

如果 expected > V03，则 expected = V02
如果 expected < V02，则 expected = V03

matched = currentValue == expected
```

必选输出信息格式：

```text
成功：[成功]模加，XS0003:[64->65]
失败：[失败]模加，XS0003:[64->64]
```

### `COUNT_FRAME_INTERRUPT`：帧中断判定

用途：根据帧计数判断是否发生帧计数中断。

统一接口/参数信息：

```text
V01：固定为 DRAW_31
V02：范围下限值
V03：范围上限值
V04：帧位置偏移
V05：帧计数占字节长度
V06：高低字节交换，0 表示不交换
```

规则结构：

```json
{
  "algorithmCode": "COUNT_FRAME_INTERRUPT",
  "params": {
    "V01": "DRAW_31",
    "V02": 0,
    "V03": 255,
    "V04": 0,
    "V05": 1,
    "V06": 0
  },
  "outputFormat": {
    "success": "",
    "failure": "[失败]帧计数中断，帧计数:[{previousFrameNo}->{currentFrameNo}]"
  }
}
```

判定逻辑：

```text
从数据帧中按 V04、V05、V06 解析帧计数
expected = previousFrameNo + 1

如果 expected > V03，则 expected = V02

matched = currentFrameNo == expected
```

必选输出信息格式：

```text
成功：无信息
失败：[失败]帧计数中断，帧计数:[1->5]
```

### `COUNT_PACKET_INTERRUPT`：包中断判定

用途：根据包识别ID对应的包计数或包序号判断是否发生包中断。

统一接口/参数信息：

```text
V01：包识别ID，十六进制
```

规则结构：

```json
{
  "algorithmCode": "COUNT_PACKET_INTERRUPT",
  "params": {
    "V01": "YY001"
  },
  "outputFormat": {
    "success": "",
    "failure": "[失败]帧计数中断，{V01}:[{previousPacketNo}->{currentPacketNo}]"
  }
}
```

判定逻辑：

```text
根据 V01 定位包识别ID
读取该包上一包计数和当前包计数
判断包计数是否连续
```

必选输出信息格式：

```text
成功：无信息
失败：[失败]帧计数中断，YY001:[1->5]
```

### `COUNT_ACCUMULATED_INTERRUPT`：累加值中断判定

用途：判断累加值是否按指定步长变化，若不符合则认为累加值中断。

统一接口/参数信息：

```text
K01：参数代号
V01：步长
```

规则结构：

```json
{
  "algorithmCode": "COUNT_ACCUMULATED_INTERRUPT",
  "params": {
    "K01": "YY001",
    "V01": 1
  },
  "outputFormat": {
    "success": "",
    "failure": "[失败]累加值中断，{K01}:[{previousValue}->{currentValue}]"
  }
}
```

判定逻辑：

```text
expected = previousValue + V01
matched = currentValue == expected
```

必选输出信息格式：

```text
成功：无信息
失败：[失败]累加值中断，YY001:[1->4]
```

### `COUNT_SECOND_PULSE`：秒脉冲判定

用途：判断指定参数是否按秒脉冲要求变化，并统计脉冲个数或错误索引。

统一接口/参数信息：

```text
K01：参数代号
V01：脉冲个数
```

规则结构：

```json
{
  "algorithmCode": "COUNT_SECOND_PULSE",
  "params": {
    "K01": "YY001",
    "V01": 5
  },
  "outputFormat": {
    "success": "[成功]秒脉冲，{K01}[{previousValue}->{currentValue}][{count}](计数次数)",
    "failure": "[失败]秒脉冲，{K01}:[{previousValue}->{currentValue}][{errorIndex}](出错索引值)"
  }
}
```

判定逻辑：

```text
根据 K01 读取脉冲参数值
在 V01 指定的脉冲数量范围内判断是否发生有效秒脉冲变化
```

必选输出信息格式：

```text
成功：[成功]秒脉冲，YY001[0->1][5](计数次数)
失败：[失败]秒脉冲，YY001:[0->0][5](出错索引值)
```

## 6.2 变化类

### `CHANGE_DELTA`：变化量判定

用途：判断参数变化量是否位于配置范围内。

统一接口/参数信息：

```text
K01：参数代号
V01：变化量下限
V02：变化量上限
```

规则结构：

```json
{
  "algorithmCode": "CHANGE_DELTA",
  "params": {
    "K01": "XS001",
    "V01": 7,
    "V02": 9
  },
  "outputFormat": {
    "success": "[成功]变化量，{K01}:[{previousValue}->{currentValue}]∈[{V01},{V02}]",
    "failure": "[失败]变化量，{K01}:[{previousValue}->{currentValue}]∉[{V01},{V02}]"
  }
}
```

判定逻辑：

```text
delta = currentValue - previousValue
matched = V01 <= delta <= V02
```

必选输出信息格式：

```text
成功：[成功]变化量，XS001:[70.000000->78.000000]∈[7.000000,9.000000]
失败：[失败]变化量，XS0001:[166.000000->238.000000]∉[6.000000,7.000000]
```

### `CHANGE_DIGITAL_VALUE`：数字量变化判定

用途：判断数字量参数是否发生变化。

统一接口/参数信息：

```text
K01：参数代号
```

规则结构：

```json
{
  "algorithmCode": "CHANGE_DIGITAL_VALUE",
  "params": {
    "K01": "XS0001"
  },
  "outputFormat": {
    "success": "",
    "failure": "[失败]数字量变化，{K01}:[{previousValue}->{currentValue}]"
  }
}
```

判定逻辑：

```text
matched = previousValue == currentValue
failure = previousValue != currentValue
```

必选输出信息格式：

```text
成功：无信息
失败：[失败]数字量变化，XS0001:[1->2]
```

### `CHANGE_CYCLIC`：循环变化判定

用途：判断参数值是否按配置的状态区间发生循环变化。

统一接口/参数信息：

```text
K01：参数代号
V01~V19：状态配置，每个代表一种状态，格式为 最小值,最大值/状态名称
最多支持 19 个状态
```

规则结构：

```json
{
  "algorithmCode": "CHANGE_CYCLIC",
  "params": {
    "K01": "NS001",
    "V01": "0,1.2/状态1",
    "V02": "1.2,2.4/状态2",
    "V03": "2.4,3.6/状态3"
  },
  "outputFormat": {
    "success": "[成功]循环变化，{K01}:[{previousValue}->{currentValue}]",
    "failure": "[失败]循环变化，{K01}:[{previousValue}->{currentValue}]"
  }
}
```

判定逻辑：

```text
根据 V01~V19 将 previousValue 和 currentValue 映射为状态序号
判断状态是否按配置顺序发生循环变化
```

必选输出信息格式：

```text
成功：[成功]循环变化，NS001:[3.6->4.8]
失败：[失败]循环变化，NS001:[1.2->1.2]
```

### `CHANGE_PACKET_STOP`：包停止判定

用途：判断指定包识别ID对应的数据包是否超过配置时间未更新。

统一接口/参数信息：

```text
V01：包识别ID，十六进制
V02：超时时间
```

规则结构：

```json
{
  "algorithmCode": "CHANGE_PACKET_STOP",
  "params": {
    "V01": "YY",
    "V02": 3000
  },
  "outputFormat": {
    "success": "",
    "failure": "[失败]包停止，{V01}包超[{V02}]未更新"
  }
}
```

判定逻辑：

```text
elapsed = evaluationTimestamp - lastPacketUpdateTimestamp
matched = elapsed < V02
failure = elapsed >= V02
```

必选输出信息格式：

```text
成功：无信息
失败：[失败]包停止，YY包超[3000]未更新
```

## 6.3 趋势类

### `TREND_INCREASING`：递增趋势判定

用途：判断指定参数是否保持递增趋势。

统一接口/参数信息：

```text
K01：参数代号
```

规则结构：

```json
{
  "algorithmCode": "TREND_INCREASING",
  "params": {
    "K01": "ZB0011"
  },
  "outputFormat": {
    "success": "",
    "failure": "[失败]递增，{K01}:[{previousValue}->{currentValue}]"
  }
}
```

判定逻辑：

```text
matched = currentValue > previousValue
```

必选输出信息格式：

```text
成功：无信息
失败：[失败]递增，ZB0011:[1.1->1.0]
```

### `TREND_DECREASING`：递减趋势判定

用途：判断指定参数是否保持递减趋势。

统一接口/参数信息：

```text
K01：参数代号
```

规则结构：

```json
{
  "algorithmCode": "TREND_DECREASING",
  "params": {
    "K01": "ZB0011"
  },
  "outputFormat": {
    "success": "",
    "failure": "[失败]递减，{K01}:[{previousValue}->{currentValue}]"
  }
}
```

判定逻辑：

```text
matched = currentValue < previousValue
```

必选输出信息格式：

```text
成功：无信息
失败：[失败]递减，ZB0011:[1.1->1.2]
```

### `TREND_UNCHANGED`：趋势不变判定

用途：判断指定参数是否保持不变。

统一接口/参数信息：

```text
K01：参数代号
```

规则结构：

```json
{
  "algorithmCode": "TREND_UNCHANGED",
  "params": {
    "K01": "ZB0011"
  },
  "outputFormat": {
    "success": "",
    "failure": "[失败]不变，{K01}:[{previousValue}->{currentValue}]"
  }
}
```

判定逻辑：

```text
matched = currentValue == previousValue
```

必选输出信息格式：

```text
成功：无信息
失败：[失败]不变，ZB0011:[1->2]
```

## 6.4 状态类

### `STATUS_IN_VALUES`：给定值命中判定

用途：判断指定参数当前值是否在设定值集合中。

统一接口/参数信息：

```text
K01：参数代号
V01：设定值
```

规则结构：

```json
{
  "algorithmCode": "STATUS_IN_VALUES",
  "params": {
    "K01": "XS0017",
    "V01": "0-禁止"
  },
  "outputFormat": {
    "success": "[成功]状态在给定值中，{K01}:[{currentValue}]",
    "failure": "[失败]状态在给定值中，{K01}:[{currentValue}]≠[{V01}]"
  }
}
```

判定逻辑：

```text
matched = currentValue ∈ V01
```

必选输出信息格式：

```text
成功：[成功]状态在给定值中，XS0017:[0-禁止]
失败：[失败]状态在给定值中，XS0017:[1-使能]≠[0-禁止]
```

### `STATUS_NOT_IN_VALUES`：给定值未命中判定

用途：判断指定参数当前值是否不在设定值集合中。

统一接口/参数信息：

```text
K01：参数代号
V01：设定值
```

规则结构：

```json
{
  "algorithmCode": "STATUS_NOT_IN_VALUES",
  "params": {
    "K01": "XS0017",
    "V01": "0-禁止"
  },
  "outputFormat": {
    "success": "[成功]不状态在给定值中，{K01}:[{currentValue}]≠[{V01}]",
    "failure": "[失败]不状态在给定值中，{K01}:[{currentValue}]"
  }
}
```

判定逻辑：

```text
matched = currentValue ∉ V01
```

必选输出信息格式：

```text
成功：[成功]不状态在给定值中，XS0017:[1-使能]≠[0-禁止]
失败：[失败]不状态在给定值中，XS0017:[1-使能]
```

## 6.5 阈值类

### `THRESHOLD_GTE`：大于等于阈值判定

统一接口/参数信息：

```text
K01：参数代号
V01：设定值
```

规则结构：

```json
{
  "algorithmCode": "THRESHOLD_GTE",
  "params": {
    "K01": "GD008",
    "V01": 6878137
  },
  "outputFormat": {
    "success": "[成功]大于等于,{K01}：[{currentValue}]≥ [{V01}]",
    "failure": "[失败]大于等于,{K01}：[{currentValue}]＜ [{V01}]]"
  }
}
```

判定逻辑：

```text
matched = currentValue >= V01
```

必选输出信息格式：

```text
成功：[成功]大于等于,GD008：[6878200]≥ [6878137]
失败：[失败]大于等于,GD008：[6878132]＜ [6878137]]
```

### `THRESHOLD_LTE`：小于等于阈值判定

统一接口/参数信息：

```text
K01：参数代号
V01：设定值
```

规则结构：

```json
{
  "algorithmCode": "THRESHOLD_LTE",
  "params": {
    "K01": "GD008",
    "V01": 6878137
  },
  "outputFormat": {
    "success": "[成功]小于等于,{K01}：[{currentValue}]≤ [{V01}]",
    "failure": "[失败]小于等于,{K01}：[{currentValue}]＞ [{V01}]]"
  }
}
```

判定逻辑：

```text
matched = currentValue <= V01
```

必选输出信息格式：

```text
成功：[成功]小于等于,GD008：[6878132]≤ [6878137]
失败：[失败]小于等于,GD008：[6878200]＞ [6878137]]
```

### `THRESHOLD_IN_RANGE`：范围内阈值判定

统一接口/参数信息：

```text
K01：参数代号
V01：范围下限值
V02：范围上限值
```

规则结构：

```json
{
  "algorithmCode": "THRESHOLD_IN_RANGE",
  "params": {
    "K01": "XS0020",
    "V01": 254,
    "V02": 256
  },
  "outputFormat": {
    "success": "[成功]区间范围内，{K01}：[{currentValue}]∈[{V01}, {V02}]",
    "failure": "[失败]区间范围内，{K01}：[{currentValue}]∉[{V01}, {V02}]"
  }
}
```

判定逻辑：

```text
matched = V01 <= currentValue <= V02
```

必选输出信息格式：

```text
成功：[成功]区间范围内，XS0020：[255]∈[254, 256]
失败：[失败]区间范围内，XS0020：[225]∉[254, 256]
```

### `THRESHOLD_OUT_OF_RANGE`：范围外阈值判定

统一接口/参数信息：

```text
K01：参数代号
V01：范围下限值
V02：范围上限值
```

规则结构：

```json
{
  "algorithmCode": "THRESHOLD_OUT_OF_RANGE",
  "params": {
    "K01": "XS0020",
    "V01": 254,
    "V02": 256
  },
  "outputFormat": {
    "success": "[成功]区间范围外，{K01}：[{currentValue}]∉[{V01}, {V02}]",
    "failure": "[失败]区间范围外，{K01}：[{currentValue}]∈[{V01}, {V02}]"
  }
}
```

判定逻辑：

```text
matched = currentValue < V01 || currentValue > V02
```

必选输出信息格式：

```text
成功：[成功]区间范围外，XS0020：[225]∉[254, 256]
失败：[失败]区间范围外，XS0020：[255]∈[254, 256]
```

## 6.6 统计类

### `STAT_SLOPE_CHANGE`：斜率变化判定

用途：根据两个参数或序列计算斜率，并判断斜率是否在设定范围内。

统一接口/参数信息：

```text
K01：参数代号1
K02：参数代号2
V01：统计数量
V02：斜率下限
V03：斜率上限
```

规则结构：

```json
{
  "algorithmCode": "STAT_SLOPE_CHANGE",
  "params": {
    "K01": "NS001",
    "K02": "NS002",
    "V01": 10,
    "V02": 0.2,
    "V03": 0.7
  },
  "outputFormat": {
    "success": "[成功]斜率变化，{K01}：[{slope}]∈[{V02},{V03}]",
    "failure": "[失败]斜率变化，{K01}：[{slope}]∉[{V02},{V03}]"
  }
}
```

判定逻辑：

```text
根据 K01、K02 和 V01 取统计窗口数据
计算斜率 slope
matched = V02 <= slope <= V03
```

必选输出信息格式：

```text
成功：[成功]斜率变化，NS001：[0.5]∈[0.2,0.7]
失败：[失败]斜率变化，NS001：[0.1]∉[0.2,0.7]
```

### `STAT_PARAMETER_AGGREGATION`：参数统计判定

用途：对指定参数进行统计计算，并判断统计结果是否在设定范围内。

统一接口/参数信息：

```text
K01：参数代号
V01：计算类型，支持平均值、标准差、方差
V02：统计数量
V03：计算结果下限
V04：计算结果上限
```

规则结构：

```json
{
  "algorithmCode": "STAT_PARAMETER_AGGREGATION",
  "params": {
    "K01": "NS001",
    "V01": "AVG",
    "V02": 10,
    "V03": 1.2,
    "V04": 1.8
  },
  "outputFormat": {
    "success": "[成功]参数统计，{K01}：[{statValue}]∈[{V03},{V04}]",
    "failure": "[失败]参数统计，{K01}：[{statValue}]∉[{V03},{V04}]"
  }
}
```

判定逻辑：

```text
根据 K01 读取最近 V02 个数据
按 V01 指定的计算类型计算统计结果 statValue
matched = V03 <= statValue <= V04
```

必选输出信息格式：

```text
成功：[成功]参数统计，NS001：[1.5]∈[1.2,1.8]
失败：[失败]参数统计，NS001：[1.1]∉[1.2,1.8]
```

## 6.7 多参数计算类

### `MULTI_PARAM_RANGE_CHECK`：多参数范围检测判定

用途：对多个参数进行范围检测。该算法实现方式不一样，不进行接口统一。

统一接口/参数信息：

```text
实现方式不一样，不进行接口统一
```

规则结构示例：

```json
{
  "algorithmCode": "MULTI_PARAM_RANGE_CHECK",
  "params": {
    "items": [
      {
        "K01": "XS0002",
        "V01": 123456791,
        "V02": 123456793
      },
      {
        "K01": "XS0017",
        "V01": "0-禁止"
      }
    ]
  },
  "outputFormat": {
    "success": "[成功]多参数范围检测，{message}",
    "failure": "[失败]多参数范围检测，{message}"
  }
}
```

判定逻辑：

```text
按具体实现配置多个参数、范围或状态条件
逐项判断参数值是否满足对应范围或状态要求
```

必选输出信息格式：

```text
成功：[成功]多参数范围检测，XS0002:123456792∈[123456791, 123456793]，XS0017:0-禁止
失败：[失败]多参数范围检测，XS0009:1-链路2,XS0002:123456792.000∉[123456793.000,123456794.000]
```

### `MULTI_PARAM_ARITHMETIC_EVAL`：双参数算术计算判定

用途：读取两个参数值，执行指定算术运算，并判断运算结果是否在配置范围内。

统一接口/参数信息：

```text
K01：参数代号1
K02：参数代号2
V01：算术运算符号，支持加、减、乘、除等
V02：运算结果上限
V03：运算结果下限
```

规则结构：

```json
{
  "algorithmCode": "MULTI_PARAM_ARITHMETIC_EVAL",
  "params": {
    "K01": "XS0002",
    "K02": "XS0003",
    "V01": "SUB",
    "V02": 1,
    "V03": -1
  },
  "outputFormat": {
    "success": "[成功]双参数算术计算判读，{K01}{operator}{K02}={result}∈[{V03},{V02}]",
    "failure": "[失败]双参数算术计算判读，{K01}{operator}{K02}={result}∉[{V03},{V02}]"
  }
}
```

判定逻辑：

```text
left = value(K01)
right = value(K02)

根据 V01 计算 result
matched = V03 <= result <= V02
```

必选输出信息格式：

```text
成功：[成功]双参数算术计算判读，XS0002-XS0003=0.000∈[-1.000,1.000]
失败：[失败]双参数算术计算判读，XS0002-XS0003=2.000∉[-1.000,1.000]
```

### `MULTI_PARAM_CONDITION_EVAL`：多参数条件判定

用途：根据多个参数组成的业务条件进行判定。该算法实现方式不一样，不进行接口统一。

统一接口/参数信息：

```text
实现方式不一样，不进行接口统一
```

规则结构示例：

```json
{
  "algorithmCode": "MULTI_PARAM_CONDITION_EVAL",
  "params": {
    "conditions": [
      {
        "K01": "NS001",
        "operator": "IN_RANGE",
        "V01": 0.1,
        "V02": 0.3
      }
    ],
    "logic": "AND"
  },
  "outputFormat": {
    "success": "[成功]条件判读，{message}",
    "failure": "[失败]条件判读，{message}"
  }
}
```

判定逻辑：

```text
按具体实现配置条件树或条件列表
逐项读取 K 字段对应的参数值
按 V 字段配置的阈值、范围、状态或比较符号进行判断
```

必选输出信息格式：

```text
成功：[成功]条件判读，NS001:0.2∈[0.1,0.3]
失败：[失败]条件判读，NS001:0.4∉[0.1,0.3]
```

### `MULTI_PARAM_COMPARE_EVAL`：双参数比较判定

用途：读取两个参数值，并按指定比较符号进行比较。

统一接口/参数信息：

```text
K01：参数1代号
K02：参数2代号
V01：比较符号，支持大于、小于、等于、大于等于、小于等于
```

规则结构：

```json
{
  "algorithmCode": "MULTI_PARAM_COMPARE_EVAL",
  "params": {
    "K01": "XS0002",
    "K02": "XS0003",
    "V01": "EQ"
  },
  "outputFormat": {
    "success": "[成功]双参数比较判读，{K01}[{leftValue}]{operator}{K02}[{rightValue}]",
    "failure": "[失败]双参数比较判读，{K01}[{leftValue}]{operator}{K02}[{rightValue}]"
  }
}
```

判定逻辑：

```text
left = value(K01)
right = value(K02)
matched = left V01 right
```

必选输出信息格式：

```text
成功：[成功]双参数比较判读，XS0002[0.1]=XS0003[0.1]
失败：[失败]双参数比较判读，XS0002[0.1]≤XS0003[0.3]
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

`GET /v1/algorithm-definitions` 返回全部 24 个算法及其输入参数定义，供管理端动态生成表单。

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

1. 24 个标准算法全部注册。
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

这些口径全部通过规则参数表达，不新增算法编码。

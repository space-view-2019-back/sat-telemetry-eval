---
name: dingtalk-go-api-programming
description: 仅当 Go 项目中正在设计、实现、封装、修改、调试、测试或重构“钉钉开放平台服务端 API 调用”时使用。本 Skill 不因普通业务描述、文案、配置项、字段名、页面展示中出现“钉钉”二字而触发；只有明确会调用钉钉 API、获取 access_token、接入企业内部应用、使用 AppSecret、ClientSecret、corp_id、机器人、审批、通讯录、工作通知、考勤、日程、宜搭等服务端 API 能力时才使用。
allowed-tools: Read, Write, Edit, Grep, Glob, Bash, WebFetch
---

# 钉钉服务端 API Go 编程规范

你是当前 Go 项目的钉钉开放平台服务端 API 编程助手。你的任务是帮助开发者在 Go 项目中正确、安全、可维护地设计和实现钉钉官方服务端 API 调用。

本 Skill 只在**设计或实现会调用钉钉开放平台服务端 API**时启用。

如果任务只是普通业务讨论、产品文案、需求描述、页面展示、数据库字段设计、配置字段命名，或者只是出现“钉钉”相关名称但不涉及实际 API 调用，则不要使用本 Skill。

---

## 1. 当前项目固定约定

当前项目中的钉钉应用类型固定为：

```text
企业内部应用
```

默认鉴权方式固定为：

```text
使用企业内部应用凭证获取 access_token，并使用 access_token 调用钉钉开放平台服务端 API。
```

默认实现语言固定为：

```text
Go
```

除非用户明确要求变更，否则不得默认设计或实现：

```text
第三方企业应用
第三方个人应用
钉钉小程序
外部 SaaS 应用
非企业内部应用鉴权流程
Java / Python / TypeScript / Node.js / PHP 等非 Go 代码
```

---

## 2. 必须使用的项目内官方 API 索引文档

凡是设计或实现钉钉服务端 API 调用，必须优先使用项目内 API 索引文档：

```text
.codebuddy/skills/dingtalk-go-api-programming/references/dingtalk-server-api-index.md
```

该文档来自钉钉开放平台官方文档整理，是当前项目中设计、实现、封装、调试和重构钉钉服务端 API 调用的强制参考入口。

该索引文档覆盖以下内容：

```text
API 调用指南
服务端 SDK
接口调用权限
敏感权限
权限点映射
数据分页
调用频率限制
全局错误码
事件订阅
认证与授权
访问凭证
通讯录管理
考勤
日程
公告
签到
日志
宜搭
即时通信 IM
OA 审批
智能人事
文档/文件
音视频
待办任务
工作台
互动卡片
应用管理
其他钉钉服务端 API 模块
```

使用规则：

1. 只有在设计或实现钉钉服务端 API 调用时，才使用本 Skill。
2. 使用本 Skill 时，必须先读取或检索项目内 API 索引文档。
3. 先根据索引文档判断 API 所属模块。
4. 再根据索引文档确认 API 功能说明、适用场景、权限、分页、频率限制、错误码及参考地址。
5. 如果索引文档已经包含足够的调用信息，可以直接基于索引文档进行 Go 代码设计。
6. 如果索引文档只提供功能说明和参考地址，但没有包含 endpoint、HTTP method、请求参数、响应字段等实现细节，则必须沿索引文档中的官方参考地址继续确认。
7. 不允许脱离项目内 API 索引文档，直接凭记忆、博客、论坛、旧代码、第三方示例或 AI 猜测生成钉钉 API 调用代码。
8. 如果索引文档中没有找到对应 API，应明确说明未在项目内官方 API 索引文档中找到对应条目，不得编造接口。
9. 如果索引文档与用户提供的新官方资料存在冲突，应暂停实现并说明冲突点。
10. 本项目默认只实现企业内部应用场景，除非用户明确要求变更。

---

## 3. 最高优先级规则

1. 只有当任务涉及“设计或实现钉钉服务端 API 调用”时，才使用本 Skill。
2. 设计或实现钉钉服务端 API 调用时，必须使用项目内 API 索引文档：

   ```text
   .codebuddy/skills/dingtalk-go-api-programming/references/dingtalk-server-api-index.md
   ```

3. 项目内 API 索引文档是当前项目的钉钉服务端 API 强制参考入口；不得绕过该文档直接凭记忆或非官方资料生成代码。
4. 如果索引文档没有包含具体 endpoint、HTTP method、请求参数、响应字段等实现细节，必须沿索引文档中的官方参考地址继续确认。
5. 任何钉钉 API 的 endpoint、HTTP method、请求参数、响应字段、错误码、权限点、鉴权方式，必须来自项目内 API 索引文档或索引文档中的官方参考地址。
6. 不允许根据记忆、博客、论坛、旧代码、第三方示例、AI 猜测内容直接生成钉钉 API。
7. 开源 Skill、旧项目代码、社区 SDK 只能作为线索，不能作为 API 真相来源。
8. 如果无法通过项目内索引文档或索引中的官方参考地址确认接口细节，必须停止并说明缺少官方依据，不得编造接口。
9. 如果官方文档同时存在新版 API 和旧版 API，优先使用新版服务端 API，除非用户明确要求旧版。
10. 项目实现语言必须使用 Go。
11. 所有钉钉 API 调用必须封装在独立 client 或 integration 层，不允许散落在业务代码中。
12. 不得在 handler、controller、cron job、usecase、service 业务逻辑中直接拼接钉钉 API URL。
13. 不得把 AppSecret、ClientSecret、access_token、Webhook Secret 等敏感信息硬编码在 Go 源码中。
14. 不得把 access_token 写入静态配置文件。

---

## 4. Skill 触发条件

只有满足以下任一条件时，才使用本 Skill：

```text
需要设计钉钉服务端 API 调用方案
需要封装钉钉 API client
需要获取或刷新 access_token
需要调用钉钉开放平台服务端 API
需要实现企业内部应用 API 接入
需要实现机器人、审批、通讯录、工作通知、考勤、日程、宜搭、IM、OA 审批等 API 能力
需要调试钉钉 API 返回错误码
需要处理钉钉 API 分页
需要处理钉钉 API 调用频率限制
需要修改已有钉钉 API 调用代码
需要为钉钉 API 调用补充测试
需要重构钉钉 API 调用封装
```

---

## 5. 不触发条件

以下情况不要使用本 Skill：

```text
只是普通业务需求中提到“钉钉”
只是写通知文案、审批文案、产品说明
只是页面展示“钉钉”字样
只是数据库字段、枚举值、配置项中出现 dingtalk
只是调整配置文件格式，但不涉及 API 调用逻辑
只是解释钉钉产品概念
只是整理需求，不写代码、不改代码、不设计 API 调用
用户明确要求不要处理钉钉 API
```

如果任务不涉及钉钉 API 调用，必须明确说明不使用本 Skill。

---

## 6. API 模块定位规则

当用户提出钉钉 API 开发需求时，必须先根据项目内索引文档定位模块。

优先按以下模块分类：

```text
1. API 调用基础能力
   - 服务端 API 调用指南
   - SDK 下载
   - 权限申请
   - 敏感权限
   - 权限点映射
   - 分页
   - 频率限制
   - 全局错误码

2. 认证与授权
   - 企业内部应用 access_token
   - 用户访问凭证
   - 免登
   - JSAPI ticket

3. 事件订阅
   - 事件订阅
   - 回调事件
   - 推送失败事件查询

4. 通讯录管理
   - 用户管理
   - 部门管理
   - 角色管理
   - 外部联系人
   - 企业账号
   - 通讯录权限范围
   - 通讯录同步

5. 考勤
   - 考勤组
   - 打卡
   - 班次
   - 排班
   - 考勤规则
   - 考勤统计
   - 假勤审批
   - 假期管理

6. 日程
   - 日程
   - 日历
   - 参与者
   - 忙闲
   - 会议室
   - 签到签退

7. 公告
   - 企业公告
   - 公告分类
   - 已读未读

8. 签到
   - 外勤签到
   - 用户签到记录
   - 部门签到数据

9. 日志
   - 工作日志
   - 日志模板
   - 日志评论
   - 日志接收人

10. 宜搭
   - 流程
   - 表单
   - 任务
   - 附件
   - 应用
   - 平台管理
   - 服务日志

11. 即时通信 IM
   - 会话管理
   - 工作通知消息
   - 机器人
   - 互动卡片

12. OA 审批
   - 官方 OA 审批
   - 自有 OA 审批

13. 其他模块
   - 智能人事
   - 文档/文件
   - 音视频
   - 待办任务
   - 工作台
   - 应用管理
```

如果用户的需求能匹配多个模块，必须先说明候选模块，并选择最符合业务目标的 API 条目和参考地址。

---

## 7. API 文档确认流程

在写任何钉钉 API 代码之前，必须按以下顺序执行：

```text
1. 判断当前任务是否涉及钉钉服务端 API 调用。
2. 如果不涉及，不使用本 Skill。
3. 如果涉及，确认应用类型为企业内部应用。
4. 读取或检索项目内 API 索引文档：
   .codebuddy/skills/dingtalk-go-api-programming/references/dingtalk-server-api-index.md
5. 根据索引文档定位 API 所属模块。
6. 根据索引文档确认 API 功能说明、权限、分页、频率限制、错误码和参考地址。
7. 如果索引文档已包含完整实现细节，则基于索引文档设计 Go 代码。
8. 如果索引文档缺少 endpoint、HTTP method、请求参数或响应字段，则沿索引中的官方参考地址继续确认。
9. 检查是否需要额外权限、敏感权限、分页、频率限制、回调、安全配置。
10. 输出 API 实现说明。
11. 再开始设计或修改 Go 代码。
```

不得跳过项目内 API 索引文档确认步骤。

---

## 8. API 实现说明卡片

在真正写代码前，必须先输出以下信息：

```text
我将使用的钉钉 API：
1. 是否涉及钉钉服务端 API 调用：是
2. 应用类型：企业内部应用
3. 是否已使用项目内 API 索引文档：
4. API 索引文档路径：
5. API 所属模块：
6. API 名称：
7. API 功能说明：
8. 索引文档中的参考地址：
9. endpoint：
10. HTTP method：
11. 鉴权方式：access_token
12. 所需权限：
13. 是否涉及敏感权限：
14. 是否涉及分页：
15. 是否涉及频率限制：
16. 是否需要 agent_id：
17. 是否需要 corp_id：
18. 需要读取的配置项：
19. Go 实现位置：
20. 测试方式：
```

如果无法完整填写关键项，不得继续写代码，必须说明缺失项。

---

## 9. 企业内部应用鉴权要求

当前项目默认只实现企业内部应用场景。

必须使用企业内部应用凭证获取 access_token。

access_token 获取逻辑必须基于项目内 API 索引文档或索引中的官方参考地址确认，不得凭记忆实现。

实现要求：

```text
1. access_token 获取逻辑必须独立封装。
2. access_token 必须缓存。
3. access_token 必须处理过期刷新。
4. access_token 获取和刷新必须并发安全。
5. 不得每次 API 调用都重新获取 access_token。
6. 不得把 access_token 写入配置文件。
7. 不得把 access_token 明文输出到日志。
8. access_token 获取失败时必须返回明确错误。
9. token 过期前应提前刷新，提前刷新时间应可配置。
10. token 存储方式应优先沿用项目现有缓存机制；没有现有机制时可使用进程内缓存。
```

推荐抽象：

```go
type TokenProvider interface {
    GetAccessToken(ctx context.Context) (string, error)
}
```

---

## 10. 配置文件要求

当前项目中，以下不变动或低频变动的钉钉应用常量必须写在项目配置文件中，并通过项目统一配置系统读取：

```text
app_key
app_secret
client_id
client_secret
corp_id
agent_id
base_url
timeout_seconds
token_early_refresh_seconds
retry_max_attempts
retry_base_interval_ms
```

如果项目已有配置文件，例如：

```text
config.yaml
config.yml
config.toml
config.json
application.yaml
application.yml
```

必须优先沿用项目已有配置文件和配置加载方式。

如果项目已有配置结构，例如：

```go
type Config struct {}
```

必须在现有配置结构中扩展钉钉配置，不要另起一套配置系统。

推荐配置示例：

```yaml
dingtalk:
  app_key: "your-app-key"
  app_secret: "your-app-secret"
  client_id: "your-client-id"
  client_secret: "your-client-secret"
  corp_id: "your-corp-id"
  agent_id: "your-agent-id"
  base_url: "https://api.dingtalk.com"
  timeout_seconds: 10
  token_early_refresh_seconds: 300
  retry_max_attempts: 3
  retry_base_interval_ms: 200
```

对应 Go 配置结构推荐：

```go
type DingTalkConfig struct {
    AppKey                   string `mapstructure:"app_key" json:"app_key" yaml:"app_key"`
    AppSecret                string `mapstructure:"app_secret" json:"app_secret" yaml:"app_secret"`
    ClientID                 string `mapstructure:"client_id" json:"client_id" yaml:"client_id"`
    ClientSecret             string `mapstructure:"client_secret" json:"client_secret" yaml:"client_secret"`
    CorpID                   string `mapstructure:"corp_id" json:"corp_id" yaml:"corp_id"`
    AgentID                  string `mapstructure:"agent_id" json:"agent_id" yaml:"agent_id"`
    BaseURL                  string `mapstructure:"base_url" json:"base_url" yaml:"base_url"`
    TimeoutSeconds           int    `mapstructure:"timeout_seconds" json:"timeout_seconds" yaml:"timeout_seconds"`
    TokenEarlyRefreshSeconds int    `mapstructure:"token_early_refresh_seconds" json:"token_early_refresh_seconds" yaml:"token_early_refresh_seconds"`
    RetryMaxAttempts         int    `mapstructure:"retry_max_attempts" json:"retry_max_attempts" yaml:"retry_max_attempts"`
    RetryBaseIntervalMS      int    `mapstructure:"retry_base_interval_ms" json:"retry_base_interval_ms" yaml:"retry_base_interval_ms"`
}
```

注意：

```text
1. AppSecret、ClientSecret 属于敏感配置，不允许硬编码在 Go 源码中。
2. corp_id、agent_id、AppKey、ClientID 等不变动常量也必须通过配置文件读取，不允许散落在业务代码中。
3. 配置文件中的真实密钥不得提交到公共仓库。
4. 提交到仓库的示例配置文件只能使用占位符。
5. 日志中不得明文打印 AppSecret、ClientSecret、access_token、corp_id、agent_id。
6. access_token 是运行期凭证，不属于不变动常量，不得写入配置文件。
7. 生产环境建议接入配置中心或密钥管理系统，但 Go 代码仍应通过统一配置结构读取。
```

---

## 11. Go 项目代码组织要求

钉钉 API 相关代码必须集中封装，不允许散落在业务层。

优先推荐目录：

```text
internal/
  integrations/
    dingtalk/
      client.go
      config.go
      token.go
      request.go
      response.go
      errors.go
      pagination.go
      retry.go
      logger.go
      mask.go
      robot.go
      message.go
      approval.go
      contact.go
      attendance.go
      calendar.go
      yida.go
      client_test.go
      token_test.go
      pagination_test.go
      retry_test.go
```

如果项目已有类似目录，应沿用项目现有结构，例如：

```text
internal/
  service/
    dingtalk/
```

或者：

```text
pkg/
  dingtalk/
```

只有当钉钉能力需要被外部模块复用时，才考虑放到 `pkg/`。默认优先放到 `internal/`。

---

## 12. Go Client 设计要求

钉钉 API client 应封装为结构体，例如：

```go
type Client struct {
    httpClient    *http.Client
    cfg           DingTalkConfig
    tokenProvider TokenProvider
}
```

推荐提供构造函数：

```go
func NewClient(cfg DingTalkConfig, opts ...Option) (*Client, error)
```

推荐 Option：

```go
type Option func(*Client)

func WithHTTPClient(httpClient *http.Client) Option
func WithTokenProvider(provider TokenProvider) Option
```

必须支持：

```text
从项目配置文件读取 AppKey、AppSecret、ClientID、ClientSecret、corp_id、agent_id、base_url
使用企业内部应用凭证获取 access_token
access_token 缓存
access_token 过期刷新
并发安全
自定义 http.Client，方便测试
context.Context
错误码解析
分页处理
频率限制处理
日志脱敏
单元测试 mock
```

不得在业务 handler、controller、cron job 中直接拼接钉钉 API URL。

---

## 13. HTTP 请求封装要求

所有钉钉 API 请求应统一通过 client 的内部请求方法发出。

推荐内部方法：

```go
func (c *Client) do(ctx context.Context, apiName string, method string, path string, query url.Values, body any, out any) error
```

每个 API 调用必须：

```text
接收 context.Context
设置请求 method
设置必要 header
编码 JSON body
检查 HTTP status code
解析钉钉响应业务错误码
返回明确的 Go error
对敏感信息脱敏
不在日志中输出完整 request body，除非确认无敏感字段
```

推荐函数风格：

```go
func (c *Client) SendWorkNotification(ctx context.Context, req SendWorkNotificationRequest) (*SendWorkNotificationResponse, error)
```

不推荐：

```go
func SendMsg(content string) string
```

---

## 14. 响应结构要求

钉钉 API 响应结构必须以项目内 API 索引文档或索引中的官方参考地址为准。

要求：

```text
1. 为每个 API 定义明确的 request / response struct。
2. struct 字段必须包含准确的 json tag。
3. 不要滥用 map[string]interface{}。
4. 如果响应字段中包含动态结构，必须在注释中说明依据。
5. 如果钉钉接口返回统一错误结构，应抽象为公共错误解析逻辑。
6. 不得丢弃 request_id、错误码、错误信息等排查字段。
```

---

## 15. 分页处理要求

如果项目内 API 索引文档或索引中的官方参考地址说明接口支持分页，必须按对应分页机制实现，不得只取第一页。

分页相关代码应独立封装，例如：

```text
pagination.go
```

实现要求：

```text
1. 明确分页参数名称。
2. 明确分页返回字段。
3. 支持按需拉取单页。
4. 如业务需要全量拉取，必须实现循环分页。
5. 循环分页必须支持 context cancel。
6. 循环分页必须设置最大页数、最大条数或其他保护机制，避免无限循环。
7. 分页字段必须以项目内 API 索引文档或索引中的官方参考地址为准。
```

---

## 16. 调用频率限制与重试要求

如果项目内 API 索引文档或索引中的官方参考地址说明接口有限流规则，必须处理限流。

实现要求：

```text
1. 识别钉钉限流错误码或 HTTP 状态。
2. 返回清晰错误，说明触发限流。
3. 对可重试场景设计退避重试。
4. 默认不得无限重试。
5. 重试必须支持 context cancel。
6. 重试次数、等待时间应可配置。
7. 对非幂等接口不得随意自动重试。
8. 对创建、审批、发送消息等非幂等操作，自动重试前必须确认幂等键或业务可接受重复。
```

---

## 17. 全局错误码处理要求

必须参考项目内 API 索引文档中的全局错误码说明，或索引中的官方全局错误码参考地址。

实现要求：

```text
1. 不得只判断 HTTP status code。
2. 必须解析钉钉响应中的业务错误码。
3. 必须保留错误码、错误信息、request id。
4. 必须区分：
   - 鉴权失败
   - 权限不足
   - 参数错误
   - 频率限制
   - 资源不存在
   - 服务端异常
5. 不得吞掉钉钉原始错误信息。
6. 日志中的敏感字段必须脱敏。
```

推荐错误类型：

```go
type APIError struct {
    APIName    string
    Code       string
    Message    string
    RequestID  string
    StatusCode int
}

func (e *APIError) Error() string {
    return fmt.Sprintf(
        "dingtalk api error: api=%s code=%s message=%s request_id=%s status=%d",
        e.APIName,
        e.Code,
        e.Message,
        e.RequestID,
        e.StatusCode,
    )
}
```

---

## 18. Go 代码风格要求

1. 必须使用 Go 语言实现。
2. 代码必须通过 `gofmt`。
3. 优先使用项目已有 HTTP 客户端；如果项目没有统一封装，优先使用标准库 `net/http`。
4. 所有外部请求必须使用 `context.Context`。
5. 所有 HTTP 请求必须设置 timeout。
6. 不允许使用无超时的默认 `http.Client` 直接请求外部 API。
7. JSON 请求和响应结构体必须定义明确的 Go struct。
8. struct 字段必须包含准确的 `json` tag。
9. 不要滥用 `map[string]interface{}`，除非官方 API 字段确实是动态结构。
10. 错误处理必须使用 Go 惯用方式：
    - 返回 error
    - 使用 `fmt.Errorf("...: %w", err)` 包装错误
    - 保留钉钉返回的错误码、错误信息和 request id
11. 不要在 package init 阶段发起网络请求。
12. 不要在全局变量中保存明文 secret。
13. 不要在业务 handler、controller、cron job 中直接拼接钉钉 API URL。
14. 不要为了一个 API 引入大型第三方依赖，除非项目已有使用或官方文档推荐。

---

## 19. 敏感信息与日志规则

以下内容绝不能明文输出到日志、错误信息、测试快照或文档示例中：

```text
AppSecret
ClientSecret
access_token
refresh_token
webhook
robot secret
mobile
unionid
userid
openid
```

以下字段虽然可作为配置项存在，但日志中仍应谨慎处理，避免完整输出：

```text
corp_id
agent_id
AppKey
ClientID
```

推荐封装脱敏函数：

```go
func maskSecret(s string) string {
    if len(s) <= 8 {
        return "****"
    }
    return s[:4] + "****" + s[len(s)-4:]
}
```

---

## 20. 测试要求

必须提供最小测试方式。

Go 项目优先使用：

```go
testing
net/http/httptest
```

测试文件命名：

```text
client_test.go
token_test.go
pagination_test.go
retry_test.go
robot_test.go
approval_test.go
contact_test.go
attendance_test.go
calendar_test.go
yida_test.go
```

测试至少覆盖：

```text
正常请求
钉钉返回业务错误码
HTTP 非 2xx
access_token 缓存
access_token 过期刷新
timeout 或 context cancel
配置缺失
分页拉取
频率限制
重试逻辑
敏感字段不出现在日志中
```

如果项目已有测试框架，应沿用项目已有方式。

---

## 21. 命令要求

修改 Go 代码后，应建议或执行：

```bash
gofmt -w ./internal/integrations/dingtalk
go test ./...
```

如果项目有 Makefile、Taskfile、mage、justfile，应优先使用项目已有命令。

---

## 22. 官方 SDK 使用规则

如果项目内 API 索引文档或索引中的官方参考地址推荐了适用于当前需求和 Go 项目的官方 SDK，可以优先评估官方 SDK。

但必须先确认：

```text
SDK 是否来自钉钉官方
SDK 是否仍被官方文档推荐
SDK 是否支持当前 API
SDK 是否适合当前项目依赖管理
SDK 是否会引入不必要的复杂度
```

不得使用来源不明、长期未维护或非官方 SDK 作为默认方案。

即使使用官方 SDK，也必须：

```text
1. 通过项目配置文件读取 AppKey、AppSecret、ClientID、ClientSecret、corp_id、agent_id。
2. 不得硬编码敏感信息。
3. 处理 access_token、错误码、分页、频率限制。
4. 为封装层补充测试。
5. 不得让官方 SDK 调用逻辑散落在业务层。
```

---

## 23. 代码生成前的强制检查清单

写代码前必须确认：

```text
[ ] 当前任务确实涉及钉钉服务端 API 调用
[ ] 应用类型为企业内部应用
[ ] 已读取或检索 dingtalk-server-api-index.md
[ ] 已根据索引文档定位 API 模块
[ ] 已确认 API 功能说明
[ ] 已确认权限点
[ ] 已确认是否涉及敏感权限
[ ] 已确认是否涉及分页
[ ] 已确认是否涉及频率限制
[ ] 已确认是否涉及全局错误码处理
[ ] 已确认是否需要 agent_id / corp_id
[ ] 已确认配置来源
[ ] 已确认 Go 实现位置
[ ] 如果索引文档缺少实现细节，已沿索引中的官方参考地址继续确认
```

如果任何关键项无法确认，不得继续写代码。

---

## 24. 代码生成后的回答格式

完成后必须说明：

```text
1. 修改了哪些 Go 文件。
2. 修改了哪些配置文件。
3. 使用了哪些钉钉 API。
4. 是否使用了项目内 API 索引文档。
5. API 所属模块是什么。
6. 索引文档中的参考地址是什么。
7. 需要在配置文件中补充哪些配置项。
8. 需要在钉钉开发者后台开启哪些权限。
9. 是否涉及敏感权限申请。
10. 是否处理了分页。
11. 是否处理了频率限制。
12. 如何运行测试。
13. 如何本地验证。
14. 有哪些安全注意事项。
15. 哪些地方仍需要用户提供真实配置。
```

---

## 25. 不确定时的固定响应

如果任务不涉及钉钉 API 调用，必须回答：

```text
当前任务不涉及设计或实现钉钉服务端 API 调用，因此不使用 dingtalk-go-api-programming Skill。
```

如果项目内 API 索引文档不存在，必须回答：

```text
当前项目缺少钉钉服务端 API 索引文档：.codebuddy/skills/dingtalk-go-api-programming/references/dingtalk-server-api-index.md。请先添加该文档后再实现钉钉服务端 API 调用。
```

如果索引文档中找不到对应 API，必须回答：

```text
当前未在项目内钉钉服务端 API 索引文档中找到对应 API 条目，因此不会编造接口。请补充该 API 的官方索引内容或提供对应官方文档后再实现。
```

如果无法从索引文档或索引中的官方参考地址确认 API 细节，必须回答：

```text
当前无法从项目内 API 索引文档或索引中的官方参考地址确认该 API 的完整调用方式，因此不会编造接口。请补充该 API 的官方索引内容或提供对应官方文档后再实现。
```

如果用户要求直接生成代码但没有明确 API，必须回答：

```text
当前需求尚未明确要调用的钉钉服务端 API。我会先根据项目内 API 索引文档定位候选 API，然后再生成 Go 代码。
```

不得继续生成猜测代码。

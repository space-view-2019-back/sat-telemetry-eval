# AIT遥测数据处理迁移实现计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 将 sat-ait-handle Java 项目的遥测数据处理逻辑完整迁移到当前 Go 项目，包括卫星管理、参数包查询、WebSocket 实时推送、Redis 消息订阅，以及前端从 Vue 到 React 的重构。

**Architecture:** 后端新增 satellite 和 telemetry 两个业务模块，platform 层新增 websocket 和 redis-subscriber 基础设施模块。前端新增 satellite 和 telemetry 两个模块，使用 Zustand 状态管理 + WebSocket Hooks。数据源通过已有的 DataSourceManager 访问 SQL Server 多数据源。

**Tech Stack:** Go + gin + gorilla/websocket + go-redis/v8, React 19 + TypeScript + Ant Design Pro v6 + Zustand + Umi Max 4

---

## 文件结构总览

### 后端新增/修改文件

| 操作 | 文件路径 | 说明 |
|------|---------|------|
| 修改 | `backend/internal/platform/config/config.go` | 新增 WebSocketConfig |
| 新增 | `backend/internal/platform/websocket/hub.go` | 连接管理中心 |
| 新增 | `backend/internal/platform/websocket/handler.go` | WebSocket 连接处理 |
| 新增 | `backend/internal/platform/websocket/message.go` | 消息类型定义 |
| 新增 | `backend/internal/platform/redis-subscriber/subscriber.go` | Redis 消息订阅器 |
| 新增 | `backend/internal/platform/redis-subscriber/handler.go` | 消息处理和分发 |
| 新增 | `backend/internal/modules/satellite/model.go` | G_SATELITE, G_STYLE, G_BATH 实体 |
| 新增 | `backend/internal/modules/satellite/dto.go` | 请求/响应 DTO |
| 新增 | `backend/internal/modules/satellite/repository.go` | 数据访问层（HT2_GLOBAL） |
| 新增 | `backend/internal/modules/satellite/service.go` | 业务逻辑层 |
| 新增 | `backend/internal/modules/satellite/handler.go` | HTTP 入口 |
| 新增 | `backend/internal/modules/satellite/routes.go` | 路由注册 |
| 新增 | `backend/internal/modules/satellite/init.go` | 模块初始化 |
| 新增 | `backend/internal/modules/telemetry/model.go` | B_PARAM, B_PARA_CLASS 等实体 |
| 新增 | `backend/internal/modules/telemetry/dto.go` | 请求/响应 DTO |
| 新增 | `backend/internal/modules/telemetry/repository.go` | 数据访问层（动态数据源） |
| 新增 | `backend/internal/modules/telemetry/service.go` | 业务逻辑层 |
| 新增 | `backend/internal/modules/telemetry/handler.go` | HTTP 入口 |
| 新增 | `backend/internal/modules/telemetry/routes.go` | 路由注册 |
| 新增 | `backend/internal/modules/telemetry/init.go` | 模块初始化 |
| 修改 | `backend/internal/app/dependencies.go` | 注入新模块 |
| 修改 | `backend/internal/app/router.go` | 注册新路由 |
| 修改 | `backend/internal/app/server.go` | 启动 Redis 订阅 |
| 修改 | `backend/go.mod` | 新增 gorilla/websocket 依赖 |
| 修改 | `backend/configs/config.yaml` | 新增 websocket 配置段 |
| 修改 | `backend/configs/config.dev.yaml` | 新增 websocket 配置段 |
| 修改 | `backend/configs/config.test.yaml` | 新增 websocket 配置段 |
| 修改 | `backend/configs/config.prod.yaml` | 新增 websocket 配置段 |

### 前端新增/修改文件

| 操作 | 文件路径 | 说明 |
|------|---------|------|
| 新增 | `frontend/src/modules/satellite/api.ts` | HTTP 请求封装 |
| 新增 | `frontend/src/modules/satellite/types.ts` | 类型定义 |
| 新增 | `frontend/src/modules/satellite/store.ts` | Zustand 状态管理 |
| 新增 | `frontend/src/modules/satellite/routes.tsx` | 路由片段 |
| 新增 | `frontend/src/modules/satellite/pages/SatelliteSelectPage.tsx` | 卫星选择页面 |
| 新增 | `frontend/src/modules/satellite/components/SatelliteCascader.tsx` | 卫星级联选择器 |
| 新增 | `frontend/src/modules/telemetry/api.ts` | HTTP 请求封装 |
| 新增 | `frontend/src/modules/telemetry/types.ts` | 类型定义 |
| 新增 | `frontend/src/modules/telemetry/store.ts` | Zustand 状态管理 |
| 新增 | `frontend/src/modules/telemetry/routes.tsx` | 路由片段 |
| 新增 | `frontend/src/modules/telemetry/hooks/useWebSocket.ts` | 通用 WebSocket Hook |
| 新增 | `frontend/src/modules/telemetry/hooks/useSurveillance.ts` | 监视信息 Hook |
| 新增 | `frontend/src/modules/telemetry/hooks/useFrameInterruptAlarm.ts` | 帧中断报警 Hook |
| 新增 | `frontend/src/modules/telemetry/pages/TelemetryPage.tsx` | 遥测主页面 |
| 新增 | `frontend/src/modules/telemetry/pages/SurveillancePage.tsx` | 监视信息页面 |
| 新增 | `frontend/src/modules/telemetry/components/PackageList.tsx` | 参数包列表 |
| 新增 | `frontend/src/modules/telemetry/components/RealtimeWindow.tsx` | 实时遥测窗口 |
| 新增 | `frontend/src/modules/telemetry/components/SurveillanceTable.tsx` | 监视信息表格 |
| 新增 | `frontend/src/modules/telemetry/components/FrameInterruptAlarmTable.tsx` | 帧中断报警表格 |
| 修改 | `frontend/config/routes.ts` | 注册 satellite, telemetry 路由 |

---


## Task 1: 后端配置更新 - 新增 WebSocketConfig

**Files:**
- Modify: `backend/internal/platform/config/config.go`
- Modify: `backend/configs/config.yaml`, `config.dev.yaml`, `config.test.yaml`, `config.prod.yaml`

- [ ] **Step 1: 在 config.go 的 Config 结构体中新增 WebSocket 字段**

在 `Config` 结构体末尾添加 `WebSocket WebSocketConfig`，并新增结构体定义：

```go
// WebSocketConfig WebSocket配置
type WebSocketConfig struct {
	Path           string `yaml:"path"`
	ReadBufferSize  int    `yaml:"read_buffer_size"`
	WriteBufferSize int    `yaml:"write_buffer_size"`
	CheckOrigin     bool   `yaml:"check_origin"`
}
```

- [ ] **Step 2: 更新所有 config*.yaml 文件，添加 websocket 配置段**

```yaml
websocket:
  path: /socket/ait-info
  read_buffer_size: 1024
  write_buffer_size: 1024
  check_origin: false
```

- [ ] **Step 3: 验证编译通过**

Run: `cd backend && go build ./...`

- [ ] **Step 4: 提交**

```bash
git add backend/internal/platform/config/config.go backend/configs/
git commit -m "feat(config): 新增 WebSocket 配置支持"
```

---

## Task 2: 后端 satellite 模块 - 实体和 DTO

**Files:**
- Create: `backend/internal/modules/satellite/model.go`
- Create: `backend/internal/modules/satellite/dto.go`

- [ ] **Step 1: 创建 model.go**

数据库实体，字段名严格保持与 Java 实体类一致。注意 SYTLE_DB_PASS 列名拼写错误必须保持原样。

```go
package satellite

// Satellite 对应 G_SATELITE 表
type Satellite struct {
	ID        int64  `db:"SATELITE_GUID"`
	ParentID  int64  `db:"PARENT_GUID"`
	Name      string `db:"SATELITE_NAME"`
	Code      string `db:"SATELITE_CODE"`
	SerialNum int64  `db:"SATELITE_SERIALNUM"`
	DbName    string `db:"SATELITE_DB_NAME"`
}

// Style 对应 G_STYLE 表
// 注意: SYTLE_DB_PASS 列名存在拼写错误（数据库原始列名），必须保持一致
type Style struct {
	ID          int64  `db:"STYLE_GUID"`
	Name        string `db:"STYLE_NAME"`
	Code        string `db:"STYLE_CODE"`
	SerialNum   int    `db:"STYLE_SERIALNUM"`
	Desc        string `db:"STYLE_DESC"`
	DbName      string `db:"STYLE_DB_NAME"`
	DbIP        string `db:"STYLE_DB_IP"`
	DbPort      int    `db:"STYLE_DB_PORT"`
	DbUser      string `db:"STYLE_DB_USER"`
	SytleDBPass string `db:"SYTLE_DB_PASS"`
}

// Bath 对应 G_BATH 表
type Bath struct {
	ID        int64  `db:"BATH_GUID"`
	StyleID   int64  `db:"STYLE_GUID"`
	Name      string `db:"BATH_NAME"`
	Code      string `db:"BATH_CODE"`
	SerialNum int    `db:"BATH_SERIALNUM"`
}
```

- [ ] **Step 2: 创建 dto.go**

```go
package satellite

// SatelliteGroupNode 卫星分组节点（级联选择器数据结构）
type SatelliteGroupNode struct {
	Label    string               `json:"label"`
	Value    string               `json:"value"`
	Children []SatelliteGroupNode `json:"children,omitempty"`
}
```

- [ ] **Step 3: 验证编译通过**

Run: `cd backend && go build ./internal/modules/satellite/...`

- [ ] **Step 4: 提交**

```bash
git add backend/internal/modules/satellite/model.go backend/internal/modules/satellite/dto.go
git commit -m "feat(satellite): 新增卫星模块实体和 DTO"
```

---

## Task 3: 后端 satellite 模块 - Repository/Service/Handler/Routes/Init

**Files:**
- Create: `backend/internal/modules/satellite/repository.go`
- Create: `backend/internal/modules/satellite/service.go`
- Create: `backend/internal/modules/satellite/handler.go`
- Create: `backend/internal/modules/satellite/routes.go`
- Create: `backend/internal/modules/satellite/init.go`

- [ ] **Step 1: 创建 repository.go**

使用 DataSourceManager 从主数据源(HT2_GLOBAL)查询 G_STYLE, G_BATH, G_SATELITE。查询方法包括:
- QueryStyles() - 查询所有样式
- QueryBathsByStyleID(styleID) - 根据样式ID查询批次
- QuerySatellitesByParentID(parentID) - 根据父级ID查询卫星
- QueryAllSatellitesWithSerialNum() - 查询所有有序列号的卫星
- QuerySatelliteByID(id) - 根据ID查询单个卫星

SQL 使用 SQL Server 语法 `@p1` 参数占位符。

- [ ] **Step 2: 创建 service.go**

业务逻辑: 查询 G_STYLE -> 遍历查 G_BATH -> 遍历查 G_SATELITE，构建三级树形结构。
对应 Java: SateliteController.queryAuthedSatellite()

- [ ] **Step 3: 创建 handler.go**

HTTP 入口，只负责参数解析和响应组装。GetAuthedSatellites 处理 GET /api/satellite/authed-satellites。

- [ ] **Step 4: 创建 routes.go**

注册路由: satGroup.GET("/authed-satellites", handler.GetAuthedSatellites)

- [ ] **Step 5: 创建 init.go**

NewWithManager(manager) 返回 (*Service, *Handler, error)

- [ ] **Step 6: 验证编译通过**

Run: `cd backend && go build ./internal/modules/satellite/...`

- [ ] **Step 7: 提交**

```bash
git add backend/internal/modules/satellite/
git commit -m "feat(satellite): 实现卫星管理模块完整分层架构"
```


## Task 4: 后端 telemetry 模块 - 实体和 DTO

**Files:**
- Create: `backend/internal/modules/telemetry/model.go`
- Create: `backend/internal/modules/telemetry/dto.go`

- [ ] **Step 1: 创建 model.go**

实体字段严格保持与 Java 实体类一致。

```go
package telemetry

// Param 对应 B_PARAM 表
type Param struct {
	ID          int64  `db:"PARA_GUID"`
	ParaClassID int64  `db:"PARA_CLASS_GUID"`
	ParentID    int64  `db:"PARENT_GUID"`
	Code        string `db:"PARA_CODE"`
	Name        string `db:"PARA_NAME"`
}

// ShowCode 返回参数显示编码: paraCode + "_" + paraName
func (p *Param) ShowCode() string {
	return p.Code + "_" + p.Name
}

// GetPKGCode 返回包编码: paraCode 前2个字符
func (p *Param) GetPKGCode() string {
	if len(p.Code) >= 2 {
		return p.Code[:2]
	}
	return p.Code
}

// ParaClass 对应 B_PARA_CLASS 表
type ParaClass struct {
	ID         int64  `db:"PARA_CLASS_GUID"`
	ParentID   int64  `db:"PARENT_GUID"`
	StyleID    int64  `db:"STYLE_GUID"`
	ClassName  string `db:"CLASS_NAME"`
	ModifyDesc string `db:"MODIFY_DESC"`
}

// ShowCode 返回参数类显示编码
func (pc *ParaClass) ShowCode() string {
	return pc.ClassName + pc.ModifyDesc
}

// GroupKey 返回分组键: parentGuid + "_" + dbName
func (pc *ParaClass) GroupKey(dbName string) string {
	return fmt.Sprintf("%d_%s", pc.ParentID, dbName)
}

// SysClass 对应 B_SYS_CLASS 表
type SysClass struct {
	ID         int64  `db:"SYS_CLASS_GUID"`
	ParentID   int64  `db:"PARENT_GUID"`
	SysName    string `db:"SYS_NAME"`
	SysCode    string `db:"SYS_CODE"`
	ModifyDesc string `db:"MODIFY_DESC"`
}

// ShowCode 返回系统类显示编码
func (sc *SysClass) ShowCode() string {
	return sc.SysName
}

// Pkg 对应 B_PKG 表
type Pkg struct {
	ID      int64  `db:"PKG_GUID"`
	ParentID int64 `db:"PARENT_GUID"`
	PkgCode string `db:"PKG_CODE"`
	PkgFlag string `db:"PKG_FLAG"`
	PkgLen  int    `db:"PKG_LEN"`
	SubMask string `db:"SUB_MASK"`
	SubFlag string `db:"SUB_FLAG"`
	PkgDesc string `db:"PKG_DESC"`
}
```

- [ ] **Step 2: 创建 dto.go**

对应 Java 项目中 SystemClassGroup, PackageGroup, PackageParamGroup。

```go
package telemetry

// ParamGroupRequest 参数包分组请求
type ParamGroupRequest struct {
	SatelliteIds []string `json:"satelliteIds" binding:"required,min=1"`
	Pkg          bool     `json:"pkg"`
}

// SystemClassGroup 系统类分组（对应 Java SystemClassGroup）
type SystemClassGroup struct {
	SysCode       string         `json:"sysCode"`
	PackageGroups []PackageGroup `json:"packageGroups"`
}

// PackageGroup 包分组（对应 Java PackageGroup）
type PackageGroup struct {
	PkgCode  string              `json:"pkgCode"`
	PkgId    map[string]string   `json:"pkgId"`    // satelliteID -> pkgID
	ParamList []PackageParamGroup `json:"paramList"`
}

// PackageParamGroup 包内参数分组（对应 Java PackageParamGroup）
type PackageParamGroup struct {
	Pc      string            `json:"pc"`      // param code
	Pn      string            `json:"pn"`      // param name
	ParamId map[string]string  `json:"paramId"` // satelliteID -> formattedParamId
}
```

- [ ] **Step 3: 验证编译通过**

Run: `cd backend && go build ./internal/modules/telemetry/...`

- [ ] **Step 4: 提交**

```bash
git add backend/internal/modules/telemetry/model.go backend/internal/modules/telemetry/dto.go
git commit -m "feat(telemetry): 新增遥测模块实体和 DTO"
```

---

## Task 5: 后端 telemetry 模块 - Repository/Service/Handler/Routes/Init

**Files:**
- Create: `backend/internal/modules/telemetry/repository.go`
- Create: `backend/internal/modules/telemetry/service.go`
- Create: `backend/internal/modules/telemetry/handler.go`
- Create: `backend/internal/modules/telemetry/routes.go`
- Create: `backend/internal/modules/telemetry/init.go`

- [ ] **Step 1: 创建 repository.go**

使用 DataSourceManager.Execute(styleCode, fn) 在动态数据源上查询 B_SYS_CLASS, B_PARA_CLASS, B_PARAM。
关键方法:
- QuerySysClasses(styleCode) - 查询系统类
- QueryParaClasses(styleCode) - 查询参数类，按 parentGuid 分组
- QueryParams(styleCode) - 查询参数，按 paraCode 前缀分组
- QuerySatelliteDBName(satID) - 从主数据源查卫星的 dbName

- [ ] **Step 2: 创建 service.go**

业务逻辑对应 Java PkgController.paramGroup():
1. 根据 satelliteIds 遍历每个卫星
2. 从主数据源获取卫星的 dbName
3. 在该卫星的动态数据源上查询 B_SYS_CLASS, B_PARA_CLASS, B_PARAM
4. 按 sysCode -> pkgCode -> paramCode 构建树形结构
5. 构建 pkgId 映射 (satelliteID -> pkgID) 和 paramId 映射 (satelliteID -> formattedParamId)

- [ ] **Step 3: 创建 handler.go**

POST /api/telemetry/param-groups 处理 ParamGroupRequest，返回 []SystemClassGroup。

- [ ] **Step 4: 创建 routes.go**

注册路由: telGroup.POST("/param-groups", handler.GetParamGroups)

- [ ] **Step 5: 创建 init.go**

NewWithManager(manager) 返回 (*Service, *Handler, error)

- [ ] **Step 6: 验证编译通过**

Run: `cd backend && go build ./internal/modules/telemetry/...`

- [ ] **Step 7: 提交**

```bash
git add backend/internal/modules/telemetry/
git commit -m "feat(telemetry): 实现遥测模块完整分层架构"
```


## Task 6: 后端 platform/websocket 模块

**Files:**
- Create: `backend/internal/platform/websocket/message.go`
- Create: `backend/internal/platform/websocket/hub.go`
- Create: `backend/internal/platform/websocket/handler.go`

- [ ] **Step 1: 安装 gorilla/websocket 依赖**

```bash
cd backend && go get github.com/gorilla/websocket
```

- [ ] **Step 2: 创建 message.go - 消息类型定义**

MessageType 常量定义（对应 Java AitWebSocketTypeEnum）:
- 0=心跳, 1=指令(监视信息), 2=遥测包, 3=遥测帧, 4=包数据, 5=自定义参数
- 6=帧中断报警, 7=版本日志, 21=延时遥测包, 41=延时包数据

ClientMessage: {type, params} - 客户端发送
ServerMessage: {type, data} - 服务端推送
InstructionData: 监视信息数据结构（对应 Java InstructionLogs）
FrameInterruptData: 帧中断报警数据结构
PackageData: 遥测包数据结构（对应 Java PushPackageDataVo）

- [ ] **Step 3: 创建 hub.go - 连接管理中心**

Hub 结构管理所有客户端连接，按 MessageType 分组广播。
核心方法:
- Register/Unregister: 客户端注册/注销
- SubscribeClient: 将客户端订阅到指定消息类型
- BroadcastToType: 向订阅了指定类型的所有客户端广播
- BroadcastToSubscribedClients: 向订阅了指定卫星的客户端广播
- WritePump: 客户端写消息 goroutine

- [ ] **Step 4: 创建 handler.go - WebSocket 连接处理**

使用 gorilla/websocket Upgrader 处理 HTTP 升级。
readPump 读取客户端消息并分发:
- 心跳(0): 回复 pong
- 指令(1): 订阅监视信息，解析卫星ID
- 帧(3): 订阅帧中断报警
- 包数据(4/41): 订阅包数据，解析卫星ID

- [ ] **Step 5: 验证编译通过**

Run: `cd backend && go build ./internal/platform/websocket/...`

- [ ] **Step 6: 提交**

```bash
git add backend/internal/platform/websocket/ backend/go.mod backend/go.sum
git commit -m "feat(websocket): 实现 WebSocket 连接管理和消息处理"
```

---

## Task 7: 后端 platform/redis-subscriber 模块

**Files:**
- Create: `backend/internal/platform/redis-subscriber/subscriber.go`
- Create: `backend/internal/platform/redis-subscriber/handler.go`

- [ ] **Step 1: 创建 subscriber.go - Redis 消息订阅器**

使用 go-redis/v8 PubSub 订阅遥测消息。
Topic 常量（对应 Java RedisTelemetryTopicRegistrar）:
- MTP:TM:TM_PARAM:{serialNum}:ALL:{48|49} - 遥测参数
- MTP:MTP_SEND_COMMAND:{serialNum} - 发送指令
- MTP:MTP_COMMAND_CACK:{serialNum} - 指令确认
- MTP:MTP_JUDGE_RESULT:{serialNum}:{48|49|50} - 判读结果
- MTP:TM:TM_FRAME:{serialNum} - 遥测帧
- MTP:TM:TM_PACKAGE:{serialNum}:{pkgCode}:{48|49} - 遥测包
- MTP:TM:TM_FRAME:{serialNum}:FRAME_JUMP_ALERT - 帧中断报警

SubscribeAll 方法订阅所有卫星的遥测通道，启动 receiveMessages goroutine。

- [ ] **Step 2: 创建 handler.go - 消息处理和分发**

根据 channel 前缀分发到不同处理方法（对应 Java RedisMessageReceiver）:
- TM_PARAM -> handleTmParam -> 推送 CustomParam(5) + PackageData(4)/DelayedPkgData(41)
- TM_FRAME -> handleTmFrame -> 推送 Frame(3)
- FRAME_JUMP_ALERT -> handleFrameJumpAlert -> 推送 FrameJumpAlert(6)
- TM_PACKAGE -> handleTmPackage -> 推送 TelemetryPackage(2)/DelayedPackage(21)
- MTP_SEND_COMMAND -> handleCommand -> 推送 Instruction(1)
- MTP_COMMAND_CACK -> handleCommandCack -> 推送 Instruction(1)
- MTP_JUDGE_RESULT -> handleJudgeResult -> 推送 Instruction(1)

- [ ] **Step 3: 验证编译通过**

Run: `cd backend && go build ./internal/platform/redis-subscriber/...`

- [ ] **Step 4: 提交**

```bash
git add backend/internal/platform/redis-subscriber/
git commit -m "feat(redis-subscriber): 实现 Redis 消息订阅和分发"
```

---

## Task 8: 后端集成 - 依赖注入和路由注册

**Files:**
- Modify: `backend/internal/app/dependencies.go`
- Modify: `backend/internal/app/router.go`
- Modify: `backend/internal/app/server.go`
- Modify: `backend/go.mod` (via go get)
- Modify: `backend/configs/config.yaml`, `config.dev.yaml`, `config.test.yaml`, `config.prod.yaml`

- [ ] **Step 1: 更新 dependencies.go - 注入新模块**

在 Dependencies 结构体中新增字段，并在 InitDependencies 中初始化:

```go
// 在 Dependencies 结构体中添加
SatelliteHandler   *satellite.Handler
TelemetryHandler   *telemetry.Handler
WSHub              *websocket.Hub
RedisSubscriber    *redissubscriber.Subscriber
```

在 InitDependencies 函数中:

```go
// 初始化 satellite 模块
satSvc, satHandler, err := satellite.NewWithManager(database.Manager)
if err != nil {
    return fmt.Errorf("初始化satellite模块失败: %w", err)
}
_ = satSvc // service 层通过 handler 间接使用
deps.SatelliteHandler = satHandler

// 初始化 telemetry 模块
telSvc, telHandler, err := telemetry.NewWithManager(database.Manager)
if err != nil {
    return fmt.Errorf("初始化telemetry模块失败: %w", err)
}
_ = telSvc
deps.TelemetryHandler = telHandler

// 初始化 WebSocket Hub
wsHub := websocket.NewHub(cfg.WebSocket)
deps.WSHub = wsHub

// 初始化 Redis 订阅器
redisSub := redissubscriber.NewSubscriber(redis.RedisClient, wsHub)
deps.RedisSubscriber = redisSub
```

- [ ] **Step 2: 更新 router.go - 注册新路由**

在 SetupRouter 函数中:

```go
// 卫星模块路由
satellite.RegisterRoutes(authorized, deps.SatelliteHandler)

// 遥测模块路由
telemetry.RegisterRoutes(authorized, deps.TelemetryHandler)

// WebSocket 路由（公共，无需认证）
public.GET(cfg.WebSocket.Path, websocket.HandleWebSocket(deps.WSHub, cfg.WebSocket))
```

- [ ] **Step 3: 更新 server.go - 启动后台服务**

在 StartServer 函数中，在 r.Run() 之前:

```go
// 启动 WebSocket Hub
go deps.WSHub.Run()

// 启动 Redis 消息订阅
if err := deps.RedisSubscriber.SubscribeAll(); err != nil {
    log.Error("Redis消息订阅启动失败", "error", err)
    // 非致命错误，HTTP服务仍可正常运行
}
```

- [ ] **Step 4: 安装 gorilla/websocket 依赖**

```bash
cd backend && go get github.com/gorilla/websocket
```

- [ ] **Step 5: 更新所有 config*.yaml 文件添加 websocket 配置段**

在每个配置文件的 redis 段之后添加:

```yaml
websocket:
  path: /socket/ait-info
  read_buffer_size: 1024
  write_buffer_size: 1024
  check_origin: false
```

- [ ] **Step 6: 验证编译通过**

Run: `cd backend && go build ./...`

- [ ] **Step 7: 提交**

```bash
git add backend/internal/app/ backend/configs/ backend/go.mod backend/go.sum
git commit -m "feat(app): 集成卫星、遥测、WebSocket、Redis订阅模块"
```

---

## Task 9: 前端 satellite 模块

**Files:**
- Create: `frontend/src/modules/satellite/types.ts`
- Create: `frontend/src/modules/satellite/api.ts`
- Create: `frontend/src/modules/satellite/store.ts`
- Create: `frontend/src/modules/satellite/routes.tsx`
- Create: `frontend/src/modules/satellite/components/SatelliteCascader.tsx`
- Create: `frontend/src/modules/satellite/pages/SatelliteSelectPage.tsx`

- [ ] **Step 1: 创建 types.ts - 类型定义**

```typescript
// 卫星级联选择器节点
export interface SatelliteGroupNode {
  label: string;
  value: string;
  children?: SatelliteGroupNode[];
}

// 卫星信息
export interface Satellite {
  id: string;
  name: string;
  code: string;
  serialNum: number;
  dbName: string;
}
```

- [ ] **Step 2: 创建 api.ts - HTTP 请求封装**

```typescript
import { request } from '@umijs/max';

// 获取授权卫星分组
export async function fetchAuthedSatellites() {
  return request<SatelliteGroupNode[]>('/api/satellite/authed-satellites');
}
```

- [ ] **Step 3: 创建 store.ts - Zustand 状态管理**

```typescript
import { create } from 'zustand';
import type { SatelliteGroupNode } from './types';
import { fetchAuthedSatellites } from './api';

interface SatelliteState {
  satelliteGroups: SatelliteGroupNode[];
  selectedSatelliteIds: string[];
  loading: boolean;
  fetchSatelliteGroups: () => Promise<void>;
  setSelectedSatelliteIds: (ids: string[]) => void;
}

export const useSatelliteStore = create<SatelliteState>((set) => ({
  satelliteGroups: [],
  selectedSatelliteIds: [],
  loading: false,
  fetchSatelliteGroups: async () => {
    set({ loading: true });
    try {
      const data = await fetchAuthedSatellites();
      set({ satelliteGroups: data, loading: false });
    } catch (error) {
      set({ loading: false });
      throw error;
    }
  },
  setSelectedSatelliteIds: (ids) => set({ selectedSatelliteIds: ids }),
}));
```

- [ ] **Step 4: 创建 routes.tsx - 路由片段**

```tsx
import type { Route } from '@ant-design/pro-components';

const routes: Route[] = [
  {
    path: '/satellite/select',
    component: '@/modules/satellite/pages/SatelliteSelectPage',
    name: '卫星选择',
  },
];

export default routes;
```

- [ ] **Step 5: 创建 SatelliteCascader.tsx - 卫星级联选择器**

```tsx
import { Cascader } from 'antd';
import type { CascaderProps } from 'antd';
import { useSatelliteStore } from '../store';
import { useEffect } from 'react';

interface SatelliteCascaderProps {
  value?: string[][];
  onChange?: (satelliteIds: string[][]) => void;
  multiple?: boolean;
}

const SatelliteCascader: React.FC<SatelliteCascaderProps> = ({
  value,
  onChange,
  multiple = true,
}) => {
  const { satelliteGroups, loading, fetchSatelliteGroups } = useSatelliteStore();

  useEffect(() => {
    fetchSatelliteGroups();
  }, []);

  const handleChange: CascaderProps['onChange'] = (values) => {
    onChange?.(values as string[][]);
  };

  return (
    <Cascader
      options={satelliteGroups}
      value={value}
      onChange={handleChange}
      multiple={multiple}
      placeholder="请选择卫星"
      loading={loading}
      style={{ width: '100%' }}
      showSearch
    />
  );
};

export default SatelliteCascader;
```

- [ ] **Step 6: 创建 SatelliteSelectPage.tsx - 卫星选择页面**

```tsx
import { PageContainer } from '@ant-design/pro-components';
import { Card, Button } from 'antd';
import { useNavigate } from '@umijs/max';
import { useSatelliteStore } from '../store';
import SatelliteCascader from '../components/SatelliteCascader';

const SatelliteSelectPage: React.FC = () => {
  const navigate = useNavigate();
  const { selectedSatelliteIds, setSelectedSatelliteIds } = useSatelliteStore();

  const handleConfirm = () => {
    if (selectedSatelliteIds.length === 0) return;
    navigate('/telemetry/monitor', {
      state: { satelliteIds: selectedSatelliteIds },
    });
  };

  return (
    <PageContainer title="卫星选择">
      <Card>
        <SatelliteCascader
          value={selectedSatelliteIds}
          onChange={setSelectedSatelliteIds}
        />
        <Button
          type="primary"
          onClick={handleConfirm}
          disabled={selectedSatelliteIds.length === 0}
          style={{ marginTop: 16 }}
        >
          确认选择
        </Button>
      </Card>
    </PageContainer>
  );
};

export default SatelliteSelectPage;
```

- [ ] **Step 7: 验证前端编译通过**

Run: `cd frontend && npx tsc --noEmit`

- [ ] **Step 8: 提交**

```bash
git add frontend/src/modules/satellite/
git commit -m "feat(frontend/satellite): 实现卫星选择模块"
```

---

## Task 10: 前端 telemetry 模块

**Files:**
- Create: `frontend/src/modules/telemetry/types.ts`
- Create: `frontend/src/modules/telemetry/api.ts`
- Create: `frontend/src/modules/telemetry/store.ts`
- Create: `frontend/src/modules/telemetry/routes.tsx`
- Create: `frontend/src/modules/telemetry/hooks/useWebSocket.ts`
- Create: `frontend/src/modules/telemetry/hooks/useSurveillance.ts`
- Create: `frontend/src/modules/telemetry/hooks/useFrameInterruptAlarm.ts`
- Create: `frontend/src/modules/telemetry/components/PackageList.tsx`
- Create: `frontend/src/modules/telemetry/components/RealtimeWindow.tsx`
- Create: `frontend/src/modules/telemetry/components/SurveillanceTable.tsx`
- Create: `frontend/src/modules/telemetry/components/FrameInterruptAlarmTable.tsx`
- Create: `frontend/src/modules/telemetry/pages/TelemetryPage.tsx`
- Create: `frontend/src/modules/telemetry/pages/SurveillancePage.tsx`

- [ ] **Step 1: 创建 types.ts - 类型定义**

```typescript
// WebSocket 消息类型枚举
export enum WSMessageType {
  Heartbeat = 0,
  Instruction = 1,
  TelemetryPackage = 2,
  Frame = 3,
  PackageData = 4,
  CustomParam = 5,
  FrameJumpAlert = 6,
  VersionLog = 7,
  DelayedPackage = 21,
  DelayedPkgData = 41,
}

// 客户端发送消息
export interface ClientMessage {
  type: WSMessageType;
  params?: string;
}

// 服务端推送消息
export interface ServerMessage {
  type: WSMessageType;
  data: any;
}

// 监视信息数据（对应 Java InstructionLogs）
export interface InstructionData {
  waterId: string;
  starCode: string;
  starName: string;
  commandCode: string;
  commandDataBlock: string;
  sendType: string;
  cackDesc: string;
  sendCommandTime: string;
  cackCommandTime: string;
  commandResult: number;
  judgeLogs?: Record<string, JudgeLog>;
}

export interface JudgeLog {
  judgeType: number;
  judgeResultDesc: string;
  judgeResult: number;
  starCode: string;
}

// 帧中断报警数据
export interface FrameInterruptData {
  starCode: string;
  starName: string;
  alertContent: string;
  alertTime: string;
  frameNum: number;
}

// 遥测包数据（对应 Java PushPackageDataVo）
export interface PackageData {
  satelliteId: string;
  pkgCode: string;
  params: ParamValue[];
  timestamp: string;
}

export interface ParamValue {
  paramCode: string;
  paramName: string;
  value: string;
  rawValue?: string;
}

// 参数包分组响应
export interface ParamGroupRes {
  sysCode: string;
  packageGroups: PackageGroup[];
}

export interface PackageGroup {
  pkgCode: string;
  pkgId: Record<string, string>;
  paramList: PackageParamGroup[];
}

export interface PackageParamGroup {
  pc: string;
  pn: string;
  paramId: Record<string, string>;
}

// 显示类型
export type ShowType = 'paramValue' | 'rawValue' | 'paramValueAndRawValue';
```

- [ ] **Step 2: 创建 api.ts - HTTP 请求封装**

```typescript
import { request } from '@umijs/max';
import type { ParamGroupRes } from './types';

// 获取参数包分组
export async function fetchParamGroups(satelliteIds: string[], pkg: boolean = true) {
  return request<ParamGroupRes[]>('/api/telemetry/param-groups', {
    method: 'POST',
    data: { satelliteIds, pkg },
  });
}
```

- [ ] **Step 3: 创建 store.ts - Zustand 状态管理**

```typescript
import { create } from 'zustand';
import type {
  ParamGroupRes,
  ShowType,
  InstructionData,
  FrameInterruptData,
  PackageData,
} from './types';

interface TelemetryState {
  selectedPackages: ParamGroupRes[];
  showType: ShowType;
  surveillanceData: InstructionData[];
  frameInterruptAlarmData: FrameInterruptData[];
  realtimeData: Record<string, PackageData[]>;
  paramGroups: ParamGroupRes[];
  setSelectedPackages: (packages: ParamGroupRes[]) => void;
  setShowType: (type: ShowType) => void;
  addSurveillanceData: (data: InstructionData) => void;
  addFrameInterruptAlarmData: (data: FrameInterruptData) => void;
  updateRealtimeData: (pkgCode: string, data: PackageData) => void;
  setParamGroups: (groups: ParamGroupRes[]) => void;
  clearData: () => void;
}

export const useTelemetryStore = create<TelemetryState>((set, get) => ({
  selectedPackages: [],
  showType: 'paramValue',
  surveillanceData: [],
  frameInterruptAlarmData: [],
  realtimeData: {},
  paramGroups: [],
  setSelectedPackages: (packages) => set({ selectedPackages: packages }),
  setShowType: (type) => set({ showType: type }),
  addSurveillanceData: (data) =>
    set((state) => ({
      surveillanceData: [data, ...state.surveillanceData].slice(0, 500),
    })),
  addFrameInterruptAlarmData: (data) =>
    set((state) => ({
      frameInterruptAlarmData: [data, ...state.frameInterruptAlarmData].slice(0, 500),
    })),
  updateRealtimeData: (pkgCode, data) =>
    set((state) => ({
      realtimeData: {
        ...state.realtimeData,
        [pkgCode]: [data, ...(state.realtimeData[pkgCode] || [])].slice(0, 100),
      },
    })),
  setParamGroups: (groups) => set({ paramGroups: groups }),
  clearData: () =>
    set({
      surveillanceData: [],
      frameInterruptAlarmData: [],
      realtimeData: {},
    }),
}));
```

- [ ] **Step 4: 创建 hooks/useWebSocket.ts - 通用 WebSocket Hook**

```typescript
import { useEffect, useRef, useCallback } from 'react';
import { WSMessageType, type ClientMessage, type ServerMessage } from '../types';

interface UseWebSocketOptions {
  url: string;
  onMessage?: (msg: ServerMessage) => void;
  onOpen?: () => void;
  onClose?: () => void;
  onError?: (err: Event) => void;
  autoReconnect?: boolean;
  reconnectInterval?: number;
}

export function useWebSocket(options: UseWebSocketOptions) {
  const {
    url,
    onMessage,
    onOpen,
    onClose,
    onError,
    autoReconnect = true,
    reconnectInterval = 3000,
  } = options;

  const wsRef = useRef<WebSocket | null>(null);
  const reconnectTimerRef = useRef<ReturnType<typeof setTimeout>>();

  const connect = useCallback(() => {
    const ws = new WebSocket(url);
    wsRef.current = ws;

    ws.onopen = () => {
      console.log('[WebSocket] 连接已建立');
      onOpen?.();
      // 发送心跳
      send({ type: WSMessageType.Heartbeat });
    };

    ws.onmessage = (event) => {
      try {
        const msg: ServerMessage = JSON.parse(event.data);
        if (msg.type === WSMessageType.Heartbeat) return;
        onMessage?.(msg);
      } catch (e) {
        console.error('[WebSocket] 消息解析失败:', e);
      }
    };

    ws.onclose = () => {
      console.log('[WebSocket] 连接已关闭');
      onClose?.();
      if (autoReconnect) {
        reconnectTimerRef.current = setTimeout(connect, reconnectInterval);
      }
    };

    ws.onerror = (err) => {
      console.error('[WebSocket] 错误:', err);
      onError?.(err);
    };
  }, [url, onMessage, onOpen, onClose, onError, autoReconnect, reconnectInterval]);

  const send = useCallback((msg: ClientMessage) => {
    if (wsRef.current?.readyState === WebSocket.OPEN) {
      wsRef.current.send(JSON.stringify(msg));
    }
  }, []);

  const disconnect = useCallback(() => {
    if (reconnectTimerRef.current) {
      clearTimeout(reconnectTimerRef.current);
    }
    wsRef.current?.close();
  }, []);

  useEffect(() => {
    connect();
    return () => disconnect();
  }, [connect, disconnect]);

  return { send, disconnect, ws: wsRef };
}
```

- [ ] **Step 5: 创建 hooks/useSurveillance.ts - 监视信息 Hook**

```typescript
import { useCallback } from 'react';
import { useWebSocket } from './useWebSocket';
import { useTelemetryStore } from '../store';
import { WSMessageType, type ServerMessage, type InstructionData } from '../types';

export function useSurveillance(satelliteIds: string[]) {
  const addSurveillanceData = useTelemetryStore((s) => s.addSurveillanceData);

  const wsUrl = `${process.env.VITE_APP_WEBSOCKET_URL || 'ws://localhost:8001'}/socket/ait-info`;

  const handleMessage = useCallback(
    (msg: ServerMessage) => {
      if (msg.type === WSMessageType.Instruction) {
        addSurveillanceData(msg.data as InstructionData);
      }
    },
    [addSurveillanceData],
  );

  const { send } = useWebSocket({
    url: wsUrl,
    onMessage: handleMessage,
    onOpen: () => {
      // 订阅监视信息
      send({
        type: WSMessageType.Instruction,
        params: satelliteIds.join(','),
      });
    },
  });

  return { send };
}
```

- [ ] **Step 6: 创建 hooks/useFrameInterruptAlarm.ts - 帧中断报警 Hook**

```typescript
import { useCallback } from 'react';
import { useWebSocket } from './useWebSocket';
import { useTelemetryStore } from '../store';
import { WSMessageType, type ServerMessage, type FrameInterruptData } from '../types';

export function useFrameInterruptAlarm() {
  const addFrameInterruptAlarmData = useTelemetryStore((s) => s.addFrameInterruptAlarmData);

  const wsUrl = `${process.env.VITE_APP_WEBSOCKET_URL || 'ws://localhost:8001'}/socket/ait-info`;

  const handleMessage = useCallback(
    (msg: ServerMessage) => {
      if (msg.type === WSMessageType.FrameJumpAlert) {
        addFrameInterruptAlarmData(msg.data as FrameInterruptData);
      }
    },
    [addFrameInterruptAlarmData],
  );

  const { send } = useWebSocket({
    url: wsUrl,
    onMessage: handleMessage,
    onOpen: () => {
      // 订阅帧中断报警
      send({ type: WSMessageType.Frame });
    },
  });

  return { send };
}
```

- [ ] **Step 7: 创建 PackageList.tsx - 参数包列表**

```tsx
import { Tree, Spin } from 'antd';
import type { DataNode } from 'antd/es/tree';
import { useEffect, useState } from 'react';
import { fetchParamGroups } from '../api';
import type { ParamGroupRes } from '../types';
import { useTelemetryStore } from '../store';

interface PackageListProps {
  satelliteIds: string[];
  onSelectionChange: (packages: ParamGroupRes[]) => void;
}

const PackageList: React.FC<PackageListProps> = ({ satelliteIds, onSelectionChange }) => {
  const [loading, setLoading] = useState(false);
  const [treeData, setTreeData] = useState<DataNode[]>([]);
  const { paramGroups, setParamGroups } = useTelemetryStore();

  useEffect(() => {
    if (satelliteIds.length === 0) return;

    const load = async () => {
      setLoading(true);
      try {
        const data = await fetchParamGroups(satelliteIds);
        setParamGroups(data);
        setTreeData(buildTreeData(data));
      } finally {
        setLoading(false);
      }
    };
    load();
  }, [satelliteIds]);

  const buildTreeData = (groups: ParamGroupRes[]): DataNode[] => {
    return groups.map((sysGroup) => ({
      title: sysGroup.sysCode,
      key: sysGroup.sysCode,
      children: sysGroup.packageGroups.map((pkg) => ({
        title: pkg.pkgCode,
        key: `${sysGroup.sysCode}-${pkg.pkgCode}`,
        children: pkg.paramList.map((param) => ({
          title: `${param.pc} (${param.pn})`,
          key: `${sysGroup.sysCode}-${pkg.pkgCode}-${param.pc}`,
        })),
      })),
    }));
  };

  const handleCheck: any = (_: any, info: any) => {
    // 根据选中的节点提取对应的 paramGroups
    const selectedKeys = info.checkedKeys as string[];
    const selected = paramGroups.filter((sysGroup) =>
      selectedKeys.includes(sysGroup.sysCode),
    );
    onSelectionChange(selected);
  };

  return (
    <Spin spinning={loading}>
      <Tree
        checkable
        treeData={treeData}
        onCheck={handleCheck}
        defaultExpandAll={false}
        height={400}
        style={{ overflow: 'auto' }}
      />
    </Spin>
  );
};

export default PackageList;
```

- [ ] **Step 8: 创建 RealtimeWindow.tsx - 实时遥测窗口**

```tsx
import { ProTable } from '@ant-design/pro-components';
import type { ProColumns } from '@ant-design/pro-components';
import { useTelemetryStore } from '../store';
import type { ShowType, ParamValue } from '../types';

interface RealtimeWindowProps {
  pkgCode: string;
  satelliteId: string;
}

const RealtimeWindow: React.FC<RealtimeWindowProps> = ({ pkgCode, satelliteId }) => {
  const { realtimeData, showType } = useTelemetryStore();
  const data = realtimeData[pkgCode] || [];

  const columns: ProColumns<ParamValue>[] = [
    { title: '参数编码', dataIndex: 'paramCode', key: 'paramCode', width: 200 },
    { title: '参数名称', dataIndex: 'paramName', key: 'paramName', width: 200 },
    ...(showType === 'paramValue' || showType === 'paramValueAndRawValue'
      ? [{ title: '工程值', dataIndex: 'value', key: 'value', width: 150 }]
      : []),
    ...(showType === 'rawValue' || showType === 'paramValueAndRawValue'
      ? [{ title: '源码值', dataIndex: 'rawValue', key: 'rawValue', width: 150 }]
      : []),
  ];

  const latestData = data.length > 0 ? data[0].params : [];

  return (
    <ProTable<ParamValue>
      columns={columns}
      dataSource={latestData}
      rowKey="paramCode"
      search={false}
      options={false}
      pagination={false}
      size="small"
      scroll={{ y: 300 }}
      headerTitle={`包 ${pkgCode} - 卫星 ${satelliteId}`}
    />
  );
};

export default RealtimeWindow;
```

- [ ] **Step 9: 创建 SurveillanceTable.tsx - 监视信息表格**

```tsx
import { ProTable } from '@ant-design/pro-components';
import type { ProColumns } from '@ant-design/pro-components';
import type { InstructionData } from '../types';

interface SurveillanceTableProps {
  data: InstructionData[];
  height?: number;
}

const SurveillanceTable: React.FC<SurveillanceTableProps> = ({ data, height = 400 }) => {
  const columns: ProColumns<InstructionData>[] = [
    { title: '卫星名称', dataIndex: 'starName', key: 'starName', width: 120 },
    { title: '卫星编码', dataIndex: 'starCode', key: 'starCode', width: 120 },
    { title: '命令代码', dataIndex: 'commandCode', key: 'commandCode', width: 150 },
    { title: '发送类型', dataIndex: 'sendType', key: 'sendType', width: 100 },
    { title: '返回描述', dataIndex: 'cackDesc', key: 'cackDesc', width: 200 },
    { title: '发送时间', dataIndex: 'sendCommandTime', key: 'sendCommandTime', width: 180 },
    { title: '返回时间', dataIndex: 'cackCommandTime', key: 'cackCommandTime', width: 180 },
    {
      title: '前判',
      key: 'preJudge',
      width: 150,
      render: (_, record) => record.judgeLogs?.['48']?.judgeResultDesc || '-',
    },
    {
      title: '后判',
      key: 'postJudge',
      width: 150,
      render: (_, record) => record.judgeLogs?.['49']?.judgeResultDesc || '-',
    },
  ];

  return (
    <ProTable<InstructionData>
      columns={columns}
      dataSource={data}
      rowKey="waterId"
      search={false}
      options={false}
      pagination={{ pageSize: 50 }}
      size="small"
      scroll={{ y: height }}
      headerTitle="监视信息"
    />
  );
};

export default SurveillanceTable;
```

- [ ] **Step 10: 创建 FrameInterruptAlarmTable.tsx - 帧中断报警表格**

```tsx
import { ProTable } from '@ant-design/pro-components';
import type { ProColumns } from '@ant-design/pro-components';
import type { FrameInterruptData } from '../types';

interface FrameInterruptAlarmTableProps {
  data: FrameInterruptData[];
  height?: number;
}

const FrameInterruptAlarmTable: React.FC<FrameInterruptAlarmTableProps> = ({
  data,
  height = 400,
}) => {
  const columns: ProColumns<FrameInterruptData>[] = [
    { title: '卫星编码', dataIndex: 'starCode', key: 'starCode', width: 120 },
    { title: '卫星名称', dataIndex: 'starName', key: 'starName', width: 120 },
    { title: '报警内容', dataIndex: 'alertContent', key: 'alertContent', width: 300 },
    { title: '帧号', dataIndex: 'frameNum', key: 'frameNum', width: 100 },
    { title: '报警时间', dataIndex: 'alertTime', key: 'alertTime', width: 180 },
  ];

  return (
    <ProTable<FrameInterruptData>
      columns={columns}
      dataSource={data}
      rowKey={(r) => `${r.starCode}-${r.frameNum}-${r.alertTime}`}
      search={false}
      options={false}
      pagination={{ pageSize: 50 }}
      size="small"
      scroll={{ y: height }}
      headerTitle="帧中断报警"
    />
  );
};

export default FrameInterruptAlarmTable;
```

- [ ] **Step 11: 创建 TelemetryPage.tsx - 遥测主页面**

```tsx
import { PageContainer } from '@ant-design/pro-components';
import { Card, Row, Col, Select } from 'antd';
import { useLocation } from '@umijs/max';
import { useTelemetryStore } from '../store';
import { useWebSocket } from '../hooks/useWebSocket';
import PackageList from '../components/PackageList';
import RealtimeWindow from '../components/RealtimeWindow';
import SurveillanceTable from '../components/SurveillanceTable';
import FrameInterruptAlarmTable from '../components/FrameInterruptAlarmTable';
import {
  WSMessageType,
  type ServerMessage,
  type InstructionData,
  type FrameInterruptData,
  type PackageData,
  type ShowType,
} from '../types';

const TelemetryPage: React.FC = () => {
  const location = useLocation();
  const satelliteIds = (location.state as any)?.satelliteIds || [];

  const {
    showType,
    setShowType,
    surveillanceData,
    frameInterruptAlarmData,
    selectedPackages,
    setSelectedPackages,
    addSurveillanceData,
    addFrameInterruptAlarmData,
    updateRealtimeData,
  } = useTelemetryStore();

  const wsUrl = `${process.env.VITE_APP_WEBSOCKET_URL || 'ws://localhost:8001'}/socket/ait-info`;

  const handleMessage = (msg: ServerMessage) => {
    switch (msg.type) {
      case WSMessageType.Instruction:
        addSurveillanceData(msg.data as InstructionData);
        break;
      case WSMessageType.FrameJumpAlert:
        addFrameInterruptAlarmData(msg.data as FrameInterruptData);
        break;
      case WSMessageType.PackageData:
      case WSMessageType.DelayedPkgData:
        updateRealtimeData(msg.data.pkgCode, msg.data as PackageData);
        break;
    }
  };

  const { send } = useWebSocket({
    url: wsUrl,
    onMessage: handleMessage,
    onOpen: () => {
      if (satelliteIds.length > 0) {
        send({ type: WSMessageType.Instruction, params: satelliteIds.join(',') });
      }
    },
  });

  return (
    <PageContainer title="遥测监控">
      <Row gutter={16}>
        <Col span={6}>
          <Card title="参数包" size="small">
            <PackageList
              satelliteIds={satelliteIds}
              onSelectionChange={setSelectedPackages}
            />
          </Card>
        </Col>
        <Col span={18}>
          <Card
            title="实时遥测"
            size="small"
            extra={
              <Select<ShowType>
                value={showType}
                onChange={setShowType}
                options={[
                  { label: '工程值', value: 'paramValue' },
                  { label: '源码值', value: 'rawValue' },
                  { label: '工程值+源码值', value: 'paramValueAndRawValue' },
                ]}
                style={{ width: 160 }}
              />
            }
          >
            {selectedPackages.map((group) =>
              group.packageGroups.map((pkg) => (
                <RealtimeWindow
                  key={pkg.pkgCode}
                  pkgCode={pkg.pkgCode}
                  satelliteId={satelliteIds[0] || ''}
                />
              )),
            )}
          </Card>
          <Card title="监视信息" size="small" style={{ marginTop: 16 }}>
            <SurveillanceTable data={surveillanceData} height={300} />
          </Card>
          <Card title="帧中断报警" size="small" style={{ marginTop: 16 }}>
            <FrameInterruptAlarmTable data={frameInterruptAlarmData} height={300} />
          </Card>
        </Col>
      </Row>
    </PageContainer>
  );
};

export default TelemetryPage;
```

- [ ] **Step 12: 创建 SurveillancePage.tsx - 监视信息页面（独立页面）**

```tsx
import { PageContainer } from '@ant-design/pro-components';
import { Card } from 'antd';
import { useLocation } from '@umijs/max';
import { useSurveillance } from '../hooks/useSurveillance';
import { useTelemetryStore } from '../store';
import SurveillanceTable from '../components/SurveillanceTable';

const SurveillancePage: React.FC = () => {
  const location = useLocation();
  const satelliteIds = (location.state as any)?.satelliteIds || [];
  const { surveillanceData } = useTelemetryStore();

  useSurveillance(satelliteIds);

  return (
    <PageContainer title="监视信息">
      <Card>
        <SurveillanceTable data={surveillanceData} height={600} />
      </Card>
    </PageContainer>
  );
};

export default SurveillancePage;
```

- [ ] **Step 13: 创建 routes.tsx - 路由片段**

```tsx
import type { Route } from '@ant-design/pro-components';

const routes: Route[] = [
  {
    path: '/telemetry/monitor',
    component: '@/modules/telemetry/pages/TelemetryPage',
    name: '遥测监控',
  },
  {
    path: '/telemetry/surveillance',
    component: '@/modules/telemetry/pages/SurveillancePage',
    name: '监视信息',
  },
];

export default routes;
```

- [ ] **Step 14: 验证前端编译通过**

Run: `cd frontend && npx tsc --noEmit`

- [ ] **Step 15: 提交**

```bash
git add frontend/src/modules/telemetry/
git commit -m "feat(frontend/telemetry): 实现遥测数据模块"
```

---

## Task 11: 前端路由注册

**Files:**
- Modify: `frontend/config/routes.ts`

- [ ] **Step 1: 注册 satellite 和 telemetry 路由**

在 routes.ts 的 children 数组中，在现有路由之后添加:

```typescript
// 在 authorized group 的 children 中添加
{
  path: '/satellite',
  name: '卫星管理',
  icon: 'CloudOutlined',
  routes: [
    {
      path: '/satellite/select',
      name: '卫星选择',
      component: '@/modules/satellite/pages/SatelliteSelectPage',
    },
  ],
},
{
  path: '/telemetry',
  name: '遥测监控',
  icon: 'DashboardOutlined',
  routes: [
    {
      path: '/telemetry/monitor',
      name: '遥测监控',
      component: '@/modules/telemetry/pages/TelemetryPage',
    },
    {
      path: '/telemetry/surveillance',
      name: '监视信息',
      component: '@/modules/telemetry/pages/SurveillancePage',
    },
  ],
},
```

- [ ] **Step 2: 验证前端编译通过**

Run: `cd frontend && npx tsc --noEmit`

- [ ] **Step 3: 提交**

```bash
git add frontend/config/routes.ts
git commit -m "feat(frontend/routes): 注册卫星管理和遥测监控路由"
```

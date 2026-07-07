# AIT遥测数据处理迁移设计文档

## 1. 概述

本文档描述将 `sat-ait-handle` Java项目的遥测数据处理逻辑迁移到当前Go项目 `sat-telemetry-eval` 的设计方案。

### 1.1 迁移范围

- 卫星管理功能
- 参数包分组查询
- WebSocket实时数据推送
- Redis消息订阅和处理
- 前端页面重构（Vue → React）

### 1.2 技术选型

| 组件 | 源项目技术 | 目标项目技术 |
|------|-----------|-------------|
| 后端语言 | Java (Spring Boot) | Go |
| WebSocket库 | Netty | gorilla/websocket |
| Redis客户端 | Spring Data Redis | go-redis/v9 |
| 前端框架 | Vue 3 + Element Plus | React + Ant Design Pro |
| 状态管理 | Pinia | Zustand |
| 数据库 | SQL Server (多数据源) | PostgreSQL + 多数据源 |

---

## 2. 模块设计

### 2.1 后端模块结构

```
backend/internal/
├── app/                          # 应用装配层
│   ├── server.go                 # HTTP服务启动
│   ├── router.go                 # 路由统一装配
│   ├── bootstrap.go              # 应用初始化
│   └── dependencies.go           # 依赖注入
├── shared/                       # 通用能力
│   ├── response/                 # 统一响应
│   ├── errors/                   # 错误码
│   └── utils/                    # 通用工具
├── platform/                     # 基础设施能力
│   ├── config/                   # 配置读取
│   ├── database/                 # PostgreSQL初始化
│   ├── redis/                    # Redis初始化
│   ├── logger/                   # 日志初始化
│   ├── websocket/                # WebSocket基础设施
│   │   ├── hub.go                # 连接管理中心
│   │   ├── handler.go            # WebSocket连接处理
│   │   └── message.go            # 消息处理
│   └── redis-subscriber/         # Redis消息订阅
│       ├── subscriber.go         # 消息订阅器
│       └── handler.go            # 消息处理器
└── modules/                      # 业务模块
    ├── satellite/                # 卫星管理模块
    │   ├── handler.go            # HTTP入口
    │   ├── service.go            # 业务逻辑层
    │   ├── repository.go         # 数据访问层
    │   ├── model.go              # 数据库实体
    │   ├── dto.go                # 请求与响应数据结构
    │   └── routes.go             # 模块路由注册
    └── telemetry/                # 遥测数据模块
        ├── handler.go            # HTTP入口
        ├── service.go            # 业务逻辑层
        ├── repository.go         # 数据访问层
        ├── model.go              # 数据库实体
        ├── dto.go                # 请求与响应数据结构
        └── routes.go             # 模块路由注册
```

### 2.2 前端模块结构

```
frontend/src/modules/
├── satellite/                      # 卫星管理前端模块
│   ├── api.ts                      # 模块所有HTTP请求封装
│   ├── types.ts                    # DTO、领域模型、枚举
│   ├── store.ts                    # 模块状态管理
│   ├── routes.tsx                  # 模块路由片段
│   ├── pages/                      # 页面级组件，仅供本模块路由使用
│   │   └── SatelliteSelectPage.tsx # 卫星选择页面
│   └── components/                 # 模块内可复用组件
│       └── SatelliteCascader.tsx   # 卫星级联选择器
└── telemetry/                      # 遥测数据前端模块
    ├── api.ts                      # 模块所有HTTP请求封装
    ├── types.ts                    # DTO、领域模型、枚举
    ├── store.ts                    # 模块状态管理
    ├── routes.tsx                  # 模块路由片段
    ├── pages/                      # 页面级组件，仅供本模块路由使用
    │   ├── TelemetryPage.tsx       # 遥测主页面
    │   └── SurveillancePage.tsx    # 监视信息页面
    └── components/                 # 模块内可复用组件
        ├── PackageList.tsx         # 参数包列表
        ├── RealtimeWindow.tsx      # 实时遥测窗口
        ├── SurveillanceTable.tsx   # 监视信息表格
        └── FrameInterruptAlarmTable.tsx # 帧中断报警表格
```

---

## 3. 数据库设计

### 3.1 使用现有表

源项目使用的数据库表通过多数据源机制访问：

| 表名 | 说明 | 数据源 | 主键 |
|------|------|--------|------|
| G_SATELITE | 卫星表 | HT2_GLOBAL | SATELITE_GUID |
| G_STYLE | 样式表 | HT2_GLOBAL | STYLE_GUID |
| G_BATH | 批次表 | HT2_GLOBAL | BATH_GUID |
| B_PARAM | 参数表 | 动态数据源 | PARA_GUID |
| B_PARA_CLASS | 参数类表 | 动态数据源 | PARA_CLASS_GUID |
| B_SYS_CLASS | 系统类表 | 动态数据源 | SYS_CLASS_GUID |
| B_CODEC | 编解码表 | 动态数据源 | CODEC_GUID |
| B_PKG | 包表 | 动态数据源 | PKG_GUID |

### 3.2 实体字段映射

#### G_SATELITE（卫星表）
```go
type Satellite struct {
    ID            int64  `db:"SATELITE_GUID"`
    ParentID      int64  `db:"PARENT_GUID"`
    Name          string `db:"SATELITE_NAME"`
    Code          string `db:"SATELITE_CODE"`
    SerialNum     int64  `db:"SATELITE_SERIALNUM"`
    DbName        string `db:"SATELITE_DB_NAME"`
}
```

#### B_PARAM（参数表）
```go
type Param struct {
    ID           int64  `db:"PARA_GUID"`
    ParaClassID  int64  `db:"PARA_CLASS_GUID"`
    ParentID     int64  `db:"PARENT_GUID"`
    Code         string `db:"PARA_CODE"`
    Name         string `db:"PARA_NAME"`
}
```

#### B_PARA_CLASS（参数类表）
```go
type ParaClass struct {
    ID           int64  `db:"PARA_CLASS_GUID"`
    ParentID     int64  `db:"PARENT_GUID"`
    ClassName    string `db:"CLASS_NAME"`
    ClassCode    string `db:"CLASS_CODE"`
}
```

#### B_SYS_CLASS（系统类表）
```go
type SysClass struct {
    ID           int64  `db:"SYS_CLASS_GUID"`
    ParentID     int64  `db:"PARENT_GUID"`
    ClassName    string `db:"CLASS_NAME"`
    ClassCode    string `db:"CLASS_CODE"`
}
```

#### B_CODEC（编解码表）
```go
type Codec struct {
    ID           int64  `db:"CODEC_GUID"`
    ParentID     int64  `db:"PARENT_GUID"`
    CodecValue   string `db:"CODEC_VALUE"`
    CodecType    string `db:"CODEC_TYPE"`
}
```

---

## 4. API设计

### 4.1 卫星管理API

#### 获取卫星授权分组信息
```
GET /api/satellite/authed-satellites

Response:
{
  "code": 0,
  "message": "success",
  "data": [
    {
      "label": "星座名称",
      "value": "星座ID",
      "children": [
        {
          "label": "卫星名称",
          "value": "卫星ID"
        }
      ]
    }
  ]
}
```

### 4.2 遥测数据API

#### 获取参数包分组
```
POST /api/telemetry/param-groups

Request:
{
  "satelliteIds": ["卫星ID1", "卫星ID2"],
  "pkg": true
}

Response:
{
  "code": 0,
  "message": "success",
  "data": [
    {
      "sysCode": "系统编码",
      "packageGroups": [
        {
          "pkgCode": "包编码",
          "pkgId": {
            "卫星ID": "包ID"
          },
          "paramList": [
            {
              "pc": "参数编码",
              "pn": "参数名称",
              "paramId": "参数ID"
            }
          ]
        }
      ]
    }
  ]
}
```

---

## 5. WebSocket设计

### 5.1 连接端点

```
ws://localhost:8001/socket/ait-info
```

### 5.2 消息格式

#### 客户端发送消息
```json
{
  "type": 1,
  "params": "卫星ID1,卫星ID2"
}
```

#### 服务端推送消息
```json
{
  "type": 1,
  "data": {
    "waterId": "业务流水号",
    "starCode": "卫星编码",
    "starName": "卫星名称",
    "commandCode": "命令代码",
    "commandDataBlock": "命令数据块",
    "sendType": "发送类型",
    "cackDesc": "返回描述",
    "sendCommandTime": "发送命令时间",
    "cackCommandTime": "返回命令时间",
    "commandResult": 48,
    "judgeLogs": {
      "48": {
        "judgeType": 48,
        "judgeResultDesc": "前判信息",
        "judgeResult": 0,
        "starCode": "卫星编码"
      },
      "49": {
        "judgeType": 49,
        "judgeResultDesc": "后判信息",
        "judgeResult": 0,
        "starCode": "卫星编码"
      }
    }
  }
}
```

### 5.3 消息类型

| 类型 | 说明 |
|------|------|
| 0 | 心跳 |
| 1 | 指令（监视信息订阅） |
| 2 | 遥测包 |
| 3 | 参数 |
| 4 | 用户 |
| 5 | 圈次异常参数 |
| 6 | 参数判读规则（帧中断报警） |
| 7 | 版本日志 |
| 21 | 实时遥测包 |

---

## 6. Redis设计

### 6.1 Topic配置

| Topic模式 | 说明 |
|-----------|------|
| `MTP:TM:TM_PARAM:{serialNum}:ALL:{48\|49}` | 遥测参数 |
| `MTP:MTP_SEND_COMMAND:{serialNum}` | 发送指令 |
| `MTP:MTP_COMMAND_CACK:{serialNum}` | 指令确认 |
| `MTP:MTP_JUDGE_RESULT:{serialNum}:{48\|49\|50}` | 判读结果 |
| `MTP:TM:TM_FRAME:{serialNum}` | 遥测帧 |
| `MTP:TM:TM_PACKAGE:{serialNum}:{pkgCode}:{48\|49}` | 遥测包 |
| `MTP:TM:TM_FRAME:{serialNum}:FRAME_JUMP_ALERT` | 帧中断报警 |

### 6.2 消息处理流程

```
Redis订阅消息
    ↓
RedisMessageReceiver.receiveMessage()
    ↓
根据channel前缀分发到不同处理方法
    ↓
handleTmParam() - 处理遥测参数
handleTmFrame() - 处理遥测帧
handleTmPackage() - 处理遥测包
handleCommand() - 处理指令
    ↓
转换为WebSocket消息格式
    ↓
WebSocketSession.sendMessage()
    ↓
推送到订阅的客户端
```

---

## 7. 配置设计

### 7.1 后端配置

#### config.yaml（默认配置）
```yaml
server:
  name: sat-telemetry-eval
  host: 0.0.0.0
  port: 8001
  mode: debug

database:
  postgresql:
    driver: postgres
    host: 10.67.206.150
    port: 5432
    database: sat-telemetry-eval
    username: postgres
    password: "123456"
    ssl_mode: disable
    timezone: Asia/Shanghai

redis:
  host: 127.0.0.1
  port: 6379
  password: qxsjcloud
  database: 0

websocket:
  path: /socket/ait-info
  read_buffer_size: 1024
  write_buffer_size: 1024
  check_origin: false
```

#### config.dev.yaml
```yaml
redis:
  host: 127.0.0.1
  port: 6379
  password: qxsjcloud
  database: 0
```

#### config.test.yaml
```yaml
redis:
  host: 127.0.0.1
  port: 6379
  password: qxsjcloud
  database: 0
```

#### config.prod.yaml
```yaml
redis:
  host: 10.67.237.26
  port: 26502
  password: redis@sailmi
  database: 0
```

### 7.2 前端配置

#### .env.development
```
VITE_APP_WEBSOCKET_URL=ws://localhost:8001
```

#### .env.production
```
VITE_APP_WEBSOCKET_URL=ws://10.67.206.150:8001
VITE_APP_WEBSOCKET_SM_URL=ws://10.67.237.25:8001
```

---

## 8. 前端组件设计

### 8.1 卫星级联选择器（SatelliteCascader）

```tsx
import { Cascader } from 'antd';
import type { CascaderProps } from 'antd';

interface SatelliteCascaderProps {
  value?: string[][];
  onChange?: (satelliteIds: string[][]) => void;
  multiple?: boolean;
}

const SatelliteCascader: React.FC<SatelliteCascaderProps> = ({
  value,
  onChange,
  multiple = true
}) => {
  // 使用Ant Design Cascader组件
  // 调用 /api/satellite/authed-satellites 获取卫星列表
  // 支持多选
};
```

### 8.2 参数包列表组件（PackageList）

```tsx
import { Tree } from 'antd';
import type { DataNode } from 'antd/es/tree';

interface PackageListProps {
  satelliteIds: string[];
  selectedPackages: string[];
  onSelectionChange: (packages: ParamGroupRes[]) => void;
}

const PackageList: React.FC<PackageListProps> = ({
  satelliteIds,
  selectedPackages,
  onSelectionChange
}) => {
  // 使用Ant Design Tree组件
  // 调用 /api/telemetry/param-groups 获取参数包分组
  // 展示树形结构
  // 支持多选
};
```

### 8.3 实时遥测窗口组件（RealtimeWindow）

```tsx
import { ProTable } from '@ant-design/pro-components';
import type { ProColumns } from '@ant-design/pro-components';

interface RealtimeWindowProps {
  packageCode: string;
  showType: 'paramValue' | 'rawValue' | 'paramValueAndRawValue';
  satelliteIds: string[];
}

const RealtimeWindow: React.FC<RealtimeWindowProps> = ({
  packageCode,
  showType,
  satelliteIds
}) => {
  // 使用ProTable组件展示遥测数据
  // 建立WebSocket连接
  // 接收实时数据
  // 支持工程值、源码值、工程值+源码值三种显示模式
};
```

### 8.4 监视信息表格组件（SurveillanceTable）

```tsx
import { ProTable } from '@ant-design/pro-components';
import type { ProColumns } from '@ant-design/pro-components';

interface SurveillanceTableProps {
  data: SurveillanceData[];
  height: number;
}

const SurveillanceTable: React.FC<SurveillanceTableProps> = ({
  data,
  height
}) => {
  // 使用ProTable组件
  // 展示监视信息列表
  // 包含：卫星名称、命令代码、发送时间、前判信息、后判信息等
};
```

### 8.5 帧中断报警表格组件（FrameInterruptAlarmTable）

```tsx
import { ProTable } from '@ant-design/pro-components';
import type { ProColumns } from '@ant-design/pro-components';

interface FrameInterruptAlarmTableProps {
  data: FrameInterruptAlarmData[];
  height: number;
}

const FrameInterruptAlarmTable: React.FC<FrameInterruptAlarmTableProps> = ({
  data,
  height
}) => {
  // 使用ProTable组件
  // 展示帧中断报警信息
  // 包含：卫星型号、卫星名称、报警内容等
};
```

---

## 9. 状态管理设计

### 9.1 卫星状态（satelliteStore）

```typescript
interface SatelliteState {
  // 卫星列表
  satellites: Satellite[];
  // 选中的卫星ID
  selectedSatelliteIds: string[];
  // 卫星ID映射
  satelliteIdMap: Record<string, Satellite>;
  // 卫星分组（星座）
  satelliteGroups: SatelliteGroup[];
}

interface SatelliteActions {
  // 设置卫星列表
  setSatellites: (satellites: Satellite[]) => void;
  // 设置选中的卫星
  setSelectedSatelliteIds: (ids: string[]) => void;
  // 获取卫星分组
  fetchSatelliteGroups: () => Promise<void>;
}
```

### 9.2 遥测状态（telemetryStore）

```typescript
interface TelemetryState {
  // 选中的参数包
  selectedPackages: ParamGroupRes[];
  // 显示类型
  showType: 'paramValue' | 'rawValue' | 'paramValueAndRawValue';
  // 监视信息数据
  surveillanceData: SurveillanceData[];
  // 帧中断报警数据
  frameInterruptAlarmData: FrameInterruptAlarmData[];
  // 参数包分组
  paramGroups: ParamGroupRes[];
}

interface TelemetryActions {
  // 设置选中的参数包
  setSelectedPackages: (packages: ParamGroupRes[]) => void;
  // 设置显示类型
  setShowType: (type: 'paramValue' | 'rawValue' | 'paramValueAndRawValue') => void;
  // 添加监视信息
  addSurveillanceData: (data: SurveillanceData) => void;
  // 添加帧中断报警
  addFrameInterruptAlarmData: (data: FrameInterruptAlarmData) => void;
  // 获取参数包分组
  fetchParamGroups: (satelliteIds: string[]) => Promise<void>;
}
```

---

## 10. 实现计划

### 10.1 后端实现步骤

1. **创建模块骨架**
   - 创建satellite、telemetry业务模块目录
   - 创建platform/websocket、platform/redis-subscriber基础设施模块目录
   - 创建各模块的handler、service、repository、model、dto、routes文件

2. **实现satellite模块**
   - 实现卫星分组查询API
   - 实现多数据源访问

3. **实现telemetry模块**
   - 实现参数包分组查询API
   - 实现动态数据源访问

4. **实现platform/websocket模块**
   - 实现WebSocket连接管理（hub.go）
   - 实现WebSocket连接处理（handler.go）
   - 实现消息处理（message.go）

5. **实现platform/redis-subscriber模块**
   - 实现Redis消息订阅（subscriber.go）
   - 实现消息处理和分发（handler.go）

6. **集成测试**
   - 测试API接口
   - 测试WebSocket连接
   - 测试Redis消息订阅

### 10.2 前端实现步骤

1. **创建模块骨架**
   - 创建satellite、telemetry模块目录
   - 创建各模块的api、types、store、routes、pages、components文件

2. **实现satellite模块**
   - 实现卫星选择组件
   - 实现API调用

3. **实现telemetry模块**
   - 实现参数包列表组件
   - 实现实时遥测窗口组件
   - 实现监视信息表格组件
   - 实现帧中断报警表格组件

4. **实现WebSocket集成**
   - 实现WebSocket连接管理
   - 实现消息接收和处理

5. **实现状态管理**
   - 实现satelliteStore
   - 实现telemetryStore

6. **集成测试**
   - 测试页面渲染
   - 测试WebSocket连接
   - 测试数据展示

---

## 11. 风险和注意事项

### 11.1 数据库兼容性

- 源项目使用SQL Server，目标项目使用PostgreSQL
- 需要注意SQL语法差异
- 字段类型映射需要仔细处理

### 11.2 多数据源处理

- 源项目使用动态数据源机制
- 需要在Go项目中实现类似机制
- 注意数据源切换的性能影响

### 11.3 WebSocket并发处理

- 需要处理大量并发WebSocket连接
- 注意连接管理和资源释放
- 实现心跳机制保持连接活性

### 11.4 Redis消息可靠性

- 需要处理Redis连接断开重连
- 实现消息确认机制
- 处理消息丢失情况

---

## 12. 回滚方案

### 12.1 后端回滚

1. 停止Go服务
2. 恢复Java服务
3. 验证服务正常

### 12.2 前端回滚

1. 恢复Vue前端代码
2. 重新构建和部署
3. 验证页面正常

---

## 13. 自测清单

### 13.1 后端自测

- [ ] 卫星分组查询API正常
- [ ] 参数包分组查询API正常
- [ ] WebSocket连接正常
- [ ] WebSocket消息推送正常
- [ ] Redis消息订阅正常
- [ ] Redis消息处理正常
- [ ] 多数据源访问正常
- [ ] 错误处理正常

### 13.2 前端自测

- [ ] 卫星选择组件正常
- [ ] 参数包列表正常
- [ ] 实时遥测窗口正常
- [ ] 监视信息表格正常
- [ ] 帧中断报警表格正常
- [ ] WebSocket连接正常
- [ ] 数据实时更新正常
- [ ] 页面响应式正常

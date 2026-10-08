# 卫星遥测数据评估系统（Sat Telemetry Eval）

> 一个前后端分离的卫星遥测数据评估平台，核心功能为动态规则引擎，支持对卫星遥测参数进行自动化评估判定。

---

## 项目概述

本系统用于卫星遥测数据的自动化评估，通过内置 **24 个标准算法**，覆盖计数、变化、趋势、状态、阈值、统计、多参数计算等 7 大类别，实现对遥测参数的实时判定与分析。系统支持规则的全生命周期管理（草稿 → 校验 → 发布 → 归档），发布后规则热更新至内存快照，无需重启服务。

---

## 技术栈

### 后端

| 维度 | 技术选型 |
|------|----------|
| 语言 | Go 1.26 |
| Web 框架 | Gin |
| 数据库 | PostgreSQL |
| 缓存 | Redis |
| 认证 | JWT + bcrypt |
| RBAC | Casbin（已集成，预留启用） |
| 配置管理 | YAML + 环境变量覆盖 |
| 第三方登录 | 钉钉 OAuth2.0 |

### 前端

| 维度 | 技术选型 |
|------|----------|
| 语言 | TypeScript 5.3 |
| 框架 | UmiJS Max 4.6 |
| UI 组件库 | Ant Design 5 + ProComponents |
| 状态管理 | Zustand |
| 工具库 | ahooks、dayjs |

---

## 项目结构

```
sat-telemetry-eval/
├── backend/                        # 后端服务
│   ├── cmd/main.go                 # 程序入口
│   ├── configs/                    # 多环境配置 (dev/test/prod)
│   ├── internal/
│   │   ├── app/                    # 应用层 (server, router, dependencies)
│   │   ├── modules/                # 业务模块
│   │   │   ├── auth/               # 认证（密码、钉钉、游客）
│   │   │   ├── user/               # 用户管理
│   │   │   └── ruleengine/         # 规则引擎（核心）
│   │   │       ├── algorithm/      # 24 个算法实现
│   │   │       ├── compiler/       # 规则编译器
│   │   │       ├── executor/       # 规则执行器
│   │   │       └── snapshot/       # 内存快照
│   │   ├── platform/               # 基础设施（数据库、Redis、JWT、迁移、日志）
│   │   └── shared/                 # 共享工具（错误码、统一响应）
│   └── create_db.go                # 建库脚本
├── frontend/                       # 前端应用
│   ├── src/
│   │   ├── layouts/                # 全局布局（ProLayout）
│   │   ├── pages/                  # 约定式路由页面
│   │   ├── modules/                # 业务模块
│   │   │   ├── auth/               # 登录页
│   │   │   ├── home/               # 工作台首页
│   │   │   ├── user/               # 用户管理
│   │   │   └── ruleengine/         # 规则引擎管理
│   │   └── platform/               # 平台层（请求封装、权限）
│   └── config/                     # UmiJS 配置（路由、代理）
├── telemetry-analysis-service/     # 遥测分析服务（Python FastAPI）
│   ├── app/                        # API 路由层
│   │   └── api/                    # 参数分类、异常检测接口
│   ├── algorithms/                 # 异常检测算法（3-Sigma、IQR、MAD、Prophet）
│   ├── models/ / schemas/          # 数据模型与 DTO
│   ├── services/                   # 业务服务层
│   ├── tests/                      # 单元测试
│   ├── main.py                     # 启动入口（0.0.0.0:8002，热重载）
│   └── pyproject.toml              # Python 项目配置（UV 管理）
├── docs/                           # 设计文档
├── md/                             # 算法设计文档
└── create_db.py                    # Python 建库脚本
```

---

## 核心功能

### 1. 动态规则引擎

系统的核心模块，支持 **24 个标准算法**，分为 7 大类别：

| 类别 | 算法 | 说明 |
|------|------|------|
| **计数类** | 计数模加、帧中断、包中断、累加值中断、秒脉冲 | 遥测数据帧/包计数相关判定 |
| **变化类** | 变化量、数字量变化、循环变化、包停止 | 参数值变化行为检测 |
| **趋势类** | 递增趋势、递减趋势、趋势不变 | 参数趋势方向判定 |
| **状态类** | 给定值命中、给定值未命中 | 状态码/标志位判定 |
| **阈值类** | 大于等于、小于等于、范围内、范围外 | 阈值边界检测 |
| **统计类** | 斜率变化、参数统计 | 统计学方法分析 |
| **多参数类** | 多参数范围检测、双参数算术计算、多参数条件判定、双参数比较判定 | 跨参数联合分析 |

**规则引擎特性**：
- 统一的算法执行器接口（Validate / Compile / Evaluate / EmitJavaScript）
- 版本管理：草稿 → 已校验 → 已发布 → 已归档
- 内存快照机制：运行时纯内存执行，热路径无数据库/Redis 访问
- 规则热更新：发布后即时生效，无需重启
- JavaScript 代码生成：每个算法可生成等价 JS 代码
- 完备的单元测试：9 个测试文件 + Go/JS 一致性测试（28 个用例）

### 2. 多种认证方式

- **密码登录**：bcrypt 加密 + 图形验证码
- **钉钉 OAuth2.0**：授权码模式，支持 UnionID/OpenID 自动绑定
- **游客登录**：1W 游客用户池，Redis 标记占用，4 小时有效期
- **会话管理**：Token 黑名单、禁用用户自动失效

### 3. 用户管理

- 用户 CRUD、角色体系（admin / user / guest）
- 软删除、密码重置
- 前端按角色动态过滤菜单

### 4. 预留模块

系统已搭建文件、模板、文档、审核、归档、审计等模块骨架，具备后续扩展能力。

---

## 快速开始

### 环境要求

- Go 1.26+
- Node.js 18+
- PostgreSQL 14+
- Redis 6+

### 后端启动

```bash
cd backend

# 1. 创建数据库（二选一）
python ../create_db.py
# 或
go run create_db.go

# 2. 配置环境
export APP_ENV=dev  # 可选: dev / test / prod

# 3. 启动服务
go run cmd/main.go
```

后端默认运行在 `http://localhost:8002`。

### 前端启动

```bash
cd frontend

# 1. 安装依赖
npm install

# 2. 启动开发服务器
npm run dev
```

前端默认运行在 `http://localhost:8000`，API 请求自动代理到后端 8002 端口。

### 遥测分析服务启动（telemetry-analysis-service）

遥测分析服务是一个独立的 Python FastAPI 服务，提供基于 AI 的卫星遥测数据异常检测、参数分类等高级分析功能。

**启动方式：**

```bash
cd telemetry-analysis-service

# 1. 安装 UV（如未安装）
powershell -ExecutionPolicy ByPass -c "irm https://astral.sh/uv/install.ps1 | iex"

# 2. 激活虚拟环境
.venv\Scripts\Activate.ps1   # Windows PowerShell

# 3. 同步依赖
uv sync

# 4. 启动服务
uv run python main.py
```

服务默认运行在 `http://0.0.0.0:8002`，支持热重载（`reload=True`）。

**主要 API（前缀 `/analysis-hub`）：**

| 方法 | 路径 | 说明 |
|------|------|------|
| GET  | `/analysis-hub/classify` | 参数分类 |
| POST | `/analysis-hub/anomaly/detect` | 智能异常检测 |
| GET  | `/` | 服务欢迎信息 |

**技术栈：**
- Python 3.11+ / FastAPI / Uvicorn
- 算法：3-Sigma、IQR、MAD、Prophet 异常检测
- 依赖管理：UV

### 环境配置

通过 `APP_ENV` 环境变量切换配置文件：

| 环境 | 配置文件 | 特点 |
|------|----------|------|
| dev | `config.dev.yaml` | Debug 日志、stdout 输出 |
| test | `config.test.yaml` | 测试环境 |
| prod | `config.prod.yaml` | Release 模式、warn 日志、文件输出 |

关键配置项支持环境变量覆盖：`DB_HOST`、`DB_PORT`、`DB_PASSWORD`、`REDIS_HOST`、`DINGTALK_APP_KEY` 等。

---

## API 概览

### 认证接口

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/auth/login` | 密码登录 |
| POST | `/api/auth/captcha` | 获取验证码 |
| GET  | `/api/auth/dingtalk/login` | 发起钉钉 OAuth 登录 |
| GET  | `/api/auth/dingtalk/callback` | 钉钉 OAuth 回调 |
| POST | `/api/auth/guest` | 游客登录 |
| POST | `/api/auth/logout` | 登出 |

### 用户管理接口（需 admin）

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/users` | 用户列表 |
| POST | `/api/users` | 创建用户 |
| GET | `/api/users/:id` | 用户详情 |
| PUT | `/api/users/:id` | 更新用户 |
| POST | `/api/users/:id/reset-password` | 重置密码 |

### 规则引擎接口

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/rule-engine/algorithms` | 获取算法定义 |
| GET | `/api/rule-engine/rules` | 规则集列表 |
| POST | `/api/rule-engine/rules` | 创建规则集 |
| GET | `/api/rule-engine/rules/:code` | 规则集详情 |
| PUT | `/api/rule-engine/rules/:code` | 更新规则集 |
| POST | `/api/rule-engine/rules/:code/draft` | 保存草稿 |
| POST | `/api/rule-engine/rules/:code/validate` | 校验规则 |
| POST | `/api/rule-engine/rules/:code/test` | 测试规则 |
| POST | `/api/rule-engine/rules/:code/publish` | 发布规则 |
| POST | `/api/rule-engine/rules/:code/rollback` | 回滚版本 |
| POST | `/api/rule-engine/execute` | 单规则执行 |
| POST | `/api/rule-engine/execute-batch` | 批量执行 |

---

## 默认账户

| 角色 | 用户名 | 密码 |
|------|--------|------|
| 管理员 | admin | admin123 |
| 游客 | 通过游客登录自动分配 | — |

---

## 开发规范

- 后端遵循 Go 标准项目布局（`cmd/` + `internal/`）
- 前端基于 UmiJS 约定式路由，模块化组织
- 数据库变更通过迁移文件管理（`internal/platform/migrations/`）
- 规则引擎算法需实现统一接口并附带单元测试

---

## License

Private Project — 仅限内部使用。

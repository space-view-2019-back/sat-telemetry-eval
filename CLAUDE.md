# sat-telemetry-eval — 项目规则

卫星遥测评估平台：遥测判读规则管理、每日判读报告、参数包监控、大屏展示。

## 技术栈

- 后端：Go 1.26 + gin + gorm + robfig/cron v3（`backend/`，入口 internal/app）
- 前端：React 18 + @umijs/max 4.6 + antd **5.29.3**（lockfile 实测；pnpm store 中另有 antd 4.x 系 pro-components 间接依赖，勿混淆）+ dayjs + zustand（`frontend/`）
- 路由：`frontend/config/routes.ts`（约定式配置路由）+ `src/layouts/BasicLayout.tsx`（菜单名）——**页面名 → 组件必须先经路由核验，禁止按文件名猜测**

## Commands

```bash
cd frontend && npx tsc --noEmit        # 前端类型检查（唯一静态门槛）
cd backend && go build ./...           # 后端编译
cd backend && go test ./internal/...   # 后端纯单测
cd frontend && npm run dev             # 前端开发服务（PORT 8080，仅用户操作）
```

## 验证铁律（用户全局规则，最高优先级）

- **禁止**以任何方式自动打开浏览器验证前端（Playwright/puppeteer/dev server 预览均不可），**禁止**执行打包构建（vite build / umi build / npm run build）验证；页面效果一律由用户自行验证
- 前端 tsc 存在既有基线噪音（TS2739 等，随版本漂移）：**用基线对比法**（改动前后错误数对比，零回归即通过），不以零错误为标准
- 后端改动验证 = go build + 相关纯单测

## 代码约定

- 注释语言：简体中文，与既有代码一致；块注释用 `// =====` 分节
- int64 主键/GUID 经 JSON 一律 string（防 JS 精度丢失），DTO 标注 `json:"id,string"`
- 遥测判读规则数据源为 SQL Server 配置库（judge 模块，GBK 转码注意）；dailyreport 等业务数据在 PostgreSQL
- 前端表单交互惯例：即改即存（无中间态）、乐观状态先行 + 轮询对齐服务端终态
- 修改只动需求相关代码；不重构、不"顺手清理"无关逻辑

## 文档约定（tasks/）

- 规划三件套：`plan*.md`（架构决策 AD-x）/ `todo*.md`（任务清单）/ `spec*.md`（规格 FS-x）
- **已完结的历史规划文档不得覆盖**——新迭代另立带后缀的新文件（如 `plan-period-schedule.md`）
- 需求分析/源码勘察结论沉淀为 `source-analysis.md` 或随 plan 的「事实基础」节

## 边界

- Always：改动前读既有实现；跨模块字段变更先查全部消费方；cron 表达式以 robfig/cron v3.0.1 语义为准（后端 ParseStandard 权威校验）
- Ask first：新增依赖、数据库迁移、后端 API 契约变更、共享组件行为变更
- Never：提交密钥；浏览器/构建验证前端；覆盖 tasks/ 历史文档

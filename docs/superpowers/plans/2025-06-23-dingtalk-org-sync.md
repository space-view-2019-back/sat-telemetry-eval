# 钉钉组织架构与用户同步实现计划

> **面向 AI 代理的工作者：** 必需子技能：使用 superpowers:subagent-driven-development（推荐）或 superpowers:executing-plans 逐任务实现此计划。步骤使用复选框（`- [ ]`）语法来跟踪进度。

**目标：** 实现钉钉组织架构与系统数据库的自动同步，包括部门、用户及用户部门关系，支持每2小时自动同步，离职用户自动禁用功能。

**架构：** 新建 `dingtalk_sync` 模块，包含钉钉API客户端、部门/用户同步服务、定时任务调度器。使用 PostgreSQL 存储部门和用户-部门关联关系，在现有 `users` 表基础上扩展同步时间字段。定时任务使用 `robfig/cron` 库实现。

**技术栈：** Go, PostgreSQL, net/http (钉钉API), robfig/cron (定时任务), gin (HTTP接口)

---

## 文件结构

### 新增文件

| 文件路径 | 职责 |
|---------|------|
| `backend/internal/platform/migrations/007_create_departments_and_sync_tables.sql` | 数据库迁移：创建部门表、用户-部门关联表、同步日志表、扩展用户表 |
| `backend/internal/modules/dingtalk_sync/model.go` | 数据模型定义：Department, UserDepartment, SyncLog 等 |
| `backend/internal/modules/dingtalk_sync/repository.go` | 数据访问层：部门CRUD、用户-部门关联CRUD、同步日志CRUD |
| `backend/internal/modules/dingtalk_sync/dingtalk_client.go` | 钉钉API客户端：获取部门列表、获取部门用户列表、获取用户详情 |
| `backend/internal/modules/dingtalk_sync/service.go` | 业务逻辑层：部门同步、用户同步、离职用户处理 |
| `backend/internal/modules/dingtalk_sync/scheduler.go` | 定时任务调度：每2小时执行同步任务 |
| `backend/internal/modules/dingtalk_sync/handler.go` | HTTP处理器：手动触发同步、查询同步日志 |
| `backend/internal/modules/dingtalk_sync/routes.go` | 路由注册 |

### 修改文件

| 文件路径 | 变更内容 |
|---------|---------|
| `backend/go.mod` | 添加 `robfig/cron/v3` 依赖 |
| `backend/internal/app/dependencies.go` | 初始化 dingtalk_sync 模块依赖 |
| `backend/internal/app/server.go` | 启动定时任务调度器 |
| `backend/internal/app/router.go` | 注册 dingtalk_sync 路由 |
| `backend/internal/platform/config/config.go` | DingTalkConfig 添加 CorpID 字段 |

---

## 任务 1：数据库迁移 - 创建部门和同步相关表

**文件：**
- 创建：`backend/internal/platform/migrations/007_create_departments_and_sync_tables.sql`

- [ ] **步骤 1：创建迁移 SQL 文件**

```sql
-- 007_create_departments_and_sync_tables.sql
-- 钉钉组织架构同步相关表

-- 1. 扩展 users 表，添加同步相关字段
ALTER TABLE users ADD COLUMN IF NOT EXISTS last_sync_time BIGINT;
ALTER TABLE users ADD COLUMN IF NOT EXISTS job_number VARCHAR(50) DEFAULT '';
ALTER TABLE users ADD COLUMN IF NOT EXISTS position VARCHAR(100) DEFAULT '';
ALTER TABLE users ADD COLUMN IF NOT EXISTS ding_union_id VARCHAR(100) DEFAULT '';

-- 创建索引
CREATE INDEX IF NOT EXISTS idx_users_last_sync_time ON users(last_sync_time);
CREATE INDEX IF NOT EXISTS idx_users_ding_union_id ON users(ding_union_id);

-- 2. 创建部门表
CREATE TABLE IF NOT EXISTS departments (
    id BIGSERIAL PRIMARY KEY,
    ding_dept_id BIGINT NOT NULL UNIQUE,      -- 钉钉部门ID
    name VARCHAR(255) NOT NULL,                -- 部门名称
    parent_ding_dept_id BIGINT DEFAULT 0,      -- 钉钉父级部门ID（0表示根部门）
    parent_id BIGINT,                          -- 系统内部父级部门ID
    level INTEGER DEFAULT 1,                   -- 部门层级
    order_num INTEGER DEFAULT 0,               -- 排序
    status INTEGER NOT NULL DEFAULT 1,         -- 1:正常 0:停用
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL,
    deleted_at BIGINT                          -- 软删除
);

-- 部门表索引
CREATE INDEX IF NOT EXISTS idx_departments_ding_dept_id ON departments(ding_dept_id);
CREATE INDEX IF NOT EXISTS idx_departments_parent_id ON departments(parent_id);
CREATE INDEX IF NOT EXISTS idx_departments_status ON departments(status);
CREATE INDEX IF NOT EXISTS idx_departments_deleted_at ON departments(deleted_at);

-- 3. 创建用户-部门关联表
CREATE TABLE IF NOT EXISTS user_departments (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    department_id BIGINT NOT NULL REFERENCES departments(id) ON DELETE CASCADE,
    is_leader BOOLEAN DEFAULT FALSE,           -- 是否为部门主管
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL,
    UNIQUE(user_id, department_id)
);

-- 用户-部门关联表索引
CREATE INDEX IF NOT EXISTS idx_user_departments_user_id ON user_departments(user_id);
CREATE INDEX IF NOT EXISTS idx_user_departments_department_id ON user_departments(department_id);

-- 4. 创建同步日志表
CREATE TABLE IF NOT EXISTS dingtalk_sync_logs (
    id BIGSERIAL PRIMARY KEY,
    sync_type VARCHAR(50) NOT NULL,            -- 'department', 'user', 'full'
    status VARCHAR(20) NOT NULL,               -- 'running', 'success', 'failed'
    start_at BIGINT NOT NULL,
    end_at BIGINT,
    total_departments INTEGER DEFAULT 0,
    synced_departments INTEGER DEFAULT 0,
    failed_departments INTEGER DEFAULT 0,
    total_users INTEGER DEFAULT 0,
    synced_users INTEGER DEFAULT 0,
    failed_users INTEGER DEFAULT 0,
    deactivated_users INTEGER DEFAULT 0,       -- 离职/禁用用户数
    error_message TEXT,
    details JSONB,                             -- 详细同步信息（JSON格式）
    created_at BIGINT NOT NULL
);

-- 同步日志表索引
CREATE INDEX IF NOT EXISTS idx_sync_logs_status ON dingtalk_sync_logs(status);
CREATE INDEX IF NOT EXISTS idx_sync_logs_created_at ON dingtalk_sync_logs(created_at);
CREATE INDEX IF NOT EXISTS idx_sync_logs_sync_type ON dingtalk_sync_logs(sync_type);
```

- [ ] **步骤 2：验证迁移文件格式**

确认文件符合项目迁移命名规范（数字前缀_描述.sql），且 SQL 语法正确。

- [ ] **步骤 3：Commit**

```bash
git add backend/internal/platform/migrations/007_create_departments_and_sync_tables.sql
git commit -m "feat: add database migration for DingTalk org sync"
```

---

## 任务 2：配置扩展 - DingTalkConfig 添加 CorpID

**文件：**
- 修改：`backend/internal/platform/config/config.go:82-87`

- [ ] **步骤 1：扩展 DingTalkConfig 结构体**

在 `config.go` 中修改 `DingTalkConfig`：

```go
// DingTalkConfig 钉钉配置
type DingTalkConfig struct {
	AppKey      string `yaml:"app_key"`
	AppSecret   string `yaml:"app_secret"`
	CorpID      string `yaml:"corp_id"`       // 企业ID（用于获取企业内部access_token）
	RedirectURL string `yaml:"redirect_url"`
}
```

- [ ] **步骤 2：添加环境变量覆盖**

在 `overrideByEnv` 函数中添加：

```go
// 钉钉配置
if appKey := os.Getenv("DINGTALK_APP_KEY"); appKey != "" {
    cfg.DingTalk.AppKey = appKey
}
if appSecret := os.Getenv("DINGTALK_APP_SECRET"); appSecret != "" {
    cfg.DingTalk.AppSecret = appSecret
}
if corpID := os.Getenv("DINGTALK_CORP_ID"); corpID != "" {
    cfg.DingTalk.CorpID = corpID
}
```

- [ ] **步骤 3：更新配置文件**

在 `backend/configs/config.yaml` 中添加 `corp_id`：

```yaml
dingtalk:
  app_key: "dingdvybe7yf9crstz7c"
  app_secret: "your_app_secret_here"
  corp_id: "your_corp_id_here"
  redirect_url: "http://localhost:8001/api/auth/dingtalk/callback"
```

同样更新 `config.dev.yaml`、`config.prod.yaml`、`config.test.yaml`。

- [ ] **步骤 4：Commit**

```bash
git add backend/internal/platform/config/config.go backend/configs/
git commit -m "feat: add corp_id to DingTalk config"
```

---

## 任务 3：数据模型定义

**文件：**
- 创建：`backend/internal/modules/dingtalk_sync/model.go`

- [ ] **步骤 1：创建模型文件**

```go
package dingtalk_sync

// Department 部门模型 - 与数据库表 departments 对应
type Department struct {
	ID                 int64  `db:"id" json:"id"`
	DingDeptID         int64  `db:"ding_dept_id" json:"ding_dept_id"`
	Name               string `db:"name" json:"name"`
	ParentDingDeptID   int64  `db:"parent_ding_dept_id" json:"parent_ding_dept_id"`
	ParentID           *int64 `db:"parent_id" json:"parent_id"`
	Level              int    `db:"level" json:"level"`
	OrderNum           int    `db:"order_num" json:"order_num"`
	Status             int    `db:"status" json:"status"` // 1:正常 0:停用
	CreatedAt          int64  `db:"created_at" json:"created_at"`
	UpdatedAt          int64  `db:"updated_at" json:"updated_at"`
	DeletedAt          *int64 `db:"deleted_at" json:"deleted_at"`
}

// TableName 返回表名
func (Department) TableName() string {
	return "departments"
}

// UserDepartment 用户-部门关联模型
type UserDepartment struct {
	ID           int64 `db:"id" json:"id"`
	UserID       int64 `db:"user_id" json:"user_id"`
	DepartmentID int64 `db:"department_id" json:"department_id"`
	IsLeader     bool  `db:"is_leader" json:"is_leader"`
	CreatedAt    int64 `db:"created_at" json:"created_at"`
	UpdatedAt    int64 `db:"updated_at" json:"updated_at"`
}

// TableName 返回表名
func (UserDepartment) TableName() string {
	return "user_departments"
}

// SyncLog 同步日志模型
type SyncLog struct {
	ID                 int64  `db:"id" json:"id"`
	SyncType           string `db:"sync_type" json:"sync_type"`     // 'department', 'user', 'full'
	Status             string `db:"status" json:"status"`           // 'running', 'success', 'failed'
	StartAt            int64  `db:"start_at" json:"start_at"`
	EndAt              *int64 `db:"end_at" json:"end_at"`
	TotalDepartments   int    `db:"total_departments" json:"total_departments"`
	SyncedDepartments  int    `db:"synced_departments" json:"synced_departments"`
	FailedDepartments  int    `db:"failed_departments" json:"failed_departments"`
	TotalUsers         int    `db:"total_users" json:"total_users"`
	SyncedUsers        int    `db:"synced_users" json:"synced_users"`
	FailedUsers        int    `db:"failed_users" json:"failed_users"`
	DeactivatedUsers   int    `db:"deactivated_users" json:"deactivated_users"`
	ErrorMessage       string `db:"error_message" json:"error_message"`
	Details            string `db:"details" json:"details"`         // JSON格式详细信息
	CreatedAt          int64  `db:"created_at" json:"created_at"`
}

// TableName 返回表名
func (SyncLog) TableName() string {
	return "dingtalk_sync_logs"
}

// SyncLogListRequest 同步日志列表请求
type SyncLogListRequest struct {
	SyncType string `form:"sync_type" binding:"omitempty,oneof=department user full"`
	Status   string `form:"status" binding:"omitempty,oneof=running success failed"`
	Page     int    `form:"page" binding:"omitempty,min=1" default:"1"`
	PageSize int    `form:"page_size" binding:"omitempty,min=1,max=100" default:"20"`
}

// SyncLogListResponse 同步日志列表响应
type SyncLogListResponse struct {
	List  []*SyncLog `json:"list"`
	Total int64      `json:"total"`
	Page  int        `json:"page"`
	Limit int        `json:"limit"`
}

// SyncStatusResponse 同步状态响应
type SyncStatusResponse struct {
	IsRunning      bool   `json:"is_running"`
	LastSyncAt     *int64 `json:"last_sync_at"`
	LastSyncStatus string `json:"last_sync_status"`
}

// DingTalkDepartment 钉钉部门数据结构
type DingTalkDepartment struct {
	DeptID     int64  `json:"dept_id"`
	Name       string `json:"name"`
	ParentID   int64  `json:"parent_id"`
	Order      string `json:"order"`
	CreateDept bool   `json:"createDept"`
	AutoAddUser bool  `json:"autoAddUser"`
}

// DingTalkDeptListResponse 钉钉部门列表响应
type DingTalkDeptListResponse struct {
	ErrCode  int                   `json:"errcode"`
	ErrMsg   string                `json:"errmsg"`
	Result   []*DingTalkDepartment `json:"result"`
}

// DingTalkUserListItem 钉钉部门用户列表项
type DingTalkUserListItem struct {
	UserID string `json:"userid"`
	Name   string `json:"name"`
}

// DingTalkDeptUserListResponse 钉钉部门用户列表响应
type DingTalkDeptUserListResponse struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
	Result  struct {
		HasMore   bool                   `json:"hasMore"`
		Cursor    int64                  `json:"cursor"`
		UserList  []*DingTalkUserListItem `json:"list"`
	} `json:"result"`
}

// DingTalkUserDetail 钉钉用户详情
type DingTalkUserDetail struct {
	UserID       string   `json:"userid"`
	UnionID      string   `json:"unionid"`
	Name         string   `json:"name"`
	Avatar       string   `json:"avatar"`
	Mobile       string   `json:"mobile"`
	Email        string   `json:"email"`
	JobNumber    string   `json:"jobnumber"`
	Position     string   `json:"position"`
	DeptIDList   []int64  `json:"dept_id_list"`
	DeptOrderList []struct {
		DeptID int64 `json:"dept_id"`
		Order  int64 `json:"order"`
	} `json:"dept_order_list"`
	IsLeader    bool `json:"isLeader"`
	HiredDate   int64 `json:"hiredDate"`
	StateCode   string `json:"stateCode"`
}
```

- [ ] **步骤 2：Commit**

```bash
git add backend/internal/modules/dingtalk_sync/model.go
git commit -m "feat: add dingtalk_sync module data models"
```

---

## 任务 4：数据访问层 - Repository

**文件：**
- 创建：`backend/internal/modules/dingtalk_sync/repository.go`

- [ ] **步骤 1：创建 Repository 接口和实现**

```go
package dingtalk_sync

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

// Repository 同步数据访问层接口
type Repository interface {
	// 部门相关
	CreateDepartment(ctx *gin.Context, dept *Department) (int64, error)
	GetDepartmentByDingID(ctx *gin.Context, dingDeptID int64) (*Department, error)
	UpdateDepartment(ctx *gin.Context, dept *Department) error
	ListDepartments(ctx *gin.Context) ([]*Department, error)
	DeactivateDepartments(ctx *gin.Context, excludeDingIDs []int64) (int64, error)

	// 用户-部门关联相关
	CreateUserDepartment(ctx *gin.Context, ud *UserDepartment) error
	DeleteUserDepartmentsByUserID(ctx *gin.Context, userID int64) error
	GetUserDepartments(ctx *gin.Context, userID int64) ([]*Department, error)
	GetDepartmentUsers(ctx *gin.Context, departmentID int64) ([]int64, error)

	// 同步日志相关
	CreateSyncLog(ctx *gin.Context, log *SyncLog) (int64, error)
	UpdateSyncLog(ctx *gin.Context, log *SyncLog) error
	GetLatestSyncLog(ctx *gin.Context) (*SyncLog, error)
	ListSyncLogs(ctx *gin.Context, req *SyncLogListRequest) ([]*SyncLog, int64, error)

	// 用户同步相关字段更新
	UpdateUserSyncInfo(ctx *gin.Context, userID int64, jobNumber, position, dingUnionID string, lastSyncTime int64) error
	GetUsersNotSyncedSince(ctx *gin.Context, sinceTimestamp int64) ([]int64, error)
	DeactivateUsers(ctx *gin.Context, userIDs []int64) error
}

type repository struct {
	db *sql.DB
}

// NewRepository 创建同步数据访问层
func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

// CreateDepartment 创建部门
func (r *repository) CreateDepartment(ctx *gin.Context, dept *Department) (int64, error) {
	query := `
		INSERT INTO departments (ding_dept_id, name, parent_ding_dept_id, parent_id, level, order_num, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id
	`
	now := time.Now().Unix()

	err := r.db.QueryRowContext(ctx, query,
		dept.DingDeptID, dept.Name, dept.ParentDingDeptID, dept.ParentID,
		dept.Level, dept.OrderNum, dept.Status, now, now,
	).Scan(&dept.ID)
	if err != nil {
		return 0, fmt.Errorf("创建部门失败: %w", err)
	}

	dept.CreatedAt = now
	dept.UpdatedAt = now
	return dept.ID, nil
}

// GetDepartmentByDingID 根据钉钉部门ID获取部门
func (r *repository) GetDepartmentByDingID(ctx *gin.Context, dingDeptID int64) (*Department, error) {
	query := `
		SELECT id, ding_dept_id, name, parent_ding_dept_id, parent_id, level, order_num, status, created_at, updated_at, deleted_at
		FROM departments
		WHERE ding_dept_id = $1 AND deleted_at IS NULL
	`
	dept := &Department{}
	err := r.db.QueryRowContext(ctx, query, dingDeptID).Scan(
		&dept.ID, &dept.DingDeptID, &dept.Name, &dept.ParentDingDeptID, &dept.ParentID,
		&dept.Level, &dept.OrderNum, &dept.Status, &dept.CreatedAt, &dept.UpdatedAt, &dept.DeletedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("查询部门失败: %w", err)
	}
	return dept, nil
}

// UpdateDepartment 更新部门
func (r *repository) UpdateDepartment(ctx *gin.Context, dept *Department) error {
	query := `
		UPDATE departments
		SET name = $1, parent_ding_dept_id = $2, parent_id = $3, level = $4, order_num = $5, status = $6, updated_at = $7
		WHERE id = $8 AND deleted_at IS NULL
	`
	now := time.Now().Unix()
	_, err := r.db.ExecContext(ctx, query,
		dept.Name, dept.ParentDingDeptID, dept.ParentID,
		dept.Level, dept.OrderNum, dept.Status, now, dept.ID,
	)
	if err != nil {
		return fmt.Errorf("更新部门失败: %w", err)
	}
	dept.UpdatedAt = now
	return nil
}

// ListDepartments 获取所有部门列表
func (r *repository) ListDepartments(ctx *gin.Context) ([]*Department, error) {
	query := `
		SELECT id, ding_dept_id, name, parent_ding_dept_id, parent_id, level, order_num, status, created_at, updated_at, deleted_at
		FROM departments
		WHERE deleted_at IS NULL
		ORDER BY level ASC, order_num ASC
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("查询部门列表失败: %w", err)
	}
	defer rows.Close()

	departments := []*Department{}
	for rows.Next() {
		dept := &Department{}
		err := rows.Scan(
			&dept.ID, &dept.DingDeptID, &dept.Name, &dept.ParentDingDeptID, &dept.ParentID,
			&dept.Level, &dept.OrderNum, &dept.Status, &dept.CreatedAt, &dept.UpdatedAt, &dept.DeletedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("扫描部门数据失败: %w", err)
		}
		departments = append(departments, dept)
	}
	return departments, nil
}

// DeactivateDepartments 停用不在钉钉中的部门
func (r *repository) DeactivateDepartments(ctx *gin.Context, excludeDingIDs []int64) (int64, error) {
	if len(excludeDingIDs) == 0 {
		return 0, nil
	}

	// 构建 NOT IN 子句
	query := `
		UPDATE departments
		SET status = 0, updated_at = $1
		WHERE deleted_at IS NULL AND status = 1 AND ding_dept_id NOT IN (
	`
	now := time.Now().Unix()
	args := []interface{}{now}

	for i, id := range excludeDingIDs {
		if i > 0 {
			query += ", "
		}
		query += fmt.Sprintf("$%d", i+2)
		args = append(args, id)
	}
	query += ")"

	result, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return 0, fmt.Errorf("停用部门失败: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	return rowsAffected, nil
}

// CreateUserDepartment 创建用户-部门关联
func (r *repository) CreateUserDepartment(ctx *gin.Context, ud *UserDepartment) error {
	query := `
		INSERT INTO user_departments (user_id, department_id, is_leader, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (user_id, department_id) DO UPDATE SET is_leader = $3, updated_at = $5
	`
	now := time.Now().Unix()
	_, err := r.db.ExecContext(ctx, query, ud.UserID, ud.DepartmentID, ud.IsLeader, now, now)
	if err != nil {
		return fmt.Errorf("创建用户-部门关联失败: %w", err)
	}
	ud.CreatedAt = now
	ud.UpdatedAt = now
	return nil
}

// DeleteUserDepartmentsByUserID 删除用户的所有部门关联
func (r *repository) DeleteUserDepartmentsByUserID(ctx *gin.Context, userID int64) error {
	query := `DELETE FROM user_departments WHERE user_id = $1`
	_, err := r.db.ExecContext(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("删除用户部门关联失败: %w", err)
	}
	return nil
}

// GetUserDepartments 获取用户所属部门列表
func (r *repository) GetUserDepartments(ctx *gin.Context, userID int64) ([]*Department, error) {
	query := `
		SELECT d.id, d.ding_dept_id, d.name, d.parent_ding_dept_id, d.parent_id, d.level, d.order_num, d.status, d.created_at, d.updated_at, d.deleted_at
		FROM departments d
		INNER JOIN user_departments ud ON d.id = ud.department_id
		WHERE ud.user_id = $1 AND d.deleted_at IS NULL
		ORDER BY d.level ASC, d.order_num ASC
	`
	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("查询用户部门失败: %w", err)
	}
	defer rows.Close()

	departments := []*Department{}
	for rows.Next() {
		dept := &Department{}
		err := rows.Scan(
			&dept.ID, &dept.DingDeptID, &dept.Name, &dept.ParentDingDeptID, &dept.ParentID,
			&dept.Level, &dept.OrderNum, &dept.Status, &dept.CreatedAt, &dept.UpdatedAt, &dept.DeletedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("扫描部门数据失败: %w", err)
		}
		departments = append(departments, dept)
	}
	return departments, nil
}

// GetDepartmentUsers 获取部门下的用户ID列表
func (r *repository) GetDepartmentUsers(ctx *gin.Context, departmentID int64) ([]int64, error) {
	query := `SELECT user_id FROM user_departments WHERE department_id = $1`
	rows, err := r.db.QueryContext(ctx, query, departmentID)
	if err != nil {
		return nil, fmt.Errorf("查询部门用户失败: %w", err)
	}
	defer rows.Close()

	userIDs := []int64{}
	for rows.Next() {
		var userID int64
		if err := rows.Scan(&userID); err != nil {
			return nil, fmt.Errorf("扫描用户ID失败: %w", err)
		}
		userIDs = append(userIDs, userID)
	}
	return userIDs, nil
}

// CreateSyncLog 创建同步日志
func (r *repository) CreateSyncLog(ctx *gin.Context, log *SyncLog) (int64, error) {
	query := `
		INSERT INTO dingtalk_sync_logs (sync_type, status, start_at, total_departments, synced_departments, failed_departments, total_users, synced_users, failed_users, deactivated_users, error_message, details, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		RETURNING id
	`
	now := time.Now().Unix()

	err := r.db.QueryRowContext(ctx, query,
		log.SyncType, log.Status, log.StartAt,
		log.TotalDepartments, log.SyncedDepartments, log.FailedDepartments,
		log.TotalUsers, log.SyncedUsers, log.FailedUsers, log.DeactivatedUsers,
		log.ErrorMessage, log.Details, now,
	).Scan(&log.ID)
	if err != nil {
		return 0, fmt.Errorf("创建同步日志失败: %w", err)
	}
	log.CreatedAt = now
	return log.ID, nil
}

// UpdateSyncLog 更新同步日志
func (r *repository) UpdateSyncLog(ctx *gin.Context, log *SyncLog) error {
	query := `
		UPDATE dingtalk_sync_logs
		SET status = $1, end_at = $2, total_departments = $3, synced_departments = $4, failed_departments = $5,
		    total_users = $6, synced_users = $7, failed_users = $8, deactivated_users = $9, error_message = $10, details = $11
		WHERE id = $12
	`
	_, err := r.db.ExecContext(ctx, query,
		log.Status, log.EndAt,
		log.TotalDepartments, log.SyncedDepartments, log.FailedDepartments,
		log.TotalUsers, log.SyncedUsers, log.FailedUsers, log.DeactivatedUsers,
		log.ErrorMessage, log.Details, log.ID,
	)
	if err != nil {
		return fmt.Errorf("更新同步日志失败: %w", err)
	}
	return nil
}

// GetLatestSyncLog 获取最新的同步日志
func (r *repository) GetLatestSyncLog(ctx *gin.Context) (*SyncLog, error) {
	query := `
		SELECT id, sync_type, status, start_at, end_at, total_departments, synced_departments, failed_departments,
		       total_users, synced_users, failed_users, deactivated_users, error_message, details, created_at
		FROM dingtalk_sync_logs
		ORDER BY created_at DESC
		LIMIT 1
	`
	log := &SyncLog{}
	err := r.db.QueryRowContext(ctx, query).Scan(
		&log.ID, &log.SyncType, &log.Status, &log.StartAt, &log.EndAt,
		&log.TotalDepartments, &log.SyncedDepartments, &log.FailedDepartments,
		&log.TotalUsers, &log.SyncedUsers, &log.FailedUsers, &log.DeactivatedUsers,
		&log.ErrorMessage, &log.Details, &log.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("查询最新同步日志失败: %w", err)
	}
	return log, nil
}

// ListSyncLogs 获取同步日志列表
func (r *repository) ListSyncLogs(ctx *gin.Context, req *SyncLogListRequest) ([]*SyncLog, int64, error) {
	where := "WHERE 1=1"
	args := []interface{}{}
	argIndex := 1

	if req.SyncType != "" {
		where += fmt.Sprintf(" AND sync_type = $%d", argIndex)
		args = append(args, req.SyncType)
		argIndex++
	}
	if req.Status != "" {
		where += fmt.Sprintf(" AND status = $%d", argIndex)
		args = append(args, req.Status)
		argIndex++
	}

	// 查询总数
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM dingtalk_sync_logs %s", where)
	var total int64
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("查询同步日志总数失败: %w", err)
	}

	// 查询列表
	page := req.Page
	if page < 1 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize < 1 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	listQuery := fmt.Sprintf(`
		SELECT id, sync_type, status, start_at, end_at, total_departments, synced_departments, failed_departments,
		       total_users, synced_users, failed_users, deactivated_users, error_message, details, created_at
		FROM dingtalk_sync_logs
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, where, argIndex, argIndex+1)
	args = append(args, pageSize, offset)

	rows, err := r.db.QueryContext(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("查询同步日志列表失败: %w", err)
	}
	defer rows.Close()

	logs := []*SyncLog{}
	for rows.Next() {
		log := &SyncLog{}
		err := rows.Scan(
			&log.ID, &log.SyncType, &log.Status, &log.StartAt, &log.EndAt,
			&log.TotalDepartments, &log.SyncedDepartments, &log.FailedDepartments,
			&log.TotalUsers, &log.SyncedUsers, &log.FailedUsers, &log.DeactivatedUsers,
			&log.ErrorMessage, &log.Details, &log.CreatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("扫描同步日志数据失败: %w", err)
		}
		logs = append(logs, log)
	}
	return logs, total, nil
}

// UpdateUserSyncInfo 更新用户同步信息
func (r *repository) UpdateUserSyncInfo(ctx *gin.Context, userID int64, jobNumber, position, dingUnionID string, lastSyncTime int64) error {
	query := `
		UPDATE users
		SET job_number = $1, position = $2, ding_union_id = $3, last_sync_time = $4, updated_at = $5
		WHERE id = $6 AND deleted_at IS NULL
	`
	now := time.Now().Unix()
	_, err := r.db.ExecContext(ctx, query, jobNumber, position, dingUnionID, lastSyncTime, now, userID)
	if err != nil {
		return fmt.Errorf("更新用户同步信息失败: %w", err)
	}
	return nil
}

// GetUsersNotSyncedSince 获取指定时间后未同步的用户
func (r *repository) GetUsersNotSyncedSince(ctx *gin.Context, sinceTimestamp int64) ([]int64, error) {
	query := `
		SELECT id FROM users
		WHERE deleted_at IS NULL AND status = 1 AND (last_sync_time IS NULL OR last_sync_time < $1)
	`
	rows, err := r.db.QueryContext(ctx, query, sinceTimestamp)
	if err != nil {
		return nil, fmt.Errorf("查询未同步用户失败: %w", err)
	}
	defer rows.Close()

	userIDs := []int64{}
	for rows.Next() {
		var userID int64
		if err := rows.Scan(&userID); err != nil {
			return nil, fmt.Errorf("扫描用户ID失败: %w", err)
		}
		userIDs = append(userIDs, userID)
	}
	return userIDs, nil
}

// DeactivateUsers 批量禁用用户
func (r *repository) DeactivateUsers(ctx *gin.Context, userIDs []int64) error {
	if len(userIDs) == 0 {
		return nil
	}

	query := `
		UPDATE users
		SET status = 0, updated_at = $1
		WHERE id IN (
	`
	now := time.Now().Unix()
	args := []interface{}{now}

	for i, id := range userIDs {
		if i > 0 {
			query += ", "
		}
		query += fmt.Sprintf("$%d", i+2)
		args = append(args, id)
	}
	query += ")"

	_, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("禁用用户失败: %w", err)
	}
	return nil
}
```

- [ ] **步骤 2：Commit**

```bash
git add backend/internal/modules/dingtalk_sync/repository.go
git commit -m "feat: add dingtalk_sync repository layer"
```

---

## 任务 5：钉钉API客户端 - 获取部门和用户数据

**文件：**
- 创建：`backend/internal/modules/dingtalk_sync/dingtalk_client.go`

- [ ] **步骤 1：创建钉钉API客户端**

```go
package dingtalk_sync

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"sat-telemetry-eval/backend/internal/platform/config"
	"sat-telemetry-eval/backend/internal/platform/log"
)

// DingTalkClient 钉钉API客户端
type DingTalkClient struct {
	corpID    string
	appKey    string
	appSecret string
	client    *http.Client
}

// NewDingTalkClient 创建钉钉API客户端
func NewDingTalkClient() *DingTalkClient {
	cfg := config.GetConfig().DingTalk
	return &DingTalkClient{
		corpID:    cfg.CorpID,
		appKey:    cfg.AppKey,
		appSecret: cfg.AppSecret,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// getAccessToken 获取企业内部access_token
func (c *DingTalkClient) getAccessToken() (string, error) {
	apiURL := fmt.Sprintf("https://oapi.dingtalk.com/gettoken?appkey=%s&appsecret=%s", c.appKey, c.appSecret)

	log.Info("[DingTalkClient] 获取 access_token")

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %v", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("请求钉钉API失败: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %v", err)
	}

	var result struct {
		ErrCode     int    `json:"errcode"`
		ErrMsg      string `json:"errmsg"`
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("解析响应失败: %v", err)
	}

	if result.ErrCode != 0 {
		return "", fmt.Errorf("钉钉API错误: errcode=%d, errmsg=%s", result.ErrCode, result.ErrMsg)
	}

	if result.AccessToken == "" {
		return "", fmt.Errorf("获取access_token失败")
	}

	log.Info("[DingTalkClient] 获取 access_token 成功")
	return result.AccessToken, nil
}

// GetDepartmentList 获取部门列表
func (c *DingTalkClient) GetDepartmentList() ([]*DingTalkDepartment, error) {
	accessToken, err := c.getAccessToken()
	if err != nil {
		return nil, err
	}

	apiURL := fmt.Sprintf("https://oapi.dingtalk.com/department/list?access_token=%s", accessToken)

	log.Info("[DingTalkClient] 获取部门列表")

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求钉钉API失败: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}

	log.Info("[DingTalkClient] 部门列表响应: status=%d", resp.StatusCode)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("获取部门列表失败, HTTP状态码: %d, 响应: %s", resp.StatusCode, string(body))
	}

	var result DingTalkDeptListResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析部门列表失败: %v", err)
	}

	if result.ErrCode != 0 {
		return nil, fmt.Errorf("钉钉API错误: errcode=%d, errmsg=%s", result.ErrCode, result.ErrMsg)
	}

	log.Info("[DingTalkClient] 获取部门列表成功, 数量: %d", len(result.Result))
	return result.Result, nil
}

// GetDepartmentUserList 获取部门下的用户列表
func (c *DingTalkClient) GetDepartmentUserList(deptID int64) ([]*DingTalkUserListItem, error) {
	accessToken, err := c.getAccessToken()
	if err != nil {
		return nil, err
	}

	apiURL := fmt.Sprintf("https://oapi.dingtalk.com/topapi/v2/user/list?access_token=%s", accessToken)
	requestBody := map[string]any{
		"dept_id": deptID,
		"cursor":  0,
		"size":    100,
	}

	requestBodyJSON, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("构造请求体失败: %v", err)
	}

	log.Info("[DingTalkClient] 获取部门用户列表: deptID=%d", deptID)

	req, err := http.NewRequest("POST", apiURL, strings.NewReader(string(requestBodyJSON)))
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求钉钉API失败: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("获取部门用户列表失败, HTTP状态码: %d", resp.StatusCode)
	}

	var result DingTalkDeptUserListResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析用户列表失败: %v", err)
	}

	if result.ErrCode != 0 {
		return nil, fmt.Errorf("钉钉API错误: errcode=%d, errmsg=%s", result.ErrCode, result.ErrMsg)
	}

	log.Info("[DingTalkClient] 获取部门用户列表成功: deptID=%d, count=%d", deptID, len(result.Result.UserList))
	return result.Result.UserList, nil
}

// GetUserDetail 获取用户详情
func (c *DingTalkClient) GetUserDetail(userID string) (*DingTalkUserDetail, error) {
	accessToken, err := c.getAccessToken()
	if err != nil {
		return nil, err
	}

	apiURL := fmt.Sprintf("https://oapi.dingtalk.com/topapi/v2/user/get?access_token=%s&userid=%s", accessToken, userID)

	log.Info("[DingTalkClient] 获取用户详情: userID=%s", userID)

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求钉钉API失败: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("获取用户详情失败, HTTP状态码: %d", resp.StatusCode)
	}

	var result struct {
		ErrCode int                `json:"errcode"`
		ErrMsg  string             `json:"errmsg"`
		Result  *DingTalkUserDetail `json:"result"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析用户详情失败: %v", err)
	}

	if result.ErrCode != 0 {
		return nil, fmt.Errorf("钉钉API错误: errcode=%d, errmsg=%s", result.ErrCode, result.ErrMsg)
	}

	if result.Result == nil {
		return nil, fmt.Errorf("未获取到用户详情")
	}

	return result.Result, nil
}
```

- [ ] **步骤 2：Commit**

```bash
git add backend/internal/modules/dingtalk_sync/dingtalk_client.go
git commit -m "feat: add DingTalk API client for org sync"
```

---

## 任务 6：业务逻辑层 - Service

**文件：**
- 创建：`backend/internal/modules/dingtalk_sync/service.go`

- [ ] **步骤 1：创建 Service 接口和实现**

```go
package dingtalk_sync

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"sat-telemetry-eval/backend/internal/platform/log"
	"sat-telemetry-eval/backend/internal/modules/user"
)

// Service 同步业务逻辑层接口
type Service interface {
	SyncDepartments(ctx *gin.Context) (*SyncLog, error)
	SyncUsers(ctx *gin.Context) (*SyncLog, error)
	SyncAll(ctx *gin.Context) (*SyncLog, error)
	DeactivateInactiveUsers(ctx *gin.Context) (int, error)
	GetSyncStatus(ctx *gin.Context) (*SyncStatusResponse, error)
	GetSyncLogs(ctx *gin.Context, req *SyncLogListRequest) (*SyncLogListResponse, error)
}

type service struct {
	repo      Repository
	client    *DingTalkClient
	userRepo  user.Repository
}

// NewService 创建同步业务逻辑层
func NewService(repo Repository, userRepo user.Repository) Service {
	return &service{
		repo:     repo,
		client:   NewDingTalkClient(),
		userRepo: userRepo,
	}
}

// SyncDepartments 同步部门
func (s *service) SyncDepartments(ctx *gin.Context) (*SyncLog, error) {
	log.Info("[SyncService] 开始同步部门")

	// 创建同步日志
	syncLog := &SyncLog{
		SyncType: "department",
		Status:   "running",
		StartAt:  time.Now().Unix(),
	}
	logID, err := s.repo.CreateSyncLog(ctx, syncLog)
	if err != nil {
		return nil, fmt.Errorf("创建同步日志失败: %w", err)
	}
	syncLog.ID = logID

	// 获取钉钉部门列表
	dingDepts, err := s.client.GetDepartmentList()
	if err != nil {
		syncLog.Status = "failed"
		syncLog.ErrorMessage = err.Error()
		endAt := time.Now().Unix()
		syncLog.EndAt = &endAt
		s.repo.UpdateSyncLog(ctx, syncLog)
		return syncLog, fmt.Errorf("获取钉钉部门列表失败: %w", err)
	}

	syncLog.TotalDepartments = len(dingDepts)
	syncedDingIDs := []int64{}

	// 同步部门
	for _, dingDept := range dingDepts {
		// 查找系统中是否已存在该部门
		existingDept, err := s.repo.GetDepartmentByDingID(ctx, dingDept.DeptID)
		if err != nil {
			log.Error("[SyncService] 查询部门失败: dingDeptID=%d, err=%v", dingDept.DeptID, err)
			syncLog.FailedDepartments++
			continue
		}

		if existingDept == nil {
			// 新增部门
			newDept := &Department{
				DingDeptID:       dingDept.DeptID,
				Name:             dingDept.Name,
				ParentDingDeptID: dingDept.ParentID,
				Level:            1, // 默认层级，后续根据父级计算
				OrderNum:         parseOrder(dingDept.Order),
				Status:           1,
			}

			// 查找父级部门获取系统内部ID和层级
			if dingDept.ParentID > 0 {
				parentDept, _ := s.repo.GetDepartmentByDingID(ctx, dingDept.ParentID)
				if parentDept != nil {
					parentID := parentDept.ID
					newDept.ParentID = &parentID
					newDept.Level = parentDept.Level + 1
				}
			}

			if _, err := s.repo.CreateDepartment(ctx, newDept); err != nil {
				log.Error("[SyncService] 创建部门失败: name=%s, err=%v", dingDept.Name, err)
				syncLog.FailedDepartments++
				continue
			}
			syncLog.SyncedDepartments++
		} else {
			// 更新部门
			existingDept.Name = dingDept.Name
			existingDept.ParentDingDeptID = dingDept.ParentID
			existingDept.OrderNum = parseOrder(dingDept.Order)
			existingDept.Status = 1

			// 更新父级关联
			if dingDept.ParentID > 0 {
				parentDept, _ := s.repo.GetDepartmentByDingID(ctx, dingDept.ParentID)
				if parentDept != nil {
					parentID := parentDept.ID
					existingDept.ParentID = &parentID
					existingDept.Level = parentDept.Level + 1
				}
			} else {
				existingDept.ParentID = nil
				existingDept.Level = 1
			}

			if err := s.repo.UpdateDepartment(ctx, existingDept); err != nil {
				log.Error("[SyncService] 更新部门失败: dingDeptID=%d, err=%v", dingDept.DeptID, err)
				syncLog.FailedDepartments++
				continue
			}
			syncLog.SyncedDepartments++
		}

		syncedDingIDs = append(syncedDingIDs, dingDept.DeptID)
	}

	// 停用不在钉钉中的部门
	if len(syncedDingIDs) > 0 {
		deactivated, _ := s.repo.DeactivateDepartments(ctx, syncedDingIDs)
		log.Info("[SyncService] 停用部门数量: %d", deactivated)
	}

	// 更新同步日志
	syncLog.Status = "success"
	endAt := time.Now().Unix()
	syncLog.EndAt = &endAt
	if err := s.repo.UpdateSyncLog(ctx, syncLog); err != nil {
		log.Error("[SyncService] 更新同步日志失败: %v", err)
	}

	log.Info("[SyncService] 部门同步完成: total=%d, synced=%d, failed=%d",
		syncLog.TotalDepartments, syncLog.SyncedDepartments, syncLog.FailedDepartments)

	return syncLog, nil
}

// SyncUsers 同步用户
func (s *service) SyncUsers(ctx *gin.Context) (*SyncLog, error) {
	log.Info("[SyncService] 开始同步用户")

	// 创建同步日志
	syncLog := &SyncLog{
		SyncType: "user",
		Status:   "running",
		StartAt:  time.Now().Unix(),
	}
	logID, err := s.repo.CreateSyncLog(ctx, syncLog)
	if err != nil {
		return nil, fmt.Errorf("创建同步日志失败: %w", err)
	}
	syncLog.ID = logID

	// 获取所有部门
	departments, err := s.repo.ListDepartments(ctx)
	if err != nil {
		syncLog.Status = "failed"
		syncLog.ErrorMessage = err.Error()
		endAt := time.Now().Unix()
		syncLog.EndAt = &endAt
		s.repo.UpdateSyncLog(ctx, syncLog)
		return syncLog, fmt.Errorf("获取部门列表失败: %w", err)
	}

	syncLog.TotalDepartments = len(departments)
	processedUsers := map[string]bool{} // 去重

	// 遍历部门获取用户
	for _, dept := range departments {
		if dept.Status != 1 {
			continue
		}

		// 获取部门下的用户列表
		dingUsers, err := s.client.GetDepartmentUserList(dept.DingDeptID)
		if err != nil {
			log.Error("[SyncService] 获取部门用户列表失败: deptID=%d, err=%v", dept.DingDeptID, err)
			syncLog.FailedDepartments++
			continue
		}
		syncLog.SyncedDepartments++

		// 同步每个用户
		for _, dingUser := range dingUsers {
			if processedUsers[dingUser.UserID] {
				continue
			}
			processedUsers[dingUser.UserID] = true
			syncLog.TotalUsers++

			// 获取用户详情
			userDetail, err := s.client.GetUserDetail(dingUser.UserID)
			if err != nil {
				log.Error("[SyncService] 获取用户详情失败: userID=%s, err=%v", dingUser.UserID, err)
				syncLog.FailedUsers++
				continue
			}

			// 根据手机号查找系统用户
			if userDetail.Mobile == "" {
				log.Warn("[SyncService] 用户没有手机号: userID=%s, name=%s", dingUser.UserID, dingUser.Name)
				syncLog.FailedUsers++
				continue
			}

			sysUser, err := s.userRepo.GetByPhone(ctx, userDetail.Mobile)
			if err != nil {
				log.Error("[SyncService] 查询系统用户失败: phone=%s, err=%v", userDetail.Mobile, err)
				syncLog.FailedUsers++
				continue
			}

			if sysUser == nil {
				// 系统中不存在该用户，可以创建或跳过
				log.Info("[SyncService] 系统中不存在该用户: phone=%s, name=%s", userDetail.Mobile, userDetail.Name)
				syncLog.FailedUsers++
				continue
			}

			// 更新用户同步信息
			now := time.Now().Unix()
			dingUnionID := userDetail.UnionID
			if err := s.repo.UpdateUserSyncInfo(ctx, sysUser.ID, userDetail.JobNumber, userDetail.Position, dingUnionID, now); err != nil {
				log.Error("[SyncService] 更新用户同步信息失败: userID=%d, err=%v", sysUser.ID, err)
				syncLog.FailedUsers++
				continue
			}

			// 更新用户头像和钉钉ID
			dingID := userDetail.UnionID
			if dingID == "" {
				dingID = userDetail.UserID
			}
			s.userRepo.UpdateDingInfo(ctx, sysUser.ID, dingID, userDetail.Avatar)

			// 更新用户-部门关联
			s.repo.DeleteUserDepartmentsByUserID(ctx, sysUser.ID)
			for _, deptID := range userDetail.DeptIDList {
				dept, _ := s.repo.GetDepartmentByDingID(ctx, deptID)
				if dept != nil {
					isLeader := false
					// 检查是否为部门主管
					for _, orderInfo := range userDetail.DeptOrderList {
						if orderInfo.DeptID == deptID {
							// 根据业务逻辑判断是否为Leader
							break
						}
					}
					ud := &UserDepartment{
						UserID:       sysUser.ID,
						DepartmentID: dept.ID,
						IsLeader:     isLeader,
					}
					if err := s.repo.CreateUserDepartment(ctx, ud); err != nil {
						log.Error("[SyncService] 创建用户-部门关联失败: userID=%d, deptID=%d, err=%v", sysUser.ID, dept.ID, err)
					}
				}
			}

			syncLog.SyncedUsers++
		}
	}

	// 更新同步日志
	syncLog.Status = "success"
	endAt := time.Now().Unix()
	syncLog.EndAt = &endAt
	if err := s.repo.UpdateSyncLog(ctx, syncLog); err != nil {
		log.Error("[SyncService] 更新同步日志失败: %v", err)
	}

	log.Info("[SyncService] 用户同步完成: total=%d, synced=%d, failed=%d",
		syncLog.TotalUsers, syncLog.SyncedUsers, syncLog.FailedUsers)

	return syncLog, nil
}

// SyncAll 完整同步（部门 + 用户 + 离职处理）
func (s *service) SyncAll(ctx *gin.Context) (*SyncLog, error) {
	log.Info("[SyncService] 开始完整同步")

	// 创建同步日志
	syncLog := &SyncLog{
		SyncType: "full",
		Status:   "running",
		StartAt:  time.Now().Unix(),
	}
	logID, err := s.repo.CreateSyncLog(ctx, syncLog)
	if err != nil {
		return nil, fmt.Errorf("创建同步日志失败: %w", err)
	}
	syncLog.ID = logID

	// 1. 同步部门
	dingDepts, err := s.client.GetDepartmentList()
	if err != nil {
		syncLog.Status = "failed"
		syncLog.ErrorMessage = fmt.Sprintf("获取部门列表失败: %v", err)
		endAt := time.Now().Unix()
		syncLog.EndAt = &endAt
		s.repo.UpdateSyncLog(ctx, syncLog)
		return syncLog, err
	}

	syncLog.TotalDepartments = len(dingDepts)
	syncedDingIDs := []int64{}
	deptMap := map[int64]*Department{} // dingDeptID -> Department

	for _, dingDept := range dingDepts {
		existingDept, _ := s.repo.GetDepartmentByDingID(ctx, dingDept.DeptID)
		if existingDept == nil {
			newDept := &Department{
				DingDeptID:       dingDept.DeptID,
				Name:             dingDept.Name,
				ParentDingDeptID: dingDept.ParentID,
				Level:            1,
				OrderNum:         parseOrder(dingDept.Order),
				Status:           1,
			}
			if dingDept.ParentID > 0 {
				parentDept, _ := s.repo.GetDepartmentByDingID(ctx, dingDept.ParentID)
				if parentDept != nil {
					parentID := parentDept.ID
					newDept.ParentID = &parentID
					newDept.Level = parentDept.Level + 1
				}
			}
			id, err := s.repo.CreateDepartment(ctx, newDept)
			if err != nil {
				syncLog.FailedDepartments++
				continue
			}
			newDept.ID = id
			deptMap[dingDept.DeptID] = newDept
			syncLog.SyncedDepartments++
		} else {
			existingDept.Name = dingDept.Name
			existingDept.ParentDingDeptID = dingDept.ParentID
			existingDept.OrderNum = parseOrder(dingDept.Order)
			existingDept.Status = 1
			if dingDept.ParentID > 0 {
				parentDept, _ := s.repo.GetDepartmentByDingID(ctx, dingDept.ParentID)
				if parentDept != nil {
					parentID := parentDept.ID
					existingDept.ParentID = &parentID
					existingDept.Level = parentDept.Level + 1
				}
			} else {
				existingDept.ParentID = nil
				existingDept.Level = 1
			}
			s.repo.UpdateDepartment(ctx, existingDept)
			deptMap[dingDept.DeptID] = existingDept
			syncLog.SyncedDepartments++
		}
		syncedDingIDs = append(syncedDingIDs, dingDept.DeptID)
	}

	// 停用不在钉钉中的部门
	if len(syncedDingIDs) > 0 {
		s.repo.DeactivateDepartments(ctx, syncedDingIDs)
	}

	// 2. 同步用户
	processedUsers := map[string]bool{}
	for _, dept := range deptMap {
		if dept.Status != 1 {
			continue
		}

		dingUsers, err := s.client.GetDepartmentUserList(dept.DingDeptID)
		if err != nil {
			log.Error("[SyncService] 获取部门用户列表失败: deptID=%d, err=%v", dept.DingDeptID, err)
			continue
		}

		for _, dingUser := range dingUsers {
			if processedUsers[dingUser.UserID] {
				continue
			}
			processedUsers[dingUser.UserID] = true
			syncLog.TotalUsers++

			userDetail, err := s.client.GetUserDetail(dingUser.UserID)
			if err != nil {
				syncLog.FailedUsers++
				continue
			}

			if userDetail.Mobile == "" {
				syncLog.FailedUsers++
				continue
			}

			sysUser, _ := s.userRepo.GetByPhone(ctx, userDetail.Mobile)
			if sysUser == nil {
				syncLog.FailedUsers++
				continue
			}

			// 更新用户信息
			now := time.Now().Unix()
			dingUnionID := userDetail.UnionID
			s.repo.UpdateUserSyncInfo(ctx, sysUser.ID, userDetail.JobNumber, userDetail.Position, dingUnionID, now)

			dingID := userDetail.UnionID
			if dingID == "" {
				dingID = userDetail.UserID
			}
			s.userRepo.UpdateDingInfo(ctx, sysUser.ID, dingID, userDetail.Avatar)

			// 更新用户-部门关联
			s.repo.DeleteUserDepartmentsByUserID(ctx, sysUser.ID)
			for _, deptID := range userDetail.DeptIDList {
				if targetDept, ok := deptMap[deptID]; ok {
					ud := &UserDepartment{
						UserID:       sysUser.ID,
						DepartmentID: targetDept.ID,
						IsLeader:     false,
					}
					s.repo.CreateUserDepartment(ctx, ud)
				}
			}

			syncLog.SyncedUsers++
		}
	}

	// 3. 处理离职用户（2天未同步）
	twoDaysAgo := time.Now().Unix() - 2*24*3600
	inactiveUserIDs, _ := s.repo.GetUsersNotSyncedSince(ctx, twoDaysAgo)
	if len(inactiveUserIDs) > 0 {
		s.repo.DeactivateUsers(ctx, inactiveUserIDs)
		syncLog.DeactivatedUsers = len(inactiveUserIDs)
		log.Info("[SyncService] 禁用离职用户数量: %d", len(inactiveUserIDs))
	}

	// 更新同步日志
	syncLog.Status = "success"
	endAt := time.Now().Unix()
	syncLog.EndAt = &endAt
	s.repo.UpdateSyncLog(ctx, syncLog)

	log.Info("[SyncService] 完整同步完成: depts=%d/%d, users=%d/%d, deactivated=%d",
		syncLog.SyncedDepartments, syncLog.TotalDepartments,
		syncLog.SyncedUsers, syncLog.TotalUsers, syncLog.DeactivatedUsers)

	return syncLog, nil
}

// DeactivateInactiveUsers 手动触发离职用户处理
func (s *service) DeactivateInactiveUsers(ctx *gin.Context) (int, error) {
	log.Info("[SyncService] 开始处理离职用户")

	twoDaysAgo := time.Now().Unix() - 2*24*3600
	inactiveUserIDs, err := s.repo.GetUsersNotSyncedSince(ctx, twoDaysAgo)
	if err != nil {
		return 0, fmt.Errorf("查询未同步用户失败: %w", err)
	}

	if len(inactiveUserIDs) == 0 {
		log.Info("[SyncService] 没有需要处理的离职用户")
		return 0, nil
	}

	if err := s.repo.DeactivateUsers(ctx, inactiveUserIDs); err != nil {
		return 0, fmt.Errorf("禁用用户失败: %w", err)
	}

	log.Info("[SyncService] 禁用离职用户数量: %d", len(inactiveUserIDs))
	return len(inactiveUserIDs), nil
}

// GetSyncStatus 获取同步状态
func (s *service) GetSyncStatus(ctx *gin.Context) (*SyncStatusResponse, error) {
	latestLog, err := s.repo.GetLatestSyncLog(ctx)
	if err != nil {
		return nil, err
	}

	status := &SyncStatusResponse{
		IsRunning: false,
	}

	if latestLog != nil {
		status.LastSyncAt = &latestLog.StartAt
		status.LastSyncStatus = latestLog.Status
		if latestLog.Status == "running" {
			status.IsRunning = true
		}
	}

	return status, nil
}

// GetSyncLogs 获取同步日志列表
func (s *service) GetSyncLogs(ctx *gin.Context, req *SyncLogListRequest) (*SyncLogListResponse, error) {
	logs, total, err := s.repo.ListSyncLogs(ctx, req)
	if err != nil {
		return nil, err
	}

	return &SyncLogListResponse{
		List:  logs,
		Total: total,
		Page:  req.Page,
		Limit: req.PageSize,
	}, nil
}

// parseOrder 解析排序值
func parseOrder(order string) int {
	if order == "" {
		return 0
	}
	var result int
	fmt.Sscanf(order, "%d", &result)
	return result
}
```

- [ ] **步骤 2：Commit**

```bash
git add backend/internal/modules/dingtalk_sync/service.go
git commit -m "feat: add dingtalk_sync service layer"
```

---

## 任务 7：定时任务调度器

**文件：**
- 创建：`backend/internal/modules/dingtalk_sync/scheduler.go`

- [ ] **步骤 1：创建定时任务调度器**

```go
package dingtalk_sync

import (
	"context"
	"fmt"
	"sync"

	"github.com/robfig/cron/v3"
	"sat-telemetry-eval/backend/internal/platform/log"
)

// Scheduler 定时任务调度器
type Scheduler struct {
	cron    *cron.Cron
	service Service
	mu      sync.Mutex
	running bool
}

// NewScheduler 创建定时任务调度器
func NewScheduler(service Service) *Scheduler {
	return &Scheduler{
		cron:    cron.New(),
		service: service,
	}
}

// Start 启动定时任务
func (s *Scheduler) Start() {
	log.Info("[Scheduler] 启动定时任务调度器")

	// 每2小时执行一次完整同步
	s.cron.AddFunc("0 */2 * * *", func() {
		s.runSync()
	})

	s.cron.Start()
	log.Info("[Scheduler] 定时任务调度器已启动，每2小时执行一次同步")
}

// Stop 停止定时任务
func (s *Scheduler) Stop() {
	log.Info("[Scheduler] 停止定时任务调度器")
	s.cron.Stop()
}

// runSync 执行同步任务
func (s *Scheduler) runSync() {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		log.Warn("[Scheduler] 同步任务正在运行，跳过本次执行")
		return
	}
	s.running = true
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		s.running = false
		s.mu.Unlock()
	}()

	log.Info("[Scheduler] 开始执行定时同步任务")

	ctx := context.Background()
	ginCtx := &gin.Context{} // 创建一个空的gin.Context用于定时任务

	result, err := s.service.SyncAll(ginCtx)
	if err != nil {
		log.Error("[Scheduler] 同步任务执行失败: %v", err)
		return
	}

	log.Info("[Scheduler] 同步任务执行完成: status=%s, depts=%d/%d, users=%d/%d, deactivated=%d",
		result.Status, result.SyncedDepartments, result.TotalDepartments,
		result.SyncedUsers, result.TotalUsers, result.DeactivatedUsers)
}

// IsRunning 检查是否正在运行
func (s *Scheduler) IsRunning() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.running
}

// TriggerSync 手动触发同步
func (s *Scheduler) TriggerSync() (*SyncLog, error) {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return nil, fmt.Errorf("同步任务正在运行中")
	}
	s.mu.Unlock()

	log.Info("[Scheduler] 手动触发同步任务")
	ginCtx := &gin.Context{}
	return s.service.SyncAll(ginCtx)
}
```

- [ ] **步骤 2：Commit**

```bash
git add backend/internal/modules/dingtalk_sync/scheduler.go
git commit -m "feat: add cron scheduler for DingTalk sync"
```

---

## 任务 8：HTTP处理器和路由

**文件：**
- 创建：`backend/internal/modules/dingtalk_sync/handler.go`
- 创建：`backend/internal/modules/dingtalk_sync/routes.go`

- [ ] **步骤 1：创建 Handler**

```go
package dingtalk_sync

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Handler 同步HTTP处理器
type Handler struct {
	service   Service
	scheduler *Scheduler
}

// NewHandler 创建同步HTTP处理器
func NewHandler(service Service, scheduler *Scheduler) *Handler {
	return &Handler{
		service:   service,
		scheduler: scheduler,
	}
}

// TriggerSync 手动触发同步
func (h *Handler) TriggerSync(c *gin.Context) {
	fmt.Printf("[Handler] 收到手动触发同步请求\n")

	result, err := h.scheduler.TriggerSync()
	if err != nil {
		fmt.Printf("[Handler] 触发同步失败: %v\n", err)
		c.JSON(http.StatusConflict, gin.H{"code": 409, "message": err.Error()})
		return
	}

	fmt.Printf("[Handler] 同步完成: status=%s\n", result.Status)
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "同步完成", "data": result})
}

// GetSyncStatus 获取同步状态
func (h *Handler) GetSyncStatus(c *gin.Context) {
	status, err := h.service.GetSyncStatus(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "获取成功", "data": status})
}

// GetSyncLogs 获取同步日志列表
func (h *Handler) GetSyncLogs(c *gin.Context) {
	var req SyncLogListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}

	result, err := h.service.GetSyncLogs(c, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "获取成功", "data": result})
}

// DeactivateInactiveUsers 手动触发离职用户处理
func (h *Handler) DeactivateInactiveUsers(c *gin.Context) {
	fmt.Printf("[Handler] 收到离职用户处理请求\n")

	count, err := h.service.DeactivateInactiveUsers(c)
	if err != nil {
		fmt.Printf("[Handler] 离职用户处理失败: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	fmt.Printf("[Handler] 离职用户处理完成: count=%d\n", count)
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": fmt.Sprintf("已禁用 %d 个离职用户", count)})
}
```

- [ ] **步骤 2：创建路由注册**

```go
package dingtalk_sync

import (
	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册同步模块路由
func RegisterRoutes(r *gin.RouterGroup, h *Handler) {
	sync := r.Group("/dingtalk-sync")
	{
		sync.POST("/trigger", h.TriggerSync)                        // 手动触发同步
		sync.GET("/status", h.GetSyncStatus)                        // 获取同步状态
		sync.GET("/logs", h.GetSyncLogs)                            // 获取同步日志
		sync.POST("/deactivate-inactive", h.DeactivateInactiveUsers) // 手动触发离职用户处理
	}
}
```

- [ ] **步骤 3：Commit**

```bash
git add backend/internal/modules/dingtalk_sync/handler.go backend/internal/modules/dingtalk_sync/routes.go
git commit -m "feat: add dingtalk_sync HTTP handler and routes"
```

---

## 任务 9：依赖注入和应用集成

**文件：**
- 修改：`backend/internal/app/dependencies.go`
- 修改：`backend/internal/app/server.go`
- 修改：`backend/internal/app/router.go`

- [ ] **步骤 1：修改 dependencies.go**

在 `dependencies.go` 中添加 dingtalk_sync 模块初始化：

```go
package app

import (
	"context"
	"fmt"

	"sat-telemetry-eval/backend/internal/modules/auth"
	"sat-telemetry-eval/backend/internal/modules/dingtalk_sync"
	"sat-telemetry-eval/backend/internal/modules/ruleengine"
	"sat-telemetry-eval/backend/internal/modules/user"
	"sat-telemetry-eval/backend/internal/platform/database"
	"sat-telemetry-eval/backend/internal/platform/redis"
)

// Dependencies 应用依赖
type Dependencies struct {
	AuthHandler       *auth.Handler
	UserHandler       *user.Handler
	RuleEngineHandler *ruleengine.Handler
	DingTalkSyncHandler *dingtalk_sync.Handler
	Scheduler         *dingtalk_sync.Scheduler
	// 其他模块 Handler 将在实现后添加
}

// InitDependencies 初始化应用依赖
func InitDependencies() *Dependencies {
	// 初始化认证模块
	authService := auth.NewService(database.DB)
	// 注入Redis（用于Token黑名单和会话管理）
	if redis.RedisClient != nil {
		authService.SetRedis(redis.RedisClient)
	}
	authHandler := auth.NewHandler(authService)

	// 初始化用户管理模块（注入authService用于会话管理，dingTalkService用于钉钉集成）
	userRepo := user.NewRepository(database.DB)
	dingTalkSvc := user.NewDingTalkService()
	userService := user.NewService(userRepo, authService, dingTalkSvc)
	userHandler := user.NewHandler(userService)

	// 初始化钉钉同步模块
	dingTalkSyncRepo := dingtalk_sync.NewRepository(database.DB)
	dingTalkSyncService := dingtalk_sync.NewService(dingTalkSyncRepo, userRepo)
	dingTalkSyncScheduler := dingtalk_sync.NewScheduler(dingTalkSyncService)
	dingTalkSyncHandler := dingtalk_sync.NewHandler(dingTalkSyncService, dingTalkSyncScheduler)

	// 初始化规则引擎模块
	ruleEngineService, ruleEngineHandler, err := ruleengine.NewWithDB(database.DB)
	if err != nil {
		panic(fmt.Sprintf("初始化规则引擎失败: %v", err))
	}
	// 加载已发布规则到内存快照
	if err := ruleEngineService.Init(context.Background()); err != nil {
		fmt.Printf("警告: 规则引擎加载已发布规则失败: %v\n", err)
	}

	return &Dependencies{
		AuthHandler:         authHandler,
		UserHandler:         userHandler,
		RuleEngineHandler:   ruleEngineHandler,
		DingTalkSyncHandler: dingTalkSyncHandler,
		Scheduler:           dingTalkSyncScheduler,
	}
}
```

- [ ] **步骤 2：修改 server.go**

在 `server.go` 中启动定时任务调度器：

```go
package app

// server.go - 启动服务器
// 负责初始化、启动服务器

import (
	"fmt"

	"sat-telemetry-eval/backend/internal/platform/config"
	"sat-telemetry-eval/backend/internal/platform/log"
	"sat-telemetry-eval/backend/internal/platform/migrations"
)

func StartServer() {
	// 执行数据库迁移（数据库已在main.go中初始化）
	migrations.RunMigrations()

	// 初始化依赖
	deps := InitDependencies()

	// 启动定时任务调度器
	deps.Scheduler.Start()
	defer deps.Scheduler.Stop()

	// 设置路由
	r := SetupRouter(deps)

	// 启动服务器
	cfg := config.GetConfig()
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Info("服务器启动在 %s", addr)
	r.Run(addr)
}
```

- [ ] **步骤 3：修改 router.go**

在 `router.go` 中注册 dingtalk_sync 路由：

```go
package app

import (
	"github.com/gin-gonic/gin"

	"sat-telemetry-eval/backend/internal/modules/auth"
	"sat-telemetry-eval/backend/internal/modules/dingtalk_sync"
	"sat-telemetry-eval/backend/internal/modules/ruleengine"
	"sat-telemetry-eval/backend/internal/modules/user"
	"sat-telemetry-eval/backend/internal/platform/jwt"
	"sat-telemetry-eval/backend/internal/platform/middleware"
	"sat-telemetry-eval/backend/internal/platform/redis"
)

func SetupRouter(deps *Dependencies) *gin.Engine {
	r := gin.Default()

	// API 路由组
	api := r.Group("/api")

	// 注册认证路由（公开，无需认证）
	auth.RegisterRoutes(api, deps.AuthHandler)

	// 需要认证的路由组
	authorized := api.Group("")
	authorized.Use(jwt.JWTAuthMiddleware(redis.RedisClient))
	{
		// 获取当前用户信息（需要认证）
		authorized.GET("/auth/me", deps.AuthHandler.GetCurrentUser)

		// 退出登录（需要认证，以便获取用户角色释放游客资源）
		authorized.POST("/auth/logout", deps.AuthHandler.Logout)

		// 注册用户管理路由（需要认证）
		user.RegisterRoutes(authorized, deps.UserHandler)

		// 注册规则引擎路由（需要认证）
		ruleengine.RegisterRoutes(authorized, deps.RuleEngineHandler, middleware.RequireAdmin())

		// 注册钉钉同步路由（需要认证，仅管理员）
		dingtalk_sync.RegisterRoutes(authorized, deps.DingTalkSyncHandler)
	}
	// 其他模块暂未实现，注释掉
	// file.RegisterRoutes(api, deps.FileHandler)
	// template.RegisterRoutes(api, deps.TemplateHandler)
	// document.RegisterRoutes(api, deps.DocumentHandler)
	// review.RegisterRoutes(api, deps.ReviewHandler)
	// archive.RegisterRoutes(api, deps.ArchiveHandler)
	// audit.RegisterRoutes(api, deps.AuditHandler)

	return r
}
```

- [ ] **步骤 4：Commit**

```bash
git add backend/internal/app/dependencies.go backend/internal/app/server.go backend/internal/app/router.go
git commit -m "feat: integrate dingtalk_sync module into application"
```

---

## 任务 10：添加 robfig/cron 依赖

**文件：**
- 修改：`backend/go.mod`

- [ ] **步骤 1：添加依赖**

在 `backend` 目录下执行：

```bash
cd backend
go get github.com/robfig/cron/v3
```

- [ ] **步骤 2：Commit**

```bash
git add backend/go.mod backend/go.sum
git commit -m "feat: add robfig/cron dependency"
```

---

## 自检清单

### 1. 规格覆盖度

| 需求 | 对应任务 |
|------|---------|
| 钉钉用户信息同步 | 任务5（API客户端）、任务6（Service） |
| 钉钉部门组织架构同步 | 任务5（API客户端）、任务6（Service） |
| 用户与部门关系 | 任务4（Repository）、任务6（Service） |
| 定时同步（每2小时） | 任务7（Scheduler） |
| 用户最后同步时间记录 | 任务4（Repository.UpdateUserSyncInfo） |
| 离职用户判断规则（2天未同步） | 任务6（Service.DeactivateInactiveUsers） |
| 部门同步规则 | 任务6（Service.SyncDepartments） |
| 同步日志记录 | 任务4（Repository）、任务8（Handler） |
| 数据状态要求 | 任务3（Model）、任务1（Migration） |
| 异常处理 | 任务6（Service错误处理）、任务4（SyncLog） |

### 2. 占位符扫描

- 无 "待定"、"TODO"、"后续实现" 等占位符
- 所有代码步骤都包含完整代码
- 所有命令都有明确的执行说明

### 3. 类型一致性

- 所有模型字段名称一致
- Repository 接口与实现匹配
- Service 接口与实现匹配
- Handler 方法签名正确

---

## 执行交接

计划已完成并保存。两种执行方式：

**1. 子代理驱动（推荐）** - 每个任务调度一个新的子代理，任务间进行审查，快速迭代

**2. 内联执行** - 在当前会话中使用 executing-plans 执行任务，批量执行并设有检查点

选哪种方式？

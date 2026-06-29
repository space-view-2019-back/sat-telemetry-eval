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

-- 添加自引用外键约束（PostgreSQL 需要先建表再加约束）
ALTER TABLE departments ADD CONSTRAINT fk_departments_parent_id 
    FOREIGN KEY (parent_id) REFERENCES departments(id) ON DELETE SET NULL;

-- 部门表索引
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
CREATE INDEX IF NOT EXISTS idx_user_departments_department_id ON user_departments(department_id);

-- 4. 创建同步日志表
CREATE TABLE IF NOT EXISTS dingtalk_sync_logs (
    id BIGSERIAL PRIMARY KEY,
    sync_type VARCHAR(50) NOT NULL CHECK (sync_type IN ('department', 'user', 'full')),  -- 'department', 'user', 'full'
    status VARCHAR(20) NOT NULL CHECK (status IN ('running', 'success', 'failed')),       -- 'running', 'success', 'failed'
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

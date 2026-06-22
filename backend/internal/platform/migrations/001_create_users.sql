-- 用户表
CREATE TABLE IF NOT EXISTS users (
    id BIGSERIAL PRIMARY KEY,
    username VARCHAR(50) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    email VARCHAR(100) DEFAULT '',
    phone VARCHAR(20) DEFAULT '',
    real_name VARCHAR(50) DEFAULT '',
    avatar VARCHAR(255) DEFAULT '',
    status INTEGER NOT NULL DEFAULT 1, -- 1:正常 0:禁用
    last_login_at BIGINT,
    last_login_ip VARCHAR(45) DEFAULT '',
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL,
    deleted_at BIGINT
);

-- 创建索引
CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);
CREATE INDEX IF NOT EXISTS idx_users_status ON users(status);
CREATE INDEX IF NOT EXISTS idx_users_deleted_at ON users(deleted_at);

-- 登录日志表
CREATE TABLE IF NOT EXISTS login_logs (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT REFERENCES users(id),
    ip VARCHAR(45) NOT NULL,
    user_agent TEXT,
    login_type VARCHAR(20) NOT NULL, -- password, dingtalk
    status INTEGER NOT NULL, -- 1:成功 0:失败
    fail_reason VARCHAR(255),
    login_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- 创建索引
CREATE INDEX IF NOT EXISTS idx_login_logs_user_id ON login_logs(user_id);
CREATE INDEX IF NOT EXISTS idx_login_logs_login_at ON login_logs(login_at);
CREATE INDEX IF NOT EXISTS idx_login_logs_status ON login_logs(status);

-- 初始化管理员账号 (密码: admin123)
INSERT INTO users (username, password_hash, real_name, status, created_at, updated_at) 
VALUES ('admin', '$2a$10$N.zmdr9k7uOCQtLqIT4G1Z2dHUuL/M1kE5K7ZZzzzzzzzzzzzzzzz', '管理员', 1, EXTRACT(EPOCH FROM NOW()), EXTRACT(EPOCH FROM NOW()))
ON CONFLICT (username) DO NOTHING;

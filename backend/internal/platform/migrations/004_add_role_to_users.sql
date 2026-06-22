-- 为用户表添加角色字段
ALTER TABLE users ADD COLUMN IF NOT EXISTS role VARCHAR(20) NOT NULL DEFAULT 'user';

-- 设置管理员角色（用户ID=1或用户名为admin）
UPDATE users SET role = 'admin' WHERE id = 1 OR username = 'admin';

-- 设置游客角色
UPDATE users SET role = 'guest' WHERE username LIKE 'guest_%';

-- 创建索引便于按角色查询
CREATE INDEX IF NOT EXISTS idx_users_role ON users(role);

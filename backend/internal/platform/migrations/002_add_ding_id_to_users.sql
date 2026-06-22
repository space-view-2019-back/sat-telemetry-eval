-- 为用户表添加钉钉ID字段
ALTER TABLE users ADD COLUMN IF NOT EXISTS ding_id VARCHAR(100) DEFAULT '';

-- 创建索引
CREATE INDEX IF NOT EXISTS idx_users_ding_id ON users(ding_id);

-- 更新现有数据的ding_id字段（如果有的话）
-- 注意：这里只是添加字段，现有数据的ding_id将为空字符串
-- 已有的钉钉用户需要重新登录来更新ding_id

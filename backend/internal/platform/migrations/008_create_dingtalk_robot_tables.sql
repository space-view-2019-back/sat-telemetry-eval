-- 008: 钉钉机器人配置表和消息历史表
-- 用于消息中心功能

-- 钉钉机器人配置表
CREATE TABLE IF NOT EXISTS dingtalk_robots (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    webhook_url TEXT NOT NULL,
    sign_key VARCHAR(255) NOT NULL DEFAULT '',
    status SMALLINT NOT NULL DEFAULT 1,  -- 1:启用 0:禁用
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL,
    deleted_at BIGINT DEFAULT NULL
);

-- 钉钉消息历史表
CREATE TABLE IF NOT EXISTS dingtalk_messages (
    id BIGSERIAL PRIMARY KEY,
    robot_id BIGINT NOT NULL REFERENCES dingtalk_robots(id),
    title VARCHAR(500) NOT NULL DEFAULT '',
    content TEXT NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',  -- pending:待发送 sending:发送中 sent:已发送 failed:发送失败
    send_at BIGINT DEFAULT NULL,
    error_message TEXT DEFAULT '',
    created_at BIGINT NOT NULL
);

-- 索引
CREATE INDEX IF NOT EXISTS idx_dingtalk_messages_robot_id ON dingtalk_messages(robot_id);
CREATE INDEX IF NOT EXISTS idx_dingtalk_messages_status ON dingtalk_messages(status);
CREATE INDEX IF NOT EXISTS idx_dingtalk_messages_created_at ON dingtalk_messages(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_dingtalk_robots_status ON dingtalk_robots(status);

-- 007: 增加连续判读次数 和 条件组合表
-- 创建时间: 2026-07-08

-- 1. rule_set 表增加 consecutive_count 字段
ALTER TABLE rule_set ADD COLUMN IF NOT EXISTS consecutive_count INT NOT NULL DEFAULT 1;

-- 2. 创建条件组合表
CREATE TABLE IF NOT EXISTS condition_group (
    id               BIGSERIAL PRIMARY KEY,
    code             VARCHAR(128) NOT NULL UNIQUE,
    name             VARCHAR(255) NOT NULL,
    rule_type        VARCHAR(16) NOT NULL DEFAULT '',
    target_object    VARCHAR(64) NOT NULL DEFAULT '',
    expression       JSONB NOT NULL,
    status           VARCHAR(32) NOT NULL DEFAULT 'DISABLED',
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_condition_group_code ON condition_group(code);
CREATE INDEX IF NOT EXISTS idx_condition_group_status ON condition_group(status);

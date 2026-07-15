-- 规则引擎数据库表
-- 创建时间: 2026-06-15

-- 规则集表
CREATE TABLE IF NOT EXISTS rule_set (
    id                BIGSERIAL PRIMARY KEY,
    code              VARCHAR(128) NOT NULL UNIQUE,
    name              VARCHAR(255) NOT NULL,
    algorithm_code    VARCHAR(64) NOT NULL,
    rule_type         VARCHAR(16) NOT NULL DEFAULT '',
    target_object     VARCHAR(64) NOT NULL DEFAULT '',
    consecutive_count INT NOT NULL DEFAULT 1,
    current_version   BIGINT DEFAULT 0,
    status            VARCHAR(32) NOT NULL DEFAULT 'DISABLED',
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 条件组合表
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

-- 规则版本表
CREATE TABLE IF NOT EXISTS rule_version (
    id            BIGSERIAL PRIMARY KEY,
    rule_set_id   BIGINT NOT NULL REFERENCES rule_set(id),
    version       BIGINT NOT NULL,
    definition    JSONB NOT NULL,
    generated_js  TEXT,
    checksum      VARCHAR(64) NOT NULL,
    status        VARCHAR(32) NOT NULL,
    created_by    VARCHAR(128),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(rule_set_id, version)
);

-- 索引
CREATE INDEX IF NOT EXISTS idx_rule_set_code ON rule_set(code);
CREATE INDEX IF NOT EXISTS idx_rule_set_status ON rule_set(status);
CREATE INDEX IF NOT EXISTS idx_rule_version_rule_set_id ON rule_version(rule_set_id);
CREATE INDEX IF NOT EXISTS idx_rule_version_status ON rule_version(rule_set_id, status);
CREATE INDEX IF NOT EXISTS idx_rule_version_version ON rule_version(rule_set_id, version DESC);
CREATE INDEX IF NOT EXISTS idx_condition_group_code ON condition_group(code);
CREATE INDEX IF NOT EXISTS idx_condition_group_status ON condition_group(status);

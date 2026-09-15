-- 014: 每日报告配置 — 星上软件版本统计勾选项
-- 与 daily_report_config_item（判读规则）分离：按遥测参数代号配置，非 B_JUDGE_ITEM

CREATE TABLE IF NOT EXISTS daily_report_config_version_item (
    id                BIGSERIAL PRIMARY KEY,
    config_id         BIGINT       NOT NULL REFERENCES daily_report_config(id) ON DELETE CASCADE,
    para_code         VARCHAR(64)  NOT NULL,
    para_name         VARCHAR(256) NOT NULL DEFAULT '',
    software_name     VARCHAR(128) NOT NULL DEFAULT '',
    software_category VARCHAR(32)  NOT NULL DEFAULT '',
    remark            TEXT         NOT NULL DEFAULT '',
    sort_order        INT          NOT NULL DEFAULT 0,
    updated_at        TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    UNIQUE (config_id, para_code)
);

CREATE INDEX IF NOT EXISTS idx_daily_report_config_version_item_config
    ON daily_report_config_version_item(config_id);

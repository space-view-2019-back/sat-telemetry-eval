-- 015: 每日报告运行 — 星上软件版本统计快照
-- 执行瞬间按配置勾选项采集遥测工程值，与配置表分离

CREATE TABLE IF NOT EXISTS daily_report_run_version_item (
    id                BIGSERIAL PRIMARY KEY,
    run_id            BIGINT       NOT NULL REFERENCES daily_report_run(id) ON DELETE CASCADE,
    para_code         VARCHAR(64)  NOT NULL,
    para_name         VARCHAR(256) NOT NULL DEFAULT '',
    software_name     VARCHAR(128) NOT NULL DEFAULT '',
    software_category VARCHAR(32)  NOT NULL DEFAULT '',
    remark            TEXT         NOT NULL DEFAULT '',
    actual_value      VARCHAR(128) NOT NULL DEFAULT '',
    sort_order        INT          NOT NULL DEFAULT 0,
    created_at        TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_daily_report_run_version_item_run
    ON daily_report_run_version_item(run_id);

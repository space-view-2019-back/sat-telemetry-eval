-- 012: 每日判读报告运行明细（每条勾选规则一次判读结果）
-- 创建时间: 2026-08-11

CREATE TABLE IF NOT EXISTS daily_report_run_item (
    id              BIGSERIAL PRIMARY KEY,
    run_id          BIGINT       NOT NULL REFERENCES daily_report_run(id) ON DELETE CASCADE,
    item_guid       VARCHAR(32)  NOT NULL,
    para_code       VARCHAR(64)  NOT NULL DEFAULT '',
    para_name       VARCHAR(256) NOT NULL DEFAULT '',
    para_unit       VARCHAR(64)  NOT NULL DEFAULT '',
    cmd_code        VARCHAR(64)  NOT NULL DEFAULT '',
    cmd_name        VARCHAR(256) NOT NULL DEFAULT '',
    algorithm_name  VARCHAR(128) NOT NULL DEFAULT '',
    values_json     JSONB        NOT NULL DEFAULT '{}',
    remark          TEXT         NOT NULL DEFAULT '',
    passed          BOOLEAN      NOT NULL,
    message         TEXT         NOT NULL DEFAULT '',
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_daily_report_run_item_run ON daily_report_run_item(run_id);

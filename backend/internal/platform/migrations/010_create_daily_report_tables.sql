-- 010: 每日判读报告配置（配置实体 + 勾选项 + 定时任务 + 运行记录）
-- 创建时间: 2026-08-05

-- 1. 配置主体：命名配置绑定单颗卫星（创建后卫星不可改）
CREATE TABLE IF NOT EXISTS daily_report_config (
    id             BIGSERIAL PRIMARY KEY,
    name           VARCHAR(128) NOT NULL,
    style_code     VARCHAR(64)  NOT NULL,
    parent_guid    VARCHAR(32)  NOT NULL,
    satellite_name VARCHAR(128) NOT NULL DEFAULT '',
    remark         TEXT         NOT NULL DEFAULT '',
    created_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_daily_report_config_sat ON daily_report_config(style_code, parent_guid);

-- 2. 配置勾选项：存在即"参与校验"（未勾选的参数不参与判读校验）
CREATE TABLE IF NOT EXISTS daily_report_config_item (
    id         BIGSERIAL PRIMARY KEY,
    config_id  BIGINT      NOT NULL REFERENCES daily_report_config(id) ON DELETE CASCADE,
    item_guid  VARCHAR(32) NOT NULL,
    remark     TEXT        NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (config_id, item_guid)
);

-- 3. 定时任务：挂配置（1:1），随配置级联删除
CREATE TABLE IF NOT EXISTS daily_report_task (
    id           BIGSERIAL PRIMARY KEY,
    config_id    BIGINT      NOT NULL UNIQUE REFERENCES daily_report_config(id) ON DELETE CASCADE,
    cron_expr    VARCHAR(64) NOT NULL,
    enabled      BOOLEAN     NOT NULL DEFAULT TRUE,
    last_run_at  TIMESTAMPTZ,
    last_status  VARCHAR(16),
    last_message TEXT,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 4. 运行记录：任务每次触发（定时/手动）一条
CREATE TABLE IF NOT EXISTS daily_report_run (
    id            BIGSERIAL PRIMARY KEY,
    task_id       BIGINT      NOT NULL REFERENCES daily_report_task(id) ON DELETE CASCADE,
    config_id     BIGINT      NOT NULL,
    trigger_type  VARCHAR(16) NOT NULL,
    started_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    finished_at   TIMESTAMPTZ,
    status        VARCHAR(16) NOT NULL,
    total_rules   INT         NOT NULL DEFAULT 0,
    enabled_rules INT         NOT NULL DEFAULT 0,
    message       TEXT
);

CREATE INDEX IF NOT EXISTS idx_daily_report_run_task ON daily_report_run(task_id);

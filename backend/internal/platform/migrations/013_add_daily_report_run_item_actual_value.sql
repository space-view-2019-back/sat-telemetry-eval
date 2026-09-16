-- 013: 运行明细增加实测值字段
-- 创建时间: 2026-08-11

ALTER TABLE daily_report_run_item
    ADD COLUMN IF NOT EXISTS actual_value VARCHAR(128) NOT NULL DEFAULT '';

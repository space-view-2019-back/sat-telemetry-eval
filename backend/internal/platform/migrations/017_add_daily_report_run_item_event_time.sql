-- 017: 运行明细增加异常发生时刻（首个超限/异常遥测点时间）
-- 创建时间: 2026-08-20

ALTER TABLE daily_report_run_item
    ADD COLUMN IF NOT EXISTS event_time VARCHAR(64) NOT NULL DEFAULT '';

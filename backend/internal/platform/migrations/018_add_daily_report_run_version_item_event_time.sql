-- 018: 版本统计快照增加出现时刻（周期内每次遥测点）
-- 创建时间: 2026-08-24

ALTER TABLE daily_report_run_version_item
    ADD COLUMN IF NOT EXISTS event_time VARCHAR(64) NOT NULL DEFAULT '';

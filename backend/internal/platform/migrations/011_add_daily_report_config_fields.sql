-- 011: 每日判读报告配置补充字段（报告周期天数 + 负责人）
-- 创建时间: 2026-08-06
-- 存量行：period_days=7（近一周）、owner=''

ALTER TABLE daily_report_config ADD COLUMN IF NOT EXISTS period_days INT NOT NULL DEFAULT 7;
ALTER TABLE daily_report_config ADD COLUMN IF NOT EXISTS owner VARCHAR(64) NOT NULL DEFAULT '';

-- 016: 运行记录增加结论字段（报告详情页可编辑保存）
-- 创建时间: 2026-08-12

ALTER TABLE daily_report_run
    ADD COLUMN IF NOT EXISTS conclusion TEXT NOT NULL DEFAULT '';

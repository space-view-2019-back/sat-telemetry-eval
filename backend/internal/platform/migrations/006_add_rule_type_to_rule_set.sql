-- 规则集表增加 rule_type 和 target_object 列
-- 创建时间: 2026-06-16

ALTER TABLE rule_set ADD COLUMN IF NOT EXISTS rule_type VARCHAR(16) NOT NULL DEFAULT '';
ALTER TABLE rule_set ADD COLUMN IF NOT EXISTS target_object VARCHAR(64) NOT NULL DEFAULT '';

-- 添加索引
CREATE INDEX IF NOT EXISTS idx_rule_set_rule_type ON rule_set(rule_type);

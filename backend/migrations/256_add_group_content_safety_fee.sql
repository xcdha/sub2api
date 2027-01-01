-- 分组级内容安全拦截固定收费（本地风控拦截与上游安全拒审统一使用）
ALTER TABLE groups
    ADD COLUMN IF NOT EXISTS content_safety_fee_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS content_safety_fee NUMERIC(20, 8) NOT NULL DEFAULT 0;

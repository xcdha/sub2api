-- 鹈鹕自测扣费开关：true=固定金额，false=按实际 token 用量
ALTER TABLE pelican_settings ADD COLUMN IF NOT EXISTS self_test_fixed_price_enabled BOOLEAN NOT NULL DEFAULT TRUE;

-- 鹈鹕测智高级能力：随机题库、用户自费自测、API Key 只读作品
ALTER TABLE pelican_settings ADD COLUMN IF NOT EXISTS allow_api_access BOOLEAN NOT NULL DEFAULT TRUE;
ALTER TABLE pelican_settings ADD COLUMN IF NOT EXISTS self_test_price_usd NUMERIC(20,6) NOT NULL DEFAULT 0.05;
ALTER TABLE pelican_plans ADD COLUMN IF NOT EXISTS use_random_question BOOLEAN NOT NULL DEFAULT TRUE;
ALTER TABLE pelican_works ADD COLUMN IF NOT EXISTS source TEXT NOT NULL DEFAULT 'admin';
ALTER TABLE pelican_works ADD COLUMN IF NOT EXISTS user_id BIGINT;

CREATE TABLE IF NOT EXISTS pelican_questions (
    id BIGSERIAL PRIMARY KEY,
    prompt TEXT NOT NULL,
    criteria TEXT NOT NULL DEFAULT '',
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS pelican_self_tests (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    group_id BIGINT NOT NULL,
    group_name TEXT NOT NULL DEFAULT '',
    model TEXT NOT NULL DEFAULT '',
    reasoning_effort TEXT NOT NULL DEFAULT '',
    prompt TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'pending',
    work_id BIGINT,
    cost_usd NUMERIC(20,6) NOT NULL DEFAULT 0,
    error_message TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_pelican_self_tests_user ON pelican_self_tests (user_id, created_at DESC);

-- 鹈鹕测智 · 糖果测试（降智检测）
CREATE TABLE IF NOT EXISTS pelican_candy_configs (
    id BIGSERIAL PRIMARY KEY,
    group_id BIGINT NOT NULL,
    group_name TEXT NOT NULL DEFAULT '',
    model TEXT NOT NULL DEFAULT '',
    reasoning_effort TEXT NOT NULL DEFAULT '',
    question TEXT NOT NULL DEFAULT '只回答数字：21 加 0 等于多少？',
    expected_answer TEXT NOT NULL DEFAULT '21',
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    interval_minutes INTEGER NOT NULL DEFAULT 60,
    next_run_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_run_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_pelican_candy_due ON pelican_candy_configs (enabled, next_run_at);

CREATE TABLE IF NOT EXISTS pelican_candy_results (
    id BIGSERIAL PRIMARY KEY,
    config_id BIGINT REFERENCES pelican_candy_configs(id) ON DELETE CASCADE,
    group_id BIGINT NOT NULL DEFAULT 0,
    group_name TEXT NOT NULL DEFAULT '',
    model TEXT NOT NULL DEFAULT '',
    reasoning_effort TEXT NOT NULL DEFAULT '',
    question TEXT NOT NULL DEFAULT '',
    answer TEXT NOT NULL DEFAULT '',
    verdict TEXT NOT NULL DEFAULT 'unknown',
    error_message TEXT NOT NULL DEFAULT '',
    duration_ms INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_pelican_candy_results_created ON pelican_candy_results (created_at DESC);
CREATE INDEX IF NOT EXISTS idx_pelican_candy_results_group ON pelican_candy_results (group_id, model, created_at DESC);

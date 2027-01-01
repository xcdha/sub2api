-- 鹈鹕测智：分组定时测试、作品展示与全局设置
CREATE TABLE IF NOT EXISTS pelican_settings (
    id SMALLINT PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    showcase_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    max_items INTEGER NOT NULL DEFAULT 40,
    retention_days INTEGER NOT NULL DEFAULT 30,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
INSERT INTO pelican_settings (id) VALUES (1) ON CONFLICT (id) DO NOTHING;

CREATE TABLE IF NOT EXISTS pelican_plans (
    id BIGSERIAL PRIMARY KEY,
    group_id BIGINT NOT NULL,
    group_name TEXT NOT NULL DEFAULT '',
    model TEXT NOT NULL DEFAULT '',
    reasoning_effort TEXT NOT NULL DEFAULT '',
    prompt TEXT NOT NULL DEFAULT '',
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    interval_minutes INTEGER NOT NULL DEFAULT 360,
    samples INTEGER NOT NULL DEFAULT 1,
    next_run_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_run_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_pelican_plans_due ON pelican_plans (enabled, next_run_at);

CREATE TABLE IF NOT EXISTS pelican_works (
    id BIGSERIAL PRIMARY KEY,
    plan_id BIGINT REFERENCES pelican_plans(id) ON DELETE SET NULL,
    group_id BIGINT NOT NULL DEFAULT 0,
    group_name TEXT NOT NULL DEFAULT '',
    model TEXT NOT NULL DEFAULT '',
    reasoning_effort TEXT NOT NULL DEFAULT '',
    prompt TEXT NOT NULL DEFAULT '',
    content TEXT NOT NULL DEFAULT '',
    format TEXT NOT NULL DEFAULT 'svg',
    status TEXT NOT NULL DEFAULT 'success',
    duration_ms INTEGER NOT NULL DEFAULT 0,
    error_message TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_pelican_works_created ON pelican_works (created_at DESC);
CREATE INDEX IF NOT EXISTS idx_pelican_works_group ON pelican_works (group_id, created_at DESC);

-- Daily check-in: per-user sign-in records plus admin-configurable rewards.
CREATE TABLE IF NOT EXISTS user_checkins (
    id             BIGSERIAL PRIMARY KEY,
    user_id        BIGINT        NOT NULL,
    checkin_date   DATE          NOT NULL,
    streak_day     INT           NOT NULL DEFAULT 1,
    reward         NUMERIC(20,8) NOT NULL,
    balance_before NUMERIC(20,8),
    balance_after  NUMERIC(20,8),
    ip             TEXT,
    created_at     TIMESTAMPTZ   NOT NULL DEFAULT now(),
    CONSTRAINT user_checkins_uniq UNIQUE (user_id, checkin_date)
);
CREATE INDEX IF NOT EXISTS idx_user_checkins_user ON user_checkins(user_id, checkin_date DESC);
CREATE INDEX IF NOT EXISTS idx_user_checkins_date ON user_checkins(checkin_date);

INSERT INTO settings (key, value) VALUES
  ('CHECKIN_ENABLED', 'false'),
  ('CHECKIN_REWARDS', '[0.10,0.20,0.30,0.50,1.00]')
ON CONFLICT (key) DO NOTHING;

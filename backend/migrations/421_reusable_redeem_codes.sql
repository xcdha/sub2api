-- Reusable redeem codes with per-redemption snapshots.
-- max_uses = 0 means unlimited; existing codes keep one-time behavior by default.
ALTER TABLE redeem_codes
    ADD COLUMN IF NOT EXISTS max_uses INT NOT NULL DEFAULT 1,
    ADD COLUMN IF NOT EXISTS used_count INT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS source VARCHAR(40) NOT NULL DEFAULT 'legacy',
    ADD COLUMN IF NOT EXISTS created_by_user_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ;

UPDATE redeem_codes rc
SET used_count = GREATEST(rc.used_count, CASE WHEN rc.status = 'used' OR rc.used_by IS NOT NULL THEN 1 ELSE 0 END),
    source = CASE WHEN rc.source <> 'legacy' THEN rc.source ELSE CASE
        WHEN rc.type IN ('admin_balance', 'admin_concurrency') THEN 'admin_adjustment'
        WHEN EXISTS (SELECT 1 FROM payment_orders po WHERE po.recharge_code = rc.code) THEN 'payment'
        WHEN rc.type = 'invitation' THEN 'invitation'
        ELSE 'legacy'
    END END;

CREATE TABLE IF NOT EXISTS redeem_code_redemptions (
    id BIGSERIAL PRIMARY KEY,
    redeem_code_id BIGINT NOT NULL,
    code VARCHAR(32) NOT NULL DEFAULT '',
    notes TEXT NOT NULL DEFAULT '',
    code_created_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ,
    group_name VARCHAR(255) NOT NULL DEFAULT '',
    user_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
    user_email VARCHAR(255) NOT NULL DEFAULT '',
    redeemed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    released_at TIMESTAMPTZ,
    type VARCHAR(20) NOT NULL,
    value NUMERIC(20,8) NOT NULL,
    group_id BIGINT,
    validity_days INT NOT NULL DEFAULT 0,
    source VARCHAR(40) NOT NULL DEFAULT 'redeem'
);

ALTER TABLE redeem_code_redemptions
    ADD COLUMN IF NOT EXISTS code VARCHAR(32) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS notes TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS code_created_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS expires_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS group_name VARCHAR(255) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS released_at TIMESTAMPTZ;

-- Redemption rows are immutable history; they survive deletion of the code row.
ALTER TABLE redeem_code_redemptions
    DROP CONSTRAINT IF EXISTS redeem_code_redemptions_redeem_codes_redemptions,
    DROP CONSTRAINT IF EXISTS redeem_code_redemptions_redeem_code_id_fkey;

DROP INDEX IF EXISTS redeemcoderedemption_redeem_code_id_user_id;
CREATE UNIQUE INDEX redeemcoderedemption_redeem_code_id_user_id
    ON redeem_code_redemptions (redeem_code_id, user_id)
    WHERE released_at IS NULL AND user_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS redeemcoderedemption_user_id_redeemed_at_id
    ON redeem_code_redemptions (user_id, redeemed_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS redeemcoderedemption_redeem_code_id_redeemed_at_id
    ON redeem_code_redemptions (redeem_code_id, redeemed_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS redeemcoderedemption_code_redeemed_at_id
    ON redeem_code_redemptions (code, redeemed_at DESC, id DESC);

-- Backfill one known legacy use per old code and snapshot the fields needed for history.
INSERT INTO redeem_code_redemptions (
    redeem_code_id, code, notes, code_created_at, expires_at, group_name, user_id, user_email,
    redeemed_at, type, value, group_id, validity_days, source
)
SELECT rc.id,
       rc.code,
       COALESCE(rc.notes, ''),
       rc.created_at,
       rc.expires_at,
       COALESCE(g.name, ''),
       rc.used_by,
       COALESCE(u.email, ''),
       COALESCE(rc.used_at, rc.created_at),
       rc.type,
       rc.value,
       rc.group_id,
       rc.validity_days,
       rc.source
FROM redeem_codes rc
LEFT JOIN users u ON u.id = rc.used_by
LEFT JOIN groups g ON g.id = rc.group_id
WHERE (rc.used_by IS NOT NULL OR rc.status = 'used')
  AND NOT EXISTS (
      SELECT 1 FROM redeem_code_redemptions prior
      WHERE prior.redeem_code_id = rc.id
        AND prior.user_id IS NOT DISTINCT FROM rc.used_by
  )
ON CONFLICT DO NOTHING;

UPDATE redeem_code_redemptions r
SET code = rc.code,
    notes = COALESCE(rc.notes, ''),
    code_created_at = rc.created_at,
    expires_at = rc.expires_at,
    group_name = COALESCE(g.name, '')
FROM redeem_codes rc
LEFT JOIN groups g ON g.id = rc.group_id
WHERE r.redeem_code_id = rc.id
  AND (r.code = '' OR r.code_created_at IS NULL OR r.expires_at IS NULL);

-- A separate identity registry permanently reserves each code string and keeps
-- payment idempotency data after the redeem_codes row is physically removed.
CREATE TABLE IF NOT EXISTS redeem_code_identities (
    code VARCHAR(32) PRIMARY KEY,
    redeem_code_id BIGINT,
    type VARCHAR(20) NOT NULL,
    value NUMERIC(20,8) NOT NULL DEFAULT 0,
    status VARCHAR(20) NOT NULL DEFAULT 'unused',
    used_by BIGINT,
    used_count INT NOT NULL DEFAULT 0,
    source VARCHAR(40) NOT NULL DEFAULT 'legacy',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ,
    group_id BIGINT,
    validity_days INT NOT NULL DEFAULT 30,
    max_uses INT NOT NULL DEFAULT 1,
    notes TEXT NOT NULL DEFAULT '',
    deleted_at TIMESTAMPTZ
);

INSERT INTO redeem_code_identities (
    code, redeem_code_id, type, value, status, used_by, used_count,
    source, created_at, expires_at, group_id, validity_days, max_uses, notes
)
SELECT code, id, type, value, status, used_by, used_count,
       source, created_at, expires_at, group_id, validity_days, max_uses,
       COALESCE(notes, '')
FROM redeem_codes
ON CONFLICT (code) DO NOTHING;

-- Convert any pre-existing soft-deleted rows to physical deletion while keeping
-- the identity tombstone and every redemption snapshot.
UPDATE redeem_code_identities i
SET status = 'deleted', deleted_at = COALESCE(i.deleted_at, rc.deleted_at, NOW())
FROM redeem_codes rc
WHERE rc.id = i.redeem_code_id
  AND (rc.deleted_at IS NOT NULL OR rc.status = 'deleted');
DELETE FROM redeem_codes WHERE deleted_at IS NOT NULL OR status = 'deleted';
ALTER TABLE redeem_codes DROP COLUMN IF EXISTS deleted_at;

-- Preserve the reservation even when a pre-421 application binary is used for
-- rollback. Such a binary only knows redeem_codes and must not recreate a code
-- whose live row was physically deleted. The current application may explicitly
-- reactivate an unused payment tombstone before inserting its same-order retry.
CREATE OR REPLACE FUNCTION prevent_redeem_code_tombstone_reuse()
RETURNS trigger
LANGUAGE plpgsql
AS $redeem_code_tombstone_guard$
BEGIN
    IF EXISTS (
        SELECT 1 FROM redeem_code_identities
        WHERE code = NEW.code AND deleted_at IS NOT NULL
    ) THEN
        RAISE EXCEPTION 'redeem code text is permanently reserved'
            USING ERRCODE = '23505';
    END IF;
    RETURN NEW;
END;
$redeem_code_tombstone_guard$;

DROP TRIGGER IF EXISTS redeem_codes_tombstone_reuse_guard ON redeem_codes;
CREATE TRIGGER redeem_codes_tombstone_reuse_guard
BEFORE INSERT ON redeem_codes
FOR EACH ROW
EXECUTE FUNCTION prevent_redeem_code_tombstone_reuse();

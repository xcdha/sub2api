-- Move only the untouched initial ladder to the requested defaults.
-- Preserve any administrator-customized CHECKIN_REWARDS values.
UPDATE settings
SET value = '[10,20,30,40,50]', updated_at = now()
WHERE key = 'CHECKIN_REWARDS'
  AND value IN ('[0.10,0.20,0.30,0.50,1.00]', '[0.1,0.2,0.3,0.5,1]');

-- Ensure the singleton channel monitor V2 config row exists.
-- Some restored databases kept the schema but lost the seeded id=1 row,
-- which caused /api/v1/admin/channel-monitor-v2/* to return internal error.
INSERT INTO channel_monitor_v2_config (id) VALUES (1)
ON CONFLICT (id) DO NOTHING;

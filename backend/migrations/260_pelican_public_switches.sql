-- 鹈鹕测智用户侧开关同步到公开设置，供用户侧边栏显隐使用
INSERT INTO settings (key, value, updated_at)
SELECT 'pelican_enabled', CASE WHEN enabled THEN 'true' ELSE 'false' END, NOW()
FROM pelican_settings WHERE id = 1
ON CONFLICT (key) DO NOTHING;

INSERT INTO settings (key, value, updated_at)
SELECT 'pelican_sidebar_enabled', CASE WHEN enabled AND showcase_enabled THEN 'true' ELSE 'false' END, NOW()
FROM pelican_settings WHERE id = 1
ON CONFLICT (key) DO NOTHING;

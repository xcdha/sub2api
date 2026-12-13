-- Remove provider keys not registered in official main from saved quota maps.
-- The previous xcdha fork added Mistral/Qwen/Hunyuan/Doubao/MiMo platform IDs;
-- official main rejects them on whole-settings updates. This keeps every official
-- platform entry and all unrelated settings intact.
WITH quota_setting_keys(key) AS (
    VALUES
        ('default_platform_quotas'),
        ('auth_source_default_email_platform_quotas'),
        ('auth_source_default_linuxdo_platform_quotas'),
        ('auth_source_default_oidc_platform_quotas'),
        ('auth_source_default_wechat_platform_quotas'),
        ('auth_source_default_github_platform_quotas'),
        ('auth_source_default_google_platform_quotas'),
        ('auth_source_default_dingtalk_platform_quotas')
),
legacy_platforms(key) AS (
    VALUES ('mistral'), ('qwen'), ('hunyuan'), ('doubao'), ('mimo')
)
UPDATE settings AS s
SET value = (s.value::jsonb - ARRAY(SELECT key FROM legacy_platforms))::text,
    updated_at = now()
WHERE s.key IN (SELECT key FROM quota_setting_keys)
  AND jsonb_typeof(s.value::jsonb) = 'object'
  AND s.value::jsonb ?| ARRAY(SELECT key FROM legacy_platforms);

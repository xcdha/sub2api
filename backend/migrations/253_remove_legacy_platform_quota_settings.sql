-- Remove only the five provider IDs added by the previous xcdha fork from
-- global and signup-source quota settings. Registered official platform values,
-- check-in, appearance and unrelated settings remain unchanged.
-- settings.value is mixed text/JSON: select scoped rows before casting, and
-- skip malformed/non-object values without blocking application startup.
DO $$
DECLARE
    quota_setting RECORD;
    quota_value JSONB;
    cleaned_value JSONB;
    legacy_platforms TEXT[] := ARRAY['mistral', 'qwen', 'hunyuan', 'doubao', 'mimo'];
BEGIN
    FOR quota_setting IN
        SELECT key, value
        FROM settings
        WHERE key = ANY (ARRAY[
            'default_platform_quotas',
            'auth_source_default_email_platform_quotas',
            'auth_source_default_linuxdo_platform_quotas',
            'auth_source_default_oidc_platform_quotas',
            'auth_source_default_wechat_platform_quotas',
            'auth_source_default_github_platform_quotas',
            'auth_source_default_google_platform_quotas',
            'auth_source_default_dingtalk_platform_quotas'
        ])
        FOR UPDATE
    LOOP
        BEGIN
            quota_value := quota_setting.value::jsonb;
        EXCEPTION
            WHEN invalid_text_representation THEN
                CONTINUE;
        END;

        IF jsonb_typeof(quota_value) IS DISTINCT FROM 'object' THEN
            CONTINUE;
        END IF;

        cleaned_value := quota_value - legacy_platforms;
        IF cleaned_value IS DISTINCT FROM quota_value THEN
            UPDATE settings
            SET value = cleaned_value::text,
                updated_at = now()
            WHERE key = quota_setting.key;
        END IF;
    END LOOP;
END;
$$;

//go:build integration

package repository

import (
	"context"
	"encoding/json"
	"testing"

	dbmigrations "github.com/Wei-Shaw/sub2api/migrations"
	"github.com/stretchr/testify/require"
)

func TestMigration253RemovesOnlyLegacyPlatformQuotaKeys(t *testing.T) {
	ctx := context.Background()
	tx := testTx(t)

	quotaKeys := []string{
		"default_platform_quotas",
		"auth_source_default_email_platform_quotas",
		"auth_source_default_linuxdo_platform_quotas",
		"auth_source_default_oidc_platform_quotas",
		"auth_source_default_wechat_platform_quotas",
		"auth_source_default_github_platform_quotas",
		"auth_source_default_google_platform_quotas",
		"auth_source_default_dingtalk_platform_quotas",
	}
	for _, key := range quotaKeys {
		_, err := tx.ExecContext(ctx, `
INSERT INTO settings (key, value) VALUES ($1, $2)
ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value`, key,
			`{"anthropic":{"daily":10},"openai":{"weekly":20},"mistral":{"daily":1},"qwen":{"daily":2},"hunyuan":{"daily":3},"doubao":{"daily":4},"mimo":{"daily":5}}`)
		require.NoError(t, err)
	}
	// A malformed legacy value and ordinary text value exercise the mixed-value settings table.
	_, err := tx.ExecContext(ctx, `
INSERT INTO settings (key, value) VALUES ('auth_source_default_email_platform_quotas', 'not-json')
ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value`)
	require.NoError(t, err)
	_, err = tx.ExecContext(ctx, `
INSERT INTO settings (key, value) VALUES ('CHECKIN_REWARDS', '[10,20,30,40,50]')
ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value`)
	require.NoError(t, err)

	migrationSQL, err := dbmigrations.FS.ReadFile("253_remove_legacy_platform_quota_settings.sql")
	require.NoError(t, err)
	_, err = tx.ExecContext(ctx, string(migrationSQL))
	require.NoError(t, err)

	for _, key := range quotaKeys {
		var raw string
		require.NoError(t, tx.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = $1`, key).Scan(&raw))
		if key == "auth_source_default_email_platform_quotas" {
			require.Equal(t, "not-json", raw, "malformed legacy quota setting should be left untouched")
			continue
		}
		var got map[string]json.RawMessage
		require.NoError(t, json.Unmarshal([]byte(raw), &got), "quota map %s should stay valid JSON", key)
		require.JSONEq(t, `{"daily":10}`, string(got["anthropic"]))
		require.JSONEq(t, `{"weekly":20}`, string(got["openai"]))
		for _, legacy := range []string{"mistral", "qwen", "hunyuan", "doubao", "mimo"} {
			require.NotContains(t, got, legacy, "quota map %s retains old key %s", key, legacy)
		}
	}

	var untouched string
	require.NoError(t, tx.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = 'CHECKIN_REWARDS'`).Scan(&untouched))
	require.Equal(t, `[10,20,30,40,50]`, untouched)
}

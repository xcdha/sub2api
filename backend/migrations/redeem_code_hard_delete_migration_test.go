package migrations

import (
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReusableRedeemCodeMigrationKeepsHistoryAfterHardDelete(t *testing.T) {
	content, err := FS.ReadFile("421_reusable_redeem_codes.sql")
	require.NoError(t, err)
	sql := strings.Join(strings.Fields(string(content)), " ")

	require.Contains(t, sql, "DROP CONSTRAINT IF EXISTS redeem_code_redemptions_redeem_codes_redemptions")
	require.Contains(t, sql, "DROP CONSTRAINT IF EXISTS redeem_code_redemptions_redeem_code_id_fkey")
	require.Contains(t, sql, "DELETE FROM redeem_codes WHERE deleted_at IS NOT NULL")
	require.Contains(t, sql, "ALTER TABLE redeem_codes DROP COLUMN IF EXISTS deleted_at")
	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS redeem_code_identities")
	require.Contains(t, sql, "code VARCHAR(32) PRIMARY KEY")
	require.Contains(t, sql, "CREATE TRIGGER redeem_codes_tombstone_reuse_guard")
	require.Contains(t, sql, "prevent_redeem_code_tombstone_reuse()")
	require.Contains(t, sql, "redeem code text is permanently reserved")
	require.NotContains(t, sql, "redeem_code_id BIGINT UNIQUE")

	ledgerFK := regexp.MustCompile(`(?i)redeem_code_id\s+BIGINT\s+NOT NULL\s+REFERENCES\s+redeem_codes`)
	require.Nil(t, ledgerFK.Find(content), "the history ledger must not depend on the live redeem-code row")
}

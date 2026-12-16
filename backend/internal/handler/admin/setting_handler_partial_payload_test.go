//go:build unit

package admin

import (
	"net/http"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/stretchr/testify/require"
)

// Saving settings is a whole-document PUT. A client that sends only the field it
// cares about must not reset everything else: a payload as small as
// `{"risk_control_enabled":true}` used to clear site_name, after which
// getStringOrDefault rendered the empty value as the built-in default and the
// login page silently changed name.

func TestUpdateSettingsPartialPayloadKeepsUnsentKeys(t *testing.T) {
	h, repo := newStepUpSwitchTestHandler(t, map[string]string{
		service.SettingKeySiteName:         "Example Gateway",
		service.SettingKeySiteSubtitle:     "Example Gateway Platform",
		service.SettingKeySMTPHost:         "smtp.example.com",
		service.SettingKeySMTPFrom:         "noreply@example.com",
		service.SettingKeyTurnstileEnabled: "true",
	})

	rec := doUpdateSettings(t, h, map[string]any{"risk_control_enabled": true}, nil)
	require.Equal(t, http.StatusOK, rec.Code)

	require.Equal(t, "true", repo.values[service.SettingKeyRiskControlEnabled],
		"the field the caller actually sent must be written")

	require.Equal(t, "Example Gateway", repo.values[service.SettingKeySiteName])
	require.Equal(t, "Example Gateway Platform", repo.values[service.SettingKeySiteSubtitle])
	require.Equal(t, "smtp.example.com", repo.values[service.SettingKeySMTPHost])
	require.Equal(t, "noreply@example.com", repo.values[service.SettingKeySMTPFrom])
	require.Equal(t, "true", repo.values[service.SettingKeyTurnstileEnabled])
}

// A full payload keeps whole-document semantics: fields explicitly set to their
// zero value are still cleared.
func TestUpdateSettingsFullPayloadStillClearsSentEmptyFields(t *testing.T) {
	h, repo := newStepUpSwitchTestHandler(t, map[string]string{
		service.SettingKeySiteName: "Example Gateway",
	})

	rec := doUpdateSettings(t, h, map[string]any{"site_name": ""}, nil)
	require.Equal(t, http.StatusOK, rec.Code)

	require.Equal(t, "", repo.values[service.SettingKeySiteName],
		"an explicitly sent empty value is a deliberate clear, not an omission")
}

// smtp_from_email is the one request field whose JSON name differs from its
// setting key; the alias keeps it from being treated as always-omitted.
func TestUpdateSettingsSMTPFromAliasIsWritable(t *testing.T) {
	h, repo := newStepUpSwitchTestHandler(t, map[string]string{
		service.SettingKeySMTPFrom: "old@example.com",
	})

	rec := doUpdateSettings(t, h, map[string]any{"smtp_from_email": "new@example.com"}, nil)
	require.Equal(t, http.StatusOK, rec.Code)

	require.Equal(t, "new@example.com", repo.values[service.SettingKeySMTPFrom])
}

func TestUpdateSettingsGrokDefaultBaseURLModeIsWritable(t *testing.T) {
	h, repo := newStepUpSwitchTestHandler(t, map[string]string{
		service.SettingKeyGrokDefaultBaseURLMode: service.GrokDefaultBaseURLModeCLI,
	})

	rec := doUpdateSettings(t, h, map[string]any{
		"grok_default_base_url_mode": service.GrokDefaultBaseURLModeEUWest1,
	}, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, service.GrokDefaultBaseURLModeEUWest1, repo.values[service.SettingKeyGrokDefaultBaseURLMode])
}

func TestUpdateSettingsRejectsTwoCaptchaProviders(t *testing.T) {
	h, _ := newStepUpSwitchTestHandler(t, map[string]string{
		service.SettingKeyTurnstileEnabled:   "true",
		service.SettingKeyTurnstileSiteKey:   "site-key",
		service.SettingKeyTurnstileSecretKey: "turnstile-secret",
	})

	rec := doUpdateSettings(t, h, map[string]any{
		"turnstile_enabled":                true,
		"turnstile_site_key":               "site-key",
		"turnstile_secret_key":             "turnstile-secret",
		"tencent_captcha_enabled":          true,
		"tencent_captcha_app_id":           "123456789",
		"tencent_captcha_app_secret_key":   "app-secret",
		"tencent_captcha_cloud_secret_id":  "cloud-secret-id",
		"tencent_captcha_cloud_secret_key": "cloud-secret-key",
	}, nil)

	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Contains(t, rec.Body.String(), "cannot be enabled at the same time")
}

func TestUpdateSettingsRequiresFourTencentCaptchaCredentialsWhenEnabled(t *testing.T) {
	h, _ := newStepUpSwitchTestHandler(t, map[string]string{})

	rec := doUpdateSettings(t, h, map[string]any{
		"tencent_captcha_enabled": true,
		"tencent_captcha_app_id":  "123456789",
	}, nil)

	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Contains(t, rec.Body.String(), "AppSecretKey")
}

func TestUpdateSettingsRetainsStoredTencentCaptchaCredentialsWhenInputsEmpty(t *testing.T) {
	h, repo := newStepUpSwitchTestHandler(t, map[string]string{
		service.SettingKeyTencentCaptchaAppSecretKey:   "stored-app-secret",
		service.SettingKeyTencentCaptchaCloudSecretID:  "stored-cloud-secret-id",
		service.SettingKeyTencentCaptchaCloudSecretKey: "stored-cloud-secret-key",
	})

	rec := doUpdateSettings(t, h, map[string]any{
		"tencent_captcha_enabled":          true,
		"tencent_captcha_app_id":           "123456789",
		"tencent_captcha_app_secret_key":   "",
		"tencent_captcha_cloud_secret_id":  "",
		"tencent_captcha_cloud_secret_key": "",
	}, nil)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "stored-app-secret", repo.values[service.SettingKeyTencentCaptchaAppSecretKey])
	require.Equal(t, "stored-cloud-secret-id", repo.values[service.SettingKeyTencentCaptchaCloudSecretID])
	require.Equal(t, "stored-cloud-secret-key", repo.values[service.SettingKeyTencentCaptchaCloudSecretKey])
}

// 天御站点决定前端加载哪个 SDK 与服务端打哪个接入点，两端必须一致。
// 部分载荷把它重置回中国站，会让已配国际站的部署在下一次任意保存后整体失效。
func TestUpdateSettingsPartialPayloadKeepsTencentCaptchaRegion(t *testing.T) {
	h, repo := newStepUpSwitchTestHandler(t, map[string]string{
		service.SettingKeyTencentCaptchaRegion: service.TencentCaptchaRegionINTL,
	})

	rec := doUpdateSettings(t, h, map[string]any{"risk_control_enabled": true}, nil)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, service.TencentCaptchaRegionINTL,
		repo.values[service.SettingKeyTencentCaptchaRegion])
}

func TestUpdateSettingsNormalizesUnknownTencentCaptchaRegion(t *testing.T) {
	h, repo := newStepUpSwitchTestHandler(t, map[string]string{
		service.SettingKeyTencentCaptchaRegion: service.TencentCaptchaRegionINTL,
	})

	rec := doUpdateSettings(t, h, map[string]any{"tencent_captcha_region": "sgp"}, nil)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, service.TencentCaptchaRegionCN,
		repo.values[service.SettingKeyTencentCaptchaRegion],
		"未知站点必须落回中国站，不能写入无法识别的值")
}

func TestUpdateSettingsWritesTencentCaptchaRegionWhenSent(t *testing.T) {
	h, repo := newStepUpSwitchTestHandler(t, map[string]string{})

	rec := doUpdateSettings(t, h, map[string]any{"tencent_captcha_region": "intl"}, nil)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, service.TencentCaptchaRegionINTL,
		repo.values[service.SettingKeyTencentCaptchaRegion])
}

func TestUpdateSettingsValidatesTencentCaptchaAppIDWhenEnabledFlagIsOmitted(t *testing.T) {
	h, _ := newStepUpSwitchTestHandler(t, map[string]string{
		service.SettingKeyTencentCaptchaEnabled:        "true",
		service.SettingKeyTencentCaptchaAppID:          "123456789",
		service.SettingKeyTencentCaptchaAppSecretKey:   "stored-app-secret",
		service.SettingKeyTencentCaptchaCloudSecretID:  "stored-cloud-secret-id",
		service.SettingKeyTencentCaptchaCloudSecretKey: "stored-cloud-secret-key",
	})

	rec := doUpdateSettings(t, h, map[string]any{
		"tencent_captcha_app_id": "not-a-number",
	}, nil)

	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Contains(t, rec.Body.String(), "positive integer")
}

func TestUpdateSettingsMyOrdersEnabled(t *testing.T) {
	h, repo := newStepUpSwitchTestHandler(t, map[string]string{
		service.SettingPaymentEnabled:            "true",
		service.SettingKeyPurchasesEnabled:       "false",
		service.SettingKeySubscriptionEnabled:    "true",
		service.SettingBalancePayDisabled:        "true",
		service.SettingKeyMySubscriptionsVisible: "false",
	})
	for _, tc := range []struct {
		payload map[string]any
		want    string
	}{
		{map[string]any{"site_name": "Shop"}, "false"},
		{map[string]any{"my_orders_enabled": true}, "true"},
		{map[string]any{"site_name": "Updated"}, "true"},
		{map[string]any{"my_orders_enabled": false}, "false"},
	} {
		rec := doUpdateSettings(t, h, tc.payload, nil)
		require.Equal(t, http.StatusOK, rec.Code)
		require.Contains(t, rec.Body.String(), `"my_orders_enabled":`+tc.want)
		require.Equal(t, tc.want, repo.values[service.SettingKeyMyOrdersEnabled])
		require.Equal(t, "true", repo.values[service.SettingPaymentEnabled])
		require.Equal(t, "false", repo.values[service.SettingKeyPurchasesEnabled])
		require.Equal(t, "true", repo.values[service.SettingKeySubscriptionEnabled])
		require.Equal(t, "true", repo.values[service.SettingBalancePayDisabled])
		require.Equal(t, "false", repo.values[service.SettingKeyMySubscriptionsVisible])
	}
}

func TestDiffSettingsMyOrdersEnabled(t *testing.T) {
	changed := diffSettings(&service.SystemSettings{}, &service.SystemSettings{MyOrdersEnabled: true}, nil, nil, UpdateSettingsRequest{})
	require.Equal(t, []string{service.SettingKeyMyOrdersEnabled}, changed)
}

func TestUpdateSettingsMySubscriptionsVisible(t *testing.T) {
	h, repo := newStepUpSwitchTestHandler(t, map[string]string{
		service.SettingPaymentEnabled:         "true",
		service.SettingKeySubscriptionEnabled: "false",
		service.SettingKeyPurchasesEnabled:    "false",
		service.SettingBalancePayDisabled:     "false",
	})
	for _, tc := range []struct {
		payload   map[string]any
		visible   string
		purchases string
	}{
		{map[string]any{"site_name": "Shop"}, "true", "false"},
		{map[string]any{"my_subscriptions_visible": false}, "false", "false"},
		{map[string]any{"purchases_enabled": true}, "false", "true"},
		{map[string]any{"my_subscriptions_visible": true}, "true", "true"},
		{map[string]any{"purchases_enabled": false}, "true", "false"},
	} {
		rec := doUpdateSettings(t, h, tc.payload, nil)
		require.Equal(t, http.StatusOK, rec.Code)
		require.Contains(t, rec.Body.String(), `"my_subscriptions_visible":`+tc.visible)
		require.Equal(t, tc.visible, repo.values[service.SettingKeyMySubscriptionsVisible])
		require.Equal(t, tc.purchases, repo.values[service.SettingKeyPurchasesEnabled])
		require.Equal(t, "true", repo.values[service.SettingPaymentEnabled])
		require.Equal(t, "false", repo.values[service.SettingKeySubscriptionEnabled])
		require.Equal(t, "false", repo.values[service.SettingBalancePayDisabled])
	}
}

func TestDiffSettingsMySubscriptionsVisible(t *testing.T) {
	before := &service.SystemSettings{MySubscriptionsVisible: true}
	after := &service.SystemSettings{MySubscriptionsVisible: false}
	changed := diffSettings(before, after, nil, nil, UpdateSettingsRequest{})
	require.Equal(t, []string{service.SettingKeyMySubscriptionsVisible}, changed)
}

func TestUpdateSettingsPurchasesIndependentlyOfPaymentAndBillingMode(t *testing.T) {
	h, repo := newStepUpSwitchTestHandler(t, map[string]string{
		service.SettingPaymentEnabled:         "true",
		service.SettingKeySubscriptionEnabled: "true",
		service.SettingBalancePayDisabled:     "true",
	})
	for _, tc := range []struct {
		payload map[string]any
		want    string
	}{
		{map[string]any{"site_name": "Shop"}, "true"},
		{map[string]any{"purchases_enabled": false}, "false"},
		{map[string]any{"site_name": "Shop 2"}, "false"},
		{map[string]any{"purchases_enabled": true}, "true"},
	} {
		rec := doUpdateSettings(t, h, tc.payload, nil)
		require.Equal(t, http.StatusOK, rec.Code)
		require.Contains(t, rec.Body.String(), `"purchases_enabled":`+tc.want)
		require.Equal(t, tc.want, repo.values[service.SettingKeyPurchasesEnabled])
		require.Equal(t, "true", repo.values[service.SettingPaymentEnabled])
		require.Equal(t, "true", repo.values[service.SettingKeySubscriptionEnabled])
		require.Equal(t, "true", repo.values[service.SettingBalancePayDisabled])
	}
}

// subscription_enabled is an opt-out switch: an explicit false is written as-is,
// and a later payload that omits the field keeps the stored value.
func TestUpdateSettingsSubscriptionEnabledIsWritableAndKeptWhenOmitted(t *testing.T) {
	h, repo := newStepUpSwitchTestHandler(t, map[string]string{
		service.SettingKeySubscriptionEnabled: "true",
	})

	rec := doUpdateSettings(t, h, map[string]any{"subscription_enabled": false}, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "false", repo.values[service.SettingKeySubscriptionEnabled])

	rec = doUpdateSettings(t, h, map[string]any{"site_name": "Example Gateway"}, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "false", repo.values[service.SettingKeySubscriptionEnabled],
		"a payload without subscription_enabled must not flip the stored value back to true")
}

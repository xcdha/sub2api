package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRedeemCodeExpiry(t *testing.T) {
	now := time.Now().UTC()
	past := now.Add(-time.Hour)
	future := now.Add(time.Hour)

	tests := []struct {
		name        string
		code        RedeemCode
		wantExpired bool
		wantCanUse  bool
	}{
		{
			name:        "unused without expiry can be used",
			code:        RedeemCode{Status: StatusUnused},
			wantExpired: false,
			wantCanUse:  true,
		},
		{
			name:        "unused before expiry can be used",
			code:        RedeemCode{Status: StatusUnused, ExpiresAt: &future},
			wantExpired: false,
			wantCanUse:  true,
		},
		{
			name:        "unused after expiry cannot be used",
			code:        RedeemCode{Status: StatusUnused, ExpiresAt: &past},
			wantExpired: true,
			wantCanUse:  false,
		},
		{
			name:        "explicit expired status is expired",
			code:        RedeemCode{Status: StatusExpired},
			wantExpired: true,
			wantCanUse:  false,
		},
		{
			name:        "used code remains used even after expiry time",
			code:        RedeemCode{Status: StatusUsed, MaxUses: 1, UsedCount: 1, ExpiresAt: &past},
			wantExpired: false,
			wantCanUse:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.wantExpired, tt.code.IsExpiredAt(now))
			require.Equal(t, tt.wantCanUse, tt.code.CanUse())
		})
	}
}

func TestRedeemCodeReusableUseCaps(t *testing.T) {
	cases := []struct {
		name string
		code RedeemCode
		want bool
	}{
		{name: "legacy unused defaults to one", code: RedeemCode{Status: StatusUnused, MaxUses: 1}, want: true},
		{name: "legacy used at limit", code: RedeemCode{Status: StatusUsed, MaxUses: 1, UsedCount: 1}},
		{name: "reusable partially used", code: RedeemCode{Status: StatusActive, MaxUses: 3, UsedCount: 2}, want: true},
		{name: "reusable unlimited after use", code: RedeemCode{Status: StatusUsed, MaxUses: 0, UsedCount: 7}, want: true},
		{name: "reusable at limit", code: RedeemCode{Status: StatusUsed, MaxUses: 3, UsedCount: 3}},
		{name: "disabled reusable", code: RedeemCode{Status: StatusDisabled, MaxUses: 0, UsedCount: 1}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { require.Equal(t, tc.want, tc.code.CanUse()) })
	}
}

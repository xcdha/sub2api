package service

import (
	"crypto/rand"
	"encoding/hex"
	"time"
)

type RedeemCode struct {
	ID        int64
	Code      string
	Type      string
	Value     float64
	Status    string
	UsedBy    *int64
	UsedAt    *time.Time
	Notes     string
	CreatedAt time.Time
	ExpiresAt *time.Time

	GroupID         *int64
	ValidityDays    int
	MaxUses         int
	UsedCount       int
	Source          string
	CreatedByUserID *int64
	RedemptionID    int64
	UserEmail       string

	User  *User
	Group *Group
}

func (r *RedeemCode) IsUsed() bool {
	return r.Status == StatusUsed
}

func (r *RedeemCode) IsDeleted() bool {
	return r != nil && r.Status == StatusDeleted
}

func (r *RedeemCode) IsExpired() bool {
	return r.IsExpiredAt(time.Now())
}

func (r *RedeemCode) IsExpiredAt(now time.Time) bool {
	if r == nil {
		return false
	}
	if r.Status == StatusExpired {
		return true
	}
	return (r.Status == StatusUnused || r.Status == StatusActive || (r.Status == StatusUsed && r.MaxUses == 0)) &&
		r.ExpiresAt != nil && !r.ExpiresAt.After(now)
}

func (r *RedeemCode) CanUse() bool {
	if r == nil || r.IsDeleted() || r.IsExpired() || r.Status == StatusDisabled || r.Status == StatusExpired {
		return false
	}
	if r.MaxUses > 0 && r.UsedCount >= r.MaxUses {
		return false
	}
	return r.Status == StatusUnused || r.Status == StatusActive || (r.Status == StatusUsed && r.MaxUses == 0 && r.UsedCount > 0)
}

func GenerateRedeemCode() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

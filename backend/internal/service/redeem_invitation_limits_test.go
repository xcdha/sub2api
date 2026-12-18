//go:build unit

package service

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

type invitationLimitRepo struct {
	redeemRepoStub
	created []RedeemCode
	updated RedeemCodeUpdateFields
}

func (r *invitationLimitRepo) Create(_ context.Context, code *RedeemCode) error {
	code.ID = int64(len(r.created) + 1)
	r.created = append(r.created, *code)
	return nil
}

func (r *invitationLimitRepo) CreateBatch(_ context.Context, codes []RedeemCode) error {
	r.created = append(r.created, codes...)
	return nil
}

func (r *invitationLimitRepo) UpdateFields(_ context.Context, _ int64, fields RedeemCodeUpdateFields) error {
	r.updated = fields
	return nil
}

func TestInvitationGenerationPreservesConfiguredUseLimit(t *testing.T) {
	for _, limit := range []int{1, 10, 0} {
		t.Run(fmt.Sprintf("max_%d", limit), func(t *testing.T) {
			ctx := context.Background()
			repo := &invitationLimitRepo{}
			svc := &RedeemService{redeemRepo: repo}
			codes, err := svc.GenerateCodes(ctx, GenerateCodesRequest{Count: 2, Type: RedeemTypeInvitation, MaxUses: &limit})
			require.NoError(t, err)
			require.Len(t, codes, 2)
			for _, code := range repo.created {
				require.Equal(t, limit, code.MaxUses)
				require.Zero(t, code.Value)
				require.Equal(t, "admin_generated", code.Source)
			}

			repo.created = nil
			admin := &adminServiceImpl{redeemCodeRepo: repo}
			codes, err = admin.GenerateRedeemCodes(ctx, &GenerateRedeemCodesInput{Count: 2, Type: RedeemTypeInvitation, MaxUses: &limit})
			require.NoError(t, err)
			require.Len(t, codes, 2)
			for _, code := range repo.created {
				require.Equal(t, limit, code.MaxUses)
				require.Zero(t, code.Value)
				require.Nil(t, code.GroupID)
			}

			code := &RedeemCode{Code: "INVITATION-CUSTOM", Type: RedeemTypeInvitation, Source: "admin_generated", MaxUses: limit, Value: 15}
			require.NoError(t, svc.CreateCode(ctx, code))
			require.Equal(t, limit, code.MaxUses)
			require.Zero(t, code.Value)
		})
	}
}

func TestInvitationUseLimitDefaultsAndNegativeValidation(t *testing.T) {
	ctx := context.Background()
	repo := &invitationLimitRepo{}
	svc := &RedeemService{redeemRepo: repo}
	codes, err := svc.GenerateCodes(ctx, GenerateCodesRequest{Count: 1, Type: RedeemTypeInvitation})
	require.NoError(t, err)
	require.Equal(t, 1, codes[0].MaxUses)

	negative := -1
	_, err = svc.GenerateCodes(ctx, GenerateCodesRequest{Count: 1, Type: RedeemTypeInvitation, MaxUses: &negative})
	require.Error(t, err)
	admin := &adminServiceImpl{redeemCodeRepo: repo}
	_, err = admin.GenerateRedeemCodes(ctx, &GenerateRedeemCodesInput{Count: 1, Type: RedeemTypeInvitation, MaxUses: &negative})
	require.Error(t, err)
	require.Error(t, svc.CreateCode(ctx, &RedeemCode{Code: "INVALID", Type: RedeemTypeInvitation, MaxUses: negative}))
}

func TestInvitationEditsPreserveUseLimitInsteadOfForcingOne(t *testing.T) {
	for _, limit := range []int{10, 0} {
		t.Run(fmt.Sprintf("max_%d", limit), func(t *testing.T) {
			repo := &invitationLimitRepo{}
			svc := &RedeemService{redeemRepo: repo}
			codeType := RedeemTypeInvitation
			fields := RedeemCodeUpdateFields{Type: &codeType, MaxUses: &limit}
			require.NoError(t, svc.UpdateFields(context.Background(), 1, fields))
			require.NotNil(t, repo.updated.MaxUses)
			require.Equal(t, limit, *repo.updated.MaxUses)
			require.NotNil(t, repo.updated.Value)
			require.Zero(t, *repo.updated.Value)

			_, err := svc.BatchUpdate(context.Background(), &RedeemCodeBatchUpdateInput{IDs: []int64{1, 2}, Fields: fields})
			require.NoError(t, err)
			require.NotNil(t, repo.batchUpdateFields.MaxUses)
			require.Equal(t, limit, *repo.batchUpdateFields.MaxUses)
		})
	}
}

func TestInvitationTypeOnlyEditDoesNotResetExistingUseLimit(t *testing.T) {
	repo := &invitationLimitRepo{}
	svc := &RedeemService{redeemRepo: repo}
	codeType := RedeemTypeInvitation
	fields := RedeemCodeUpdateFields{Type: &codeType}
	require.NoError(t, svc.UpdateFields(context.Background(), 1, fields))
	require.Nil(t, repo.updated.MaxUses)
	_, err := svc.BatchUpdate(context.Background(), &RedeemCodeBatchUpdateInput{IDs: []int64{1}, Fields: fields})
	require.NoError(t, err)
	require.Nil(t, repo.batchUpdateFields.MaxUses)
}

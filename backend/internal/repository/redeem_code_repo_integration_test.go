//go:build integration

package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/suite"
)

type RedeemCodeRepoSuite struct {
	suite.Suite
	ctx    context.Context
	client *dbent.Client
	repo   *redeemCodeRepository
}

func (s *RedeemCodeRepoSuite) SetupTest() {
	tx := testEntTx(s.T())
	s.ctx = dbent.NewTxContext(context.Background(), tx)
	s.client = tx.Client()
	s.repo = NewRedeemCodeRepository(s.client).(*redeemCodeRepository)
}

func TestRedeemCodeRepoSuite(t *testing.T) {
	suite.Run(t, new(RedeemCodeRepoSuite))
}

func (s *RedeemCodeRepoSuite) createUser(email string) *dbent.User {
	u, err := s.client.User.Create().
		SetEmail(email).
		SetPasswordHash("test-password-hash").
		Save(s.ctx)
	s.Require().NoError(err, "create user")
	return u
}

func (s *RedeemCodeRepoSuite) createGroup(name string) *dbent.Group {
	g, err := s.client.Group.Create().
		SetName(name).
		Save(s.ctx)
	s.Require().NoError(err, "create group")
	return g
}

// --- Create / CreateBatch / GetByID / GetByCode ---

func (s *RedeemCodeRepoSuite) TestCreate() {
	expiresAt := time.Now().UTC().Add(2 * time.Hour)
	code := &service.RedeemCode{
		Code:      "TEST-CREATE",
		Type:      service.RedeemTypeBalance,
		Value:     100,
		Status:    service.StatusUnused,
		ExpiresAt: &expiresAt,
	}

	err := s.repo.Create(s.ctx, code)
	s.Require().NoError(err, "Create")
	s.Require().NotZero(code.ID, "expected ID to be set")

	got, err := s.repo.GetByID(s.ctx, code.ID)
	s.Require().NoError(err, "GetByID")
	s.Require().Equal("TEST-CREATE", got.Code)
	s.Require().NotNil(got.ExpiresAt)
	s.Require().WithinDuration(expiresAt, *got.ExpiresAt, time.Second)
}

func (s *RedeemCodeRepoSuite) TestCreateBatch() {
	codes := []service.RedeemCode{
		{Code: "BATCH-1", Type: service.RedeemTypeBalance, Value: 10, Status: service.StatusUnused},
		{Code: "BATCH-2", Type: service.RedeemTypeBalance, Value: 20, Status: service.StatusUnused},
	}

	err := s.repo.CreateBatch(s.ctx, codes)
	s.Require().NoError(err, "CreateBatch")

	got1, err := s.repo.GetByCode(s.ctx, "BATCH-1")
	s.Require().NoError(err)
	s.Require().Equal(float64(10), got1.Value)

	got2, err := s.repo.GetByCode(s.ctx, "BATCH-2")
	s.Require().NoError(err)
	s.Require().Equal(float64(20), got2.Value)
}

func (s *RedeemCodeRepoSuite) TestGetByID_NotFound() {
	_, err := s.repo.GetByID(s.ctx, 999999)
	s.Require().Error(err, "expected error for non-existent ID")
	s.Require().ErrorIs(err, service.ErrRedeemCodeNotFound)
}

func (s *RedeemCodeRepoSuite) TestGetByCode() {
	_, err := s.client.RedeemCode.Create().
		SetCode("GET-BY-CODE").
		SetType(service.RedeemTypeBalance).
		SetStatus(service.StatusUnused).
		SetValue(0).
		SetNotes("").
		SetValidityDays(30).
		Save(s.ctx)
	s.Require().NoError(err, "seed redeem code")

	got, err := s.repo.GetByCode(s.ctx, "GET-BY-CODE")
	s.Require().NoError(err, "GetByCode")
	s.Require().Equal("GET-BY-CODE", got.Code)
}

func (s *RedeemCodeRepoSuite) TestGetByCode_NotFound() {
	_, err := s.repo.GetByCode(s.ctx, "NON-EXISTENT")
	s.Require().Error(err, "expected error for non-existent code")
	s.Require().ErrorIs(err, service.ErrRedeemCodeNotFound)
}

// --- Delete ---

func (s *RedeemCodeRepoSuite) TestDelete() {
	created, err := s.client.RedeemCode.Create().
		SetCode("TO-DELETE").
		SetType(service.RedeemTypeBalance).
		SetStatus(service.StatusUnused).
		SetValue(0).
		SetNotes("").
		SetValidityDays(30).
		Save(s.ctx)
	s.Require().NoError(err)

	err = s.repo.Delete(s.ctx, created.ID)
	s.Require().NoError(err, "Delete")

	_, err = s.repo.GetByID(s.ctx, created.ID)
	s.Require().Error(err, "expected error after delete")
	s.Require().ErrorIs(err, service.ErrRedeemCodeNotFound)
}

// --- List / ListWithFilters ---

func (s *RedeemCodeRepoSuite) TestList() {
	s.Require().NoError(s.repo.Create(s.ctx, &service.RedeemCode{Code: "LIST-1", Type: service.RedeemTypeBalance, Value: 0, Status: service.StatusUnused}))
	s.Require().NoError(s.repo.Create(s.ctx, &service.RedeemCode{Code: "LIST-2", Type: service.RedeemTypeBalance, Value: 0, Status: service.StatusUnused}))

	codes, page, err := s.repo.List(s.ctx, pagination.PaginationParams{Page: 1, PageSize: 10})
	s.Require().NoError(err, "List")
	s.Require().Len(codes, 2)
	s.Require().Equal(int64(2), page.Total)
}

func (s *RedeemCodeRepoSuite) TestListWithFilters_Type() {
	s.Require().NoError(s.repo.Create(s.ctx, &service.RedeemCode{Code: "TYPE-BAL", Type: service.RedeemTypeBalance, Value: 0, Status: service.StatusUnused}))
	s.Require().NoError(s.repo.Create(s.ctx, &service.RedeemCode{Code: "TYPE-SUB", Type: service.RedeemTypeSubscription, Value: 0, Status: service.StatusUnused}))

	codes, _, err := s.repo.ListWithFilters(s.ctx, pagination.PaginationParams{Page: 1, PageSize: 10}, service.RedeemTypeSubscription, "", "")
	s.Require().NoError(err)
	s.Require().Len(codes, 1)
	s.Require().Equal(service.RedeemTypeSubscription, codes[0].Type)
}

func (s *RedeemCodeRepoSuite) TestListWithFilters_Status() {
	s.Require().NoError(s.repo.Create(s.ctx, &service.RedeemCode{Code: "STAT-UNUSED", Type: service.RedeemTypeBalance, Value: 0, Status: service.StatusUnused}))
	s.Require().NoError(s.repo.Create(s.ctx, &service.RedeemCode{Code: "STAT-USED", Type: service.RedeemTypeBalance, Value: 0, Status: service.StatusUsed}))

	codes, _, err := s.repo.ListWithFilters(s.ctx, pagination.PaginationParams{Page: 1, PageSize: 10}, "", service.StatusUsed, "")
	s.Require().NoError(err)
	s.Require().Len(codes, 1)
	s.Require().Equal(service.StatusUsed, codes[0].Status)
}

func (s *RedeemCodeRepoSuite) TestListWithFilters_StatusExpiredByExpiresAt() {
	past := time.Now().UTC().Add(-time.Hour)
	future := time.Now().UTC().Add(time.Hour)
	s.Require().NoError(s.repo.Create(s.ctx, &service.RedeemCode{Code: "STAT-EXPIRED-BY-TIME", Type: service.RedeemTypeBalance, Value: 0, Status: service.StatusUnused, ExpiresAt: &past}))
	s.Require().NoError(s.repo.Create(s.ctx, &service.RedeemCode{Code: "STAT-UNUSED-FUTURE", Type: service.RedeemTypeBalance, Value: 0, Status: service.StatusUnused, ExpiresAt: &future}))

	expired, _, err := s.repo.ListWithFilters(s.ctx, pagination.PaginationParams{Page: 1, PageSize: 10}, "", service.StatusExpired, "")
	s.Require().NoError(err)
	s.Require().Len(expired, 1)
	s.Require().Equal("STAT-EXPIRED-BY-TIME", expired[0].Code)

	unused, _, err := s.repo.ListWithFilters(s.ctx, pagination.PaginationParams{Page: 1, PageSize: 10}, "", service.StatusUnused, "")
	s.Require().NoError(err)
	s.Require().Len(unused, 1)
	s.Require().Equal("STAT-UNUSED-FUTURE", unused[0].Code)
}

func (s *RedeemCodeRepoSuite) TestListWithFilters_Search() {
	s.Require().NoError(s.repo.Create(s.ctx, &service.RedeemCode{Code: "ALPHA-CODE", Type: service.RedeemTypeBalance, Value: 0, Status: service.StatusUnused}))
	s.Require().NoError(s.repo.Create(s.ctx, &service.RedeemCode{Code: "BETA-CODE", Type: service.RedeemTypeBalance, Value: 0, Status: service.StatusUnused}))

	codes, _, err := s.repo.ListWithFilters(s.ctx, pagination.PaginationParams{Page: 1, PageSize: 10}, "", "", "alpha")
	s.Require().NoError(err)
	s.Require().Len(codes, 1)
	s.Require().Contains(codes[0].Code, "ALPHA")
}

func (s *RedeemCodeRepoSuite) TestListWithFilters_GroupPreload() {
	group := s.createGroup(uniqueTestValue(s.T(), "g-preload"))
	_, err := s.client.RedeemCode.Create().
		SetCode("WITH-GROUP").
		SetType(service.RedeemTypeSubscription).
		SetStatus(service.StatusUnused).
		SetValue(0).
		SetNotes("").
		SetValidityDays(30).
		SetGroupID(group.ID).
		Save(s.ctx)
	s.Require().NoError(err)

	codes, _, err := s.repo.ListWithFilters(s.ctx, pagination.PaginationParams{Page: 1, PageSize: 10}, "", "", "")
	s.Require().NoError(err)
	s.Require().Len(codes, 1)
	s.Require().NotNil(codes[0].Group, "expected Group preload")
	s.Require().Equal(group.ID, codes[0].Group.ID)
}

// --- Update ---

func (s *RedeemCodeRepoSuite) TestUpdate() {
	code := &service.RedeemCode{
		Code:   "UPDATE-ME",
		Type:   service.RedeemTypeBalance,
		Value:  10,
		Status: service.StatusUnused,
	}
	s.Require().NoError(s.repo.Create(s.ctx, code))

	code.Value = 50
	err := s.repo.Update(s.ctx, code)
	s.Require().NoError(err, "Update")

	got, err := s.repo.GetByID(s.ctx, code.ID)
	s.Require().NoError(err)
	s.Require().Equal(float64(50), got.Value)
}

func (s *RedeemCodeRepoSuite) TestBatchUpdate_PartialFieldsAndClear() {
	group := s.createGroup(uniqueTestValue(s.T(), "batch-update-group"))
	groupID := group.ID
	expiresAt := time.Now().UTC().Add(2 * time.Hour)
	status := service.StatusDisabled
	notes := "batch note"

	codeA := &service.RedeemCode{
		Code:   "BATCH-UP-A",
		Type:   service.RedeemTypeBalance,
		Value:  10,
		Status: service.StatusUnused,
		Notes:  "old",
	}
	codeB := &service.RedeemCode{
		Code:   "BATCH-UP-B",
		Type:   service.RedeemTypeBalance,
		Value:  20,
		Status: service.StatusUnused,
		Notes:  "old",
	}
	untouched := &service.RedeemCode{
		Code:   "BATCH-UP-C",
		Type:   service.RedeemTypeBalance,
		Value:  30,
		Status: service.StatusUnused,
		Notes:  "keep",
	}
	s.Require().NoError(s.repo.Create(s.ctx, codeA))
	s.Require().NoError(s.repo.Create(s.ctx, codeB))
	s.Require().NoError(s.repo.Create(s.ctx, untouched))

	updated, err := s.repo.BatchUpdate(s.ctx, []int64{codeA.ID, codeB.ID}, service.RedeemCodeBatchUpdateFields{
		Status:    &status,
		ExpiresAt: service.NullableTimeUpdate{Set: true, Value: &expiresAt},
		Notes:     &notes,
		GroupID:   service.NullableInt64Update{Set: true, Value: &groupID},
	})
	s.Require().NoError(err)
	s.Require().Equal(int64(2), updated)

	gotA, err := s.repo.GetByID(s.ctx, codeA.ID)
	s.Require().NoError(err)
	s.Require().Equal("BATCH-UP-A", gotA.Code)
	s.Require().Equal(service.RedeemTypeBalance, gotA.Type)
	s.Require().Equal(float64(10), gotA.Value)
	s.Require().Equal(service.StatusDisabled, gotA.Status)
	s.Require().Equal(notes, gotA.Notes)
	s.Require().NotNil(gotA.ExpiresAt)
	s.Require().WithinDuration(expiresAt, *gotA.ExpiresAt, time.Second)
	s.Require().NotNil(gotA.GroupID)
	s.Require().Equal(groupID, *gotA.GroupID)

	gotB, err := s.repo.GetByID(s.ctx, codeB.ID)
	s.Require().NoError(err)
	s.Require().Equal(service.StatusDisabled, gotB.Status)
	s.Require().Equal(notes, gotB.Notes)

	gotUntouched, err := s.repo.GetByID(s.ctx, untouched.ID)
	s.Require().NoError(err)
	s.Require().Equal(service.StatusUnused, gotUntouched.Status)
	s.Require().Equal("keep", gotUntouched.Notes)
	s.Require().Nil(gotUntouched.ExpiresAt)
	s.Require().Nil(gotUntouched.GroupID)

	updated, err = s.repo.BatchUpdate(s.ctx, []int64{codeA.ID}, service.RedeemCodeBatchUpdateFields{
		ExpiresAt: service.NullableTimeUpdate{Set: true},
		GroupID:   service.NullableInt64Update{Set: true},
	})
	s.Require().NoError(err)
	s.Require().Equal(int64(1), updated)

	gotA, err = s.repo.GetByID(s.ctx, codeA.ID)
	s.Require().NoError(err)
	s.Require().Nil(gotA.ExpiresAt)
	s.Require().Nil(gotA.GroupID)
}

func (s *RedeemCodeRepoSuite) TestBatchUpdate_InvalidIDRollsBack() {
	code := &service.RedeemCode{
		Code:   "BATCH-UP-ROLLBACK",
		Type:   service.RedeemTypeBalance,
		Value:  10,
		Status: service.StatusUnused,
		Notes:  "keep",
	}
	s.Require().NoError(s.repo.Create(s.ctx, code))
	notes := "changed"

	_, err := s.repo.BatchUpdate(s.ctx, []int64{code.ID, 999999}, service.RedeemCodeBatchUpdateFields{Notes: &notes})
	s.Require().Error(err)
	s.Require().True(errors.Is(err, service.ErrRedeemCodeNotFound))

	got, getErr := s.repo.GetByID(s.ctx, code.ID)
	s.Require().NoError(getErr)
	s.Require().Equal("keep", got.Notes)
}

func (s *RedeemCodeRepoSuite) TestBatchUpdate_UsedCodeCanEditFutureConfigurationAndPreservesHistory() {
	code := &service.RedeemCode{
		Code:   "BATCH-UP-USED",
		Type:   service.RedeemTypeBalance,
		Value:  10,
		Status: service.StatusUsed,
	}
	s.Require().NoError(s.repo.Create(s.ctx, code))
	newType := service.RedeemTypeConcurrency
	newValue := 20.0

	_, err := s.repo.BatchUpdate(s.ctx, []int64{code.ID}, service.RedeemCodeBatchUpdateFields{Type: &newType, Value: &newValue})
	s.Require().NoError(err)

	got, getErr := s.repo.GetByID(s.ctx, code.ID)
	s.Require().NoError(getErr)
	s.Require().Equal(service.StatusUsed, got.Status)
	s.Require().Equal(1, got.UsedCount)
	s.Require().Equal(service.RedeemTypeConcurrency, got.Type)
	s.Require().Equal(20.0, got.Value)
	rows, result, err := s.repo.ListRedemptionsByCode(s.ctx, code.ID, pagination.PaginationParams{Page: 1, PageSize: 10})
	s.Require().NoError(err)
	s.Require().Equal(int64(1), result.Total)
	s.Require().Len(rows, 1)
	s.Require().Equal(service.RedeemTypeBalance, rows[0].Type)
	s.Require().Equal(10.0, rows[0].Value)
}

// --- Use ---

func (s *RedeemCodeRepoSuite) TestUse() {
	user := s.createUser(uniqueTestValue(s.T(), "use") + "@example.com")
	code := &service.RedeemCode{Code: "USE-ME", Type: service.RedeemTypeBalance, Value: 0, Status: service.StatusUnused}
	s.Require().NoError(s.repo.Create(s.ctx, code))

	err := s.repo.Use(s.ctx, code.ID, user.ID)
	s.Require().NoError(err, "Use")

	got, err := s.repo.GetByID(s.ctx, code.ID)
	s.Require().NoError(err)
	s.Require().Equal(service.StatusUsed, got.Status)
	s.Require().NotNil(got.UsedBy)
	s.Require().Equal(user.ID, *got.UsedBy)
	s.Require().NotNil(got.UsedAt)
}

func (s *RedeemCodeRepoSuite) TestUse_Idempotency() {
	user := s.createUser(uniqueTestValue(s.T(), "idem") + "@example.com")
	code := &service.RedeemCode{Code: "IDEM-CODE", Type: service.RedeemTypeBalance, Value: 0, Status: service.StatusUnused}
	s.Require().NoError(s.repo.Create(s.ctx, code))

	err := s.repo.Use(s.ctx, code.ID, user.ID)
	s.Require().NoError(err, "Use first time")

	// Second use should fail
	err = s.repo.Use(s.ctx, code.ID, user.ID)
	s.Require().Error(err, "Use expected error on second call")
	s.Require().ErrorIs(err, service.ErrRedeemCodeUsed)
}

func (s *RedeemCodeRepoSuite) TestUse_AlreadyUsed() {
	user := s.createUser(uniqueTestValue(s.T(), "already") + "@example.com")
	code := &service.RedeemCode{Code: "ALREADY-USED", Type: service.RedeemTypeBalance, Value: 0, Status: service.StatusUsed}
	s.Require().NoError(s.repo.Create(s.ctx, code))

	err := s.repo.Use(s.ctx, code.ID, user.ID)
	s.Require().Error(err, "expected error for already used code")
	s.Require().ErrorIs(err, service.ErrRedeemCodeUsed)
}

func (s *RedeemCodeRepoSuite) TestReusableCodePerUserUniquenessAndMaxUses() {
	first := s.createUser(uniqueTestValue(s.T(), "reusable-first") + "@example.com")
	second := s.createUser(uniqueTestValue(s.T(), "reusable-second") + "@example.com")
	third := s.createUser(uniqueTestValue(s.T(), "reusable-third") + "@example.com")
	code := &service.RedeemCode{Code: "REUSABLE-LIMIT-2", Type: service.RedeemTypeBalance, Value: 7.5, Status: service.StatusUnused, MaxUses: 2, Source: "admin_generated"}
	s.Require().NoError(s.repo.Create(s.ctx, code))

	s.Require().NoError(s.repo.Use(s.ctx, code.ID, first.ID))
	s.Require().ErrorIs(s.repo.Use(s.ctx, code.ID, first.ID), service.ErrRedeemCodeUsed)
	s.Require().NoError(s.repo.Use(s.ctx, code.ID, second.ID))
	s.Require().ErrorIs(s.repo.Use(s.ctx, code.ID, third.ID), service.ErrRedeemCodeUsed)

	got, err := s.repo.GetByID(s.ctx, code.ID)
	s.Require().NoError(err)
	s.Require().Equal(2, got.UsedCount)
	s.Require().Equal(service.StatusUsed, got.Status)
	s.Require().Equal(second.ID, *got.UsedBy)
	history, page, err := s.repo.ListRedemptionsByCode(s.ctx, code.ID, pagination.PaginationParams{Page: 1, PageSize: 10})
	s.Require().NoError(err)
	s.Require().Equal(int64(2), page.Total)
	s.Require().Len(history, 2)
	s.Require().ElementsMatch([]string{first.Email, second.Email}, []string{history[0].UserEmail, history[1].UserEmail})
}

func (s *RedeemCodeRepoSuite) TestReusableUnlimitedCodeCanBeUsedByMultipleUsers() {
	first := s.createUser(uniqueTestValue(s.T(), "unlimited-first") + "@example.com")
	second := s.createUser(uniqueTestValue(s.T(), "unlimited-second") + "@example.com")
	code := &service.RedeemCode{Code: "REUSABLE-UNLIMITED", Type: service.RedeemTypeBalance, Value: 2, Status: service.StatusUnused, MaxUses: 0, Source: "admin_generated"}
	s.Require().NoError(s.repo.Create(s.ctx, code))
	s.Require().NoError(s.repo.Use(s.ctx, code.ID, first.ID))
	s.Require().NoError(s.repo.Use(s.ctx, code.ID, second.ID))
	got, err := s.repo.GetByID(s.ctx, code.ID)
	s.Require().NoError(err)
	s.Require().Equal(2, got.UsedCount)
	s.Require().Equal(service.StatusActive, got.Status)
	history, page, err := s.repo.ListRedemptionsByCode(s.ctx, code.ID, pagination.PaginationParams{Page: 1, PageSize: 10})
	s.Require().NoError(err)
	s.Require().Equal(int64(2), page.Total)
	s.Require().Len(history, 2)
	s.Require().ElementsMatch([]string{first.Email, second.Email}, []string{history[0].UserEmail, history[1].UserEmail})
	s.Require().ErrorIs(s.repo.Use(s.ctx, code.ID, first.ID), service.ErrRedeemCodeUsed)
}

func (s *RedeemCodeRepoSuite) TestInvitationRollbackKeepsReleasedLedgerAndAllowsRetry() {
	user := s.createUser(uniqueTestValue(s.T(), "invitation-release") + "@example.com")
	code := &service.RedeemCode{Code: "INVITE-RELEASE-RETRY", Type: service.RedeemTypeInvitation, Status: service.StatusUnused, MaxUses: 1, Source: "invitation"}
	s.Require().NoError(s.repo.Create(s.ctx, code))
	s.Require().NoError(s.repo.Use(s.ctx, code.ID, user.ID))
	s.Require().NoError(s.repo.RestoreInvitationUse(s.ctx, code.ID, user.ID))
	archived, _, err := s.repo.ListRedemptionsByCode(s.ctx, code.ID, pagination.PaginationParams{Page: 1, PageSize: 10})
	s.Require().NoError(err)
	s.Require().Len(archived, 1)
	s.Require().NotNil(archived[0].ReleasedAt)
	s.Require().NotNil(archived[0].UserID)
	s.Require().Equal(user.ID, *archived[0].UserID)
	current, err := s.repo.GetByID(s.ctx, code.ID)
	s.Require().NoError(err)
	s.Require().Equal(0, current.UsedCount)
	s.Require().Equal(service.StatusUnused, current.Status)
	s.Require().NoError(s.repo.Use(s.ctx, code.ID, user.ID))
	all, page, err := s.repo.ListRedemptionsByCode(s.ctx, code.ID, pagination.PaginationParams{Page: 1, PageSize: 10})
	s.Require().NoError(err)
	s.Require().Equal(int64(2), page.Total)
	s.Require().Len(all, 2)
}

func (s *RedeemCodeRepoSuite) TestHardDeletePreservesLedgerAndReservesCodeIdentity() {
	user := s.createUser(uniqueTestValue(s.T(), "hard-delete-ledger") + "@example.com")
	code := &service.RedeemCode{Code: "REUSABLE-DELETE-AFTER-USE", Type: service.RedeemTypeBalance, Value: 5, Status: service.StatusUnused, MaxUses: 3, Source: "admin_generated"}
	s.Require().NoError(s.repo.Create(s.ctx, code))
	s.Require().NoError(s.repo.Use(s.ctx, code.ID, user.ID))
	s.Require().NoError(s.repo.Delete(s.ctx, code.ID))
	_, err := s.repo.GetByID(s.ctx, code.ID)
	s.Require().ErrorIs(err, service.ErrRedeemCodeNotFound)
	if err := s.repo.Use(s.ctx, code.ID, s.createUser(uniqueTestValue(s.T(), "hard-delete-attempt")+"@example.com").ID); !errors.Is(err, service.ErrRedeemCodeNotFound) {
		s.Require().Error(err)
	}
	active, _, err := s.repo.ListWithFilters(s.ctx, pagination.PaginationParams{Page: 1, PageSize: 20}, "", "", code.Code)
	s.Require().NoError(err)
	s.Require().Empty(active)
	tombstone, err := s.repo.GetByCode(s.ctx, code.Code)
	s.Require().NoError(err)
	s.Require().Equal(service.StatusDeleted, tombstone.Status)
	s.Require().Equal(1, tombstone.UsedCount)
	s.Require().ErrorIs(s.repo.Create(s.ctx, &service.RedeemCode{Code: code.Code, Type: service.RedeemTypeBalance, Value: 50, Status: service.StatusUnused, MaxUses: 1}), service.ErrRedeemCodeInvalid)
	history, page, err := s.repo.ListRedemptionsByCode(s.ctx, code.ID, pagination.PaginationParams{Page: 1, PageSize: 20})
	s.Require().NoError(err)
	s.Require().Equal(int64(1), page.Total)
	s.Require().Len(history, 1)
	s.Require().Equal(code.Code, history[0].Code)
	s.Require().Equal(user.Email, history[0].UserEmail)
	userHistory, userPage, err := s.repo.ListByUserPaginated(s.ctx, user.ID, pagination.PaginationParams{Page: 1, PageSize: 20}, "")
	s.Require().NoError(err)
	s.Require().Equal(int64(1), userPage.Total)
	s.Require().Len(userHistory, 1)
	s.Require().Equal(code.Code, userHistory[0].Code)
	s.Require().Equal(service.StatusUsed, userHistory[0].Status)
}

func (s *RedeemCodeRepoSuite) TestDeletedUnusedPaymentCodeCanBeRecreatedForSameOrder() {
	user := s.createUser(uniqueTestValue(s.T(), "payment-code-recovery") + "@example.com")
	paymentCode := &service.RedeemCode{Code: "PAYMENT-RECOVER-ORDER-77", Type: service.RedeemTypeBalance, Value: 25, Status: service.StatusUnused, MaxUses: 1, Source: "payment"}
	s.Require().NoError(s.repo.Create(s.ctx, paymentCode))
	oldID := paymentCode.ID
	s.Require().NoError(s.repo.Delete(s.ctx, oldID))
	deleted, err := s.repo.GetByCode(s.ctx, paymentCode.Code)
	s.Require().NoError(err)
	s.Require().Equal(service.StatusDeleted, deleted.Status)
	s.Require().Zero(deleted.UsedCount)

	retry := &service.RedeemCode{Code: paymentCode.Code, Type: service.RedeemTypeBalance, Value: 25, Status: service.StatusUnused, MaxUses: 1, Source: "payment"}
	s.Require().NoError(s.repo.Create(s.ctx, retry))
	s.Require().NotEqual(oldID, retry.ID)
	s.Require().NoError(s.repo.Use(s.ctx, retry.ID, user.ID))
	replayed, err := s.repo.GetByCode(s.ctx, retry.Code)
	s.Require().NoError(err)
	s.Require().Equal(retry.ID, replayed.ID)
	s.Require().Equal(service.StatusUsed, replayed.Status)
	s.Require().Equal(1, replayed.UsedCount)
	s.Require().NotNil(replayed.UsedBy)
	s.Require().Equal(user.ID, *replayed.UsedBy)
}

func (s *RedeemCodeRepoSuite) TestUnusedCodeRenameReservesPreviousCodeText() {
	code := &service.RedeemCode{Code: "RENAME-OLD-CODE", Type: service.RedeemTypeBalance, Value: 7, Status: service.StatusUnused, MaxUses: 1, Source: "admin_generated"}
	s.Require().NoError(s.repo.Create(s.ctx, code))
	newCode := "RENAME-NEW-CODE"
	s.Require().NoError(s.repo.UpdateFields(s.ctx, code.ID, service.RedeemCodeUpdateFields{Code: &newCode}))
	current, err := s.repo.GetByID(s.ctx, code.ID)
	s.Require().NoError(err)
	s.Require().Equal(newCode, current.Code)
	s.Require().ErrorIs(s.repo.Create(s.ctx, &service.RedeemCode{Code: "RENAME-OLD-CODE", Type: service.RedeemTypeBalance, Value: 7, Status: service.StatusUnused, MaxUses: 1, Source: "admin_generated"}), service.ErrRedeemCodeInvalid)
	s.Require().ErrorIs(s.repo.Create(s.ctx, &service.RedeemCode{Code: "RENAME-NEW-CODE", Type: service.RedeemTypeBalance, Value: 7, Status: service.StatusUnused, MaxUses: 1, Source: "admin_generated"}), service.ErrRedeemCodeInvalid)
}

func (s *RedeemCodeRepoSuite) TestReusableCodeCanEditValueButKeepsEachUseSnapshot() {
	first := s.createUser(uniqueTestValue(s.T(), "edit-use-first") + "@example.com")
	second := s.createUser(uniqueTestValue(s.T(), "edit-use-second") + "@example.com")
	code := &service.RedeemCode{Code: "REUSABLE-EDIT-VALUE", Type: service.RedeemTypeBalance, Value: 3, Status: service.StatusUnused, MaxUses: 3, Source: "admin_generated"}
	s.Require().NoError(s.repo.Create(s.ctx, code))
	s.Require().NoError(s.repo.Use(s.ctx, code.ID, first.ID))
	newValue := 7.0
	s.Require().NoError(s.repo.UpdateFields(s.ctx, code.ID, service.RedeemCodeUpdateFields{Value: &newValue}))
	s.Require().NoError(s.repo.Use(s.ctx, code.ID, second.ID))
	history, page, err := s.repo.ListRedemptionsByCode(s.ctx, code.ID, pagination.PaginationParams{Page: 1, PageSize: 10})
	s.Require().NoError(err)
	s.Require().Equal(int64(2), page.Total)
	values := map[string]float64{}
	for _, row := range history {
		values[row.UserEmail] = row.Value
	}
	s.Require().Equal(float64(3), values[first.Email])
	s.Require().Equal(float64(7), values[second.Email])
	newType := service.RedeemTypeConcurrency
	s.Require().NoError(s.repo.UpdateFields(s.ctx, code.ID, service.RedeemCodeUpdateFields{Type: &newType, Value: &newValue}))
	third := s.createUser(uniqueTestValue(s.T(), "edit-use-third") + "@example.com")
	s.Require().NoError(s.repo.Use(s.ctx, code.ID, third.ID))
	history, page, err = s.repo.ListRedemptionsByCode(s.ctx, code.ID, pagination.PaginationParams{Page: 1, PageSize: 10})
	s.Require().NoError(err)
	s.Require().Equal(int64(3), page.Total)
	currentTypes := map[string]string{}
	for _, row := range history {
		if row.UserID != nil && *row.UserID == third.ID {
			currentTypes[row.UserEmail] = row.Type
		}
	}
	s.Require().Equal(service.RedeemTypeConcurrency, currentTypes[third.Email])
}

// --- ListByUser ---

func (s *RedeemCodeRepoSuite) TestListByUser() {
	user := s.createUser(uniqueTestValue(s.T(), "listby") + "@example.com")
	base := time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC)

	usedAt1 := base
	usedBy := user.ID
	err := s.repo.Create(s.ctx, &service.RedeemCode{Code: "USER-1", Type: service.RedeemTypeBalance, Status: service.StatusUsed, Value: 0, UsedBy: &usedBy, UsedAt: &usedAt1, MaxUses: 1, UsedCount: 1})
	s.Require().NoError(err)

	usedAt2 := base.Add(time.Hour)
	err = s.repo.Create(s.ctx, &service.RedeemCode{Code: "USER-2", Type: service.RedeemTypeBalance, Status: service.StatusUsed, Value: 0, UsedBy: &usedBy, UsedAt: &usedAt2, MaxUses: 1, UsedCount: 1})
	s.Require().NoError(err)

	codes, err := s.repo.ListByUser(s.ctx, user.ID, 10)
	s.Require().NoError(err, "ListByUser")
	s.Require().Len(codes, 2)
	// Ordered by used_at DESC, so USER-2 first
	s.Require().Equal("USER-2", codes[0].Code)
	s.Require().Equal("USER-1", codes[1].Code)
}

func (s *RedeemCodeRepoSuite) TestListByUser_WithGroupPreload() {
	user := s.createUser(uniqueTestValue(s.T(), "grp") + "@example.com")
	group := s.createGroup(uniqueTestValue(s.T(), "g-listby"))

	usedBy := user.ID
	usedAt := time.Now().UTC()
	err := s.repo.Create(s.ctx, &service.RedeemCode{Code: "WITH-GRP", Type: service.RedeemTypeSubscription, Status: service.StatusUsed, Value: 0, UsedBy: &usedBy, UsedAt: &usedAt, MaxUses: 1, UsedCount: 1, ValidityDays: 30, GroupID: &group.ID})
	s.Require().NoError(err)

	codes, err := s.repo.ListByUser(s.ctx, user.ID, 10)
	s.Require().NoError(err)
	s.Require().Len(codes, 1)
	s.Require().NotNil(codes[0].Group)
	s.Require().Equal(group.ID, codes[0].Group.ID)
}

func (s *RedeemCodeRepoSuite) TestListByUser_DefaultLimit() {
	user := s.createUser(uniqueTestValue(s.T(), "deflimit") + "@example.com")
	usedBy := user.ID
	usedAt := time.Now().UTC()
	err := s.repo.Create(s.ctx, &service.RedeemCode{Code: "DEF-LIM", Type: service.RedeemTypeBalance, Status: service.StatusUsed, Value: 0, UsedBy: &usedBy, UsedAt: &usedAt, MaxUses: 1, UsedCount: 1})
	s.Require().NoError(err)

	// limit <= 0 should default to 10
	codes, err := s.repo.ListByUser(s.ctx, user.ID, 0)
	s.Require().NoError(err)
	s.Require().Len(codes, 1)
}

// --- Combined original test ---

func (s *RedeemCodeRepoSuite) TestCreateBatch_Filters_Use_Idempotency_ListByUser() {
	user := s.createUser(uniqueTestValue(s.T(), "rc") + "@example.com")
	group := s.createGroup(uniqueTestValue(s.T(), "g-rc"))
	groupID := group.ID

	codes := []service.RedeemCode{
		{Code: "CODEA", Type: service.RedeemTypeBalance, Value: 1, Status: service.StatusUnused, Notes: ""},
		{Code: "CODEB", Type: service.RedeemTypeSubscription, Value: 0, Status: service.StatusUnused, Notes: "", GroupID: &groupID, ValidityDays: 7},
	}
	s.Require().NoError(s.repo.CreateBatch(s.ctx, codes), "CreateBatch")

	list, page, err := s.repo.ListWithFilters(s.ctx, pagination.PaginationParams{Page: 1, PageSize: 10}, service.RedeemTypeSubscription, service.StatusUnused, "code")
	s.Require().NoError(err, "ListWithFilters")
	s.Require().Equal(int64(1), page.Total)
	s.Require().Len(list, 1)
	s.Require().NotNil(list[0].Group, "expected Group preload")
	s.Require().Equal(group.ID, list[0].Group.ID)

	codeB, err := s.repo.GetByCode(s.ctx, "CODEB")
	s.Require().NoError(err, "GetByCode")
	s.Require().NoError(s.repo.Use(s.ctx, codeB.ID, user.ID), "Use")
	err = s.repo.Use(s.ctx, codeB.ID, user.ID)
	s.Require().Error(err, "Use expected error on second call")
	s.Require().ErrorIs(err, service.ErrRedeemCodeUsed)

	codeA, err := s.repo.GetByCode(s.ctx, "CODEA")
	s.Require().NoError(err, "GetByCode")

	// Use fixed time instead of time.Sleep for deterministic ordering.
	_, err = s.client.RedeemCode.UpdateOneID(codeB.ID).
		SetUsedAt(time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC)).
		Save(s.ctx)
	s.Require().NoError(err)
	s.Require().NoError(s.repo.Use(s.ctx, codeA.ID, user.ID), "Use codeA")
	_, err = s.client.RedeemCode.UpdateOneID(codeA.ID).
		SetUsedAt(time.Date(2025, 1, 1, 13, 0, 0, 0, time.UTC)).
		Save(s.ctx)
	s.Require().NoError(err)

	used, err := s.repo.ListByUser(s.ctx, user.ID, 10)
	s.Require().NoError(err, "ListByUser")
	s.Require().Len(used, 2, "expected 2 used codes")
	s.Require().Equal("CODEA", used[0].Code, "expected newest used code first")
}

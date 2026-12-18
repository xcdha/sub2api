//go:build integration

package repository

import (
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

func (s *RedeemCodeRepoSuite) TestInvitationUseLimitCanBeRaisedAndUnlimitedWithoutResettingHistory() {
	first := s.createUser(uniqueTestValue(s.T(), "invite-limit-first") + "@example.com")
	second := s.createUser(uniqueTestValue(s.T(), "invite-limit-second") + "@example.com")
	third := s.createUser(uniqueTestValue(s.T(), "invite-limit-third") + "@example.com")
	code := &service.RedeemCode{Code: "INVITE-EDIT-USE-LIMIT", Type: service.RedeemTypeInvitation, Status: service.StatusUnused, MaxUses: 1, Source: "invitation"}
	s.Require().NoError(s.repo.Create(s.ctx, code))
	s.Require().NoError(s.repo.Use(s.ctx, code.ID, first.ID))

	ten := 10
	s.Require().NoError(s.repo.UpdateFields(s.ctx, code.ID, service.RedeemCodeUpdateFields{MaxUses: &ten}))
	current, err := s.repo.GetByID(s.ctx, code.ID)
	s.Require().NoError(err)
	s.Require().Equal(10, current.MaxUses)
	s.Require().Equal(1, current.UsedCount)
	s.Require().Equal(service.StatusActive, current.Status)
	s.Require().True(current.CanUse())
	s.Require().ErrorIs(s.repo.Use(s.ctx, code.ID, first.ID), service.ErrRedeemCodeUsed)
	s.Require().NoError(s.repo.Use(s.ctx, code.ID, second.ID))

	two := 2
	s.Require().NoError(s.repo.UpdateFields(s.ctx, code.ID, service.RedeemCodeUpdateFields{MaxUses: &two}))
	s.Require().ErrorIs(s.repo.Use(s.ctx, code.ID, third.ID), service.ErrRedeemCodeUsed)
	one := 1
	s.Require().ErrorIs(s.repo.UpdateFields(s.ctx, code.ID, service.RedeemCodeUpdateFields{MaxUses: &one}), service.ErrRedeemCodeInvalid)

	unlimited := 0
	updated, err := s.repo.BatchUpdate(s.ctx, []int64{code.ID}, service.RedeemCodeBatchUpdateFields{MaxUses: &unlimited})
	s.Require().NoError(err)
	s.Require().Equal(int64(1), updated)
	s.Require().NoError(s.repo.Use(s.ctx, code.ID, third.ID))
	current, err = s.repo.GetByID(s.ctx, code.ID)
	s.Require().NoError(err)
	s.Require().Zero(current.MaxUses)
	s.Require().Equal(3, current.UsedCount)
	s.Require().Equal(service.StatusActive, current.Status)
	history, page, err := s.repo.ListRedemptionsByCode(s.ctx, code.ID, pagination.PaginationParams{Page: 1, PageSize: 10})
	s.Require().NoError(err)
	s.Require().Equal(int64(3), page.Total)
	for _, row := range history {
		s.Require().Equal(service.RedeemTypeInvitation, row.Type)
		s.Require().Zero(row.Value)
		s.Require().Nil(row.ReleasedAt)
	}
}

func (s *RedeemCodeRepoSuite) TestInvitationCreateBatchSupportsLimitedAndUnlimitedCodes() {
	codes := []service.RedeemCode{
		{Code: "INVITE-BATCH-TEN", Type: service.RedeemTypeInvitation, Status: service.StatusUnused, MaxUses: 10, Source: "admin_generated"},
		{Code: "INVITE-BATCH-UNLIMITED", Type: service.RedeemTypeInvitation, Status: service.StatusUnused, MaxUses: 0, Source: "admin_generated"},
	}
	s.Require().NoError(s.repo.CreateBatch(s.ctx, codes))
	for _, code := range codes {
		current, err := s.repo.GetByCode(s.ctx, code.Code)
		s.Require().NoError(err)
		s.Require().Equal(code.MaxUses, current.MaxUses)
		s.Require().True(current.CanUse())
	}
}

func (s *RedeemCodeRepoSuite) TestReusableInvitationRollbackOnlyReleasesItsOwnUse() {
	first := s.createUser(uniqueTestValue(s.T(), "invite-release-first") + "@example.com")
	second := s.createUser(uniqueTestValue(s.T(), "invite-release-second") + "@example.com")
	code := &service.RedeemCode{Code: "INVITE-REUSABLE-ROLLBACK", Type: service.RedeemTypeInvitation, Status: service.StatusUnused, MaxUses: 3, Source: "admin_generated"}
	s.Require().NoError(s.repo.Create(s.ctx, code))
	s.Require().NoError(s.repo.Use(s.ctx, code.ID, first.ID))
	s.Require().NoError(s.repo.Use(s.ctx, code.ID, second.ID))
	// Roll back the earlier registration, not the user in the main row's used_by.
	s.Require().NoError(s.repo.RestoreInvitationUse(s.ctx, code.ID, first.ID))
	s.Require().NoError(s.repo.RestoreInvitationUse(s.ctx, code.ID, first.ID))
	current, err := s.repo.GetByID(s.ctx, code.ID)
	s.Require().NoError(err)
	s.Require().Equal(1, current.UsedCount)
	s.Require().Equal(service.StatusActive, current.Status)
	s.Require().NotNil(current.UsedBy)
	s.Require().Equal(second.ID, *current.UsedBy)
	s.Require().NoError(s.repo.Use(s.ctx, code.ID, first.ID))

	disabled := service.StatusDisabled
	s.Require().NoError(s.repo.UpdateFields(s.ctx, code.ID, service.RedeemCodeUpdateFields{Status: &disabled}))
	s.Require().NoError(s.repo.RestoreInvitationUse(s.ctx, code.ID, second.ID))
	current, err = s.repo.GetByID(s.ctx, code.ID)
	s.Require().NoError(err)
	s.Require().Equal(1, current.UsedCount)
	s.Require().Equal(service.StatusDisabled, current.Status)
	s.Require().False(current.CanUse())
	s.Require().Equal(first.ID, *current.UsedBy)
}

func (s *RedeemCodeRepoSuite) TestReusableInvitationStillHonorsExpiration() {
	user := s.createUser(uniqueTestValue(s.T(), "invite-expired") + "@example.com")
	expired := time.Now().Add(-time.Hour)
	code := &service.RedeemCode{Code: "INVITE-EXPIRED-UNLIMITED", Type: service.RedeemTypeInvitation, Status: service.StatusUnused, MaxUses: 0, Source: "admin_generated", ExpiresAt: &expired}
	s.Require().NoError(s.repo.Create(s.ctx, code))
	s.Require().ErrorIs(s.repo.Use(s.ctx, code.ID, user.ID), service.ErrRedeemCodeExpired)
	current, err := s.repo.GetByID(s.ctx, code.ID)
	s.Require().NoError(err)
	s.Require().Zero(current.UsedCount)
	s.Require().False(current.CanUse())
}

func (s *RedeemCodeRepoSuite) TestListWithSourceFilterKeepsPaymentCodesOnTheirOwnPage() {
	codes := []*service.RedeemCode{
		{Code: "PAYMENT-SOURCE-PAGE-1", Type: service.RedeemTypeBalance, Value: 10, Status: service.StatusUnused, MaxUses: 1, Source: "payment"},
		{Code: "PAYMENT-SOURCE-PAGE-2", Type: service.RedeemTypeConcurrency, Value: 4, Status: service.StatusUnused, MaxUses: 1, Source: "payment"},
		{Code: "ADMIN-BALANCE-SOURCE-PAGE", Type: service.RedeemTypeBalance, Value: 15, Status: service.StatusUnused, MaxUses: 1, Source: "admin_generated"},
	}
	for _, code := range codes {
		s.Require().NoError(s.repo.Create(s.ctx, code))
	}

	firstPage, page, err := s.repo.ListWithSourceFilter(s.ctx, pagination.PaginationParams{Page: 1, PageSize: 1, SortBy: "id", SortOrder: "asc"}, "", "", "", "payment", "")
	s.Require().NoError(err)
	s.Require().Equal(int64(2), page.Total)
	s.Require().Len(firstPage, 1)
	s.Require().Equal("payment", firstPage[0].Source)

	secondPage, secondPageInfo, err := s.repo.ListWithSourceFilter(s.ctx, pagination.PaginationParams{Page: 2, PageSize: 1, SortBy: "id", SortOrder: "asc"}, "", "", "", "payment", "")
	s.Require().NoError(err)
	s.Require().Equal(int64(2), secondPageInfo.Total)
	s.Require().Len(secondPage, 1)
	s.Require().Equal("payment", secondPage[0].Source)
	s.Require().NotEqual(firstPage[0].ID, secondPage[0].ID)

	balancePage, balancePageInfo, err := s.repo.ListWithSourceFilter(s.ctx, pagination.PaginationParams{Page: 1, PageSize: 10}, service.RedeemTypeBalance, "", "", "payment", "")
	s.Require().NoError(err)
	s.Require().Equal(int64(1), balancePageInfo.Total)
	s.Require().Len(balancePage, 1)
	s.Require().Equal("PAYMENT-SOURCE-PAGE-1", balancePage[0].Code)

	nonPaymentBalance, nonPaymentInfo, err := s.repo.ListWithSourceFilter(s.ctx, pagination.PaginationParams{Page: 1, PageSize: 10}, service.RedeemTypeBalance, "", "", "", "payment")
	s.Require().NoError(err)
	s.Require().Equal(int64(1), nonPaymentInfo.Total)
	s.Require().Len(nonPaymentBalance, 1)
	s.Require().Equal("admin_generated", nonPaymentBalance[0].Source)
}

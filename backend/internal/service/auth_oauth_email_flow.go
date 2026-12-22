package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/mail"
	"strings"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/redeemcode"
	"github.com/Wei-Shaw/sub2api/ent/redeemcoderedemption"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

func normalizeOAuthSignupSource(signupSource string) string {
	signupSource = strings.TrimSpace(strings.ToLower(signupSource))
	switch signupSource {
	case "", "email":
		return "email"
	case "linuxdo", "wechat", "oidc", "github", "google", "dingtalk":
		return signupSource
	default:
		return "email"
	}
}

// SendPendingOAuthVerifyCode sends a local verification code for pending OAuth
// account-creation flows without relying on the public registration gate.
func (s *AuthService) SendPendingOAuthVerifyCode(ctx context.Context, email string, locale ...string) (*SendVerifyCodeResult, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" {
		return nil, ErrEmailVerifyRequired
	}
	if _, err := mail.ParseAddress(email); err != nil {
		return nil, ErrEmailVerifyRequired
	}
	if isReservedEmail(email) {
		return nil, ErrEmailReserved
	}
	if s == nil || s.emailService == nil {
		return nil, ErrServiceUnavailable
	}
	if err := s.validateRegistrationEmailQuota(ctx, email); err != nil {
		return nil, err
	}

	siteName := "Sub2API"
	if s.settingService != nil {
		siteName = s.settingService.GetSiteName(ctx)
	}
	if err := s.emailService.SendVerifyCode(ctx, email, siteName, firstEmailLocale(locale)); err != nil {
		return nil, err
	}
	return &SendVerifyCodeResult{
		Countdown: int(verifyCodeCooldown / time.Second),
	}, nil
}

func (s *AuthService) validateOAuthRegistrationInvitation(ctx context.Context, invitationCode string) (*RedeemCode, error) {
	if s == nil || s.settingService == nil || !s.settingService.IsInvitationCodeEnabled(ctx) {
		return nil, nil
	}
	if s.redeemRepo == nil && s.oauthEmailFlowClient(ctx) == nil {
		return nil, ErrServiceUnavailable
	}

	invitationCode = strings.TrimSpace(invitationCode)
	if invitationCode == "" {
		return nil, ErrInvitationCodeRequired
	}

	redeemCode, err := s.loadOAuthRegistrationInvitation(ctx, invitationCode)
	if err != nil {
		return nil, ErrInvitationCodeInvalid
	}
	if redeemCode.Type != RedeemTypeInvitation || !redeemCode.CanUse() {
		return nil, ErrInvitationCodeInvalid
	}
	return redeemCode, nil
}

// VerifyOAuthEmailCode verifies the locally entered email verification code for
// third-party signup and binding flows. This is intentionally independent from
// the global registration email verification toggle.
func (s *AuthService) VerifyOAuthEmailCode(ctx context.Context, email, verifyCode string) error {
	email = strings.TrimSpace(strings.ToLower(email))
	verifyCode = strings.TrimSpace(verifyCode)

	if email == "" {
		return ErrEmailVerifyRequired
	}
	if verifyCode == "" {
		return ErrEmailVerifyRequired
	}
	if s == nil || s.emailService == nil {
		return ErrServiceUnavailable
	}
	return s.emailService.VerifyCode(ctx, email, verifyCode)
}

// RegisterOAuthEmailAccount creates a local account from a third-party first
// login after the user has verified a local email address.
func (s *AuthService) RegisterOAuthEmailAccount(
	ctx context.Context,
	email string,
	password string,
	verifyCode string,
	invitationCode string,
	signupSource string,
) (*TokenPair, *User, error) {
	if s == nil {
		return nil, nil, ErrServiceUnavailable
	}
	if s.settingService == nil || (!s.settingService.IsRegistrationEnabled(ctx) && !s.canBypassRegistrationDisabledForOAuth(ctx, signupSource)) {
		return nil, nil, ErrRegDisabled
	}

	email = strings.TrimSpace(strings.ToLower(email))
	if isReservedEmail(email) {
		return nil, nil, ErrEmailReserved
	}
	if err := s.VerifyOAuthEmailCode(ctx, email, verifyCode); err != nil {
		slog.Error("oauth email register: verify code failed", "email", email, "error", err.Error())
		return nil, nil, err
	}

	if _, err := s.validateOAuthRegistrationInvitation(ctx, invitationCode); err != nil {
		slog.Error("oauth email register: invitation failed", "email", email, "error", err.Error())
		return nil, nil, err
	}

	// 含 +别名 / Gmail 点号 / FQDN 根点变体归一化：该路径同样发放注册赠额，不能被单个收件箱刷号。
	existsEmail, err := s.existsByEmailOrAlias(ctx, email)
	if err != nil {
		slog.Error("oauth email register: ExistsByEmail failed", "email", email, "error", err.Error())
		return nil, nil, ErrServiceUnavailable
	}
	if existsEmail {
		return nil, nil, ErrEmailExists
	}
	if err := s.validateRegistrationEmailQuota(ctx, email); err != nil {
		slog.Error("oauth email register: policy rejected", "email", email, "error", err.Error())
		return nil, nil, err
	}

	hashedPassword, err := s.HashPassword(password)
	if err != nil {
		return nil, nil, fmt.Errorf("hash password: %w", err)
	}

	signupSource = normalizeOAuthSignupSource(signupSource)
	grantPlan := s.resolveSignupGrantPlan(ctx, signupSource)

	user := &User{
		Email:        email,
		PasswordHash: hashedPassword,
		Role:         RoleUser,
		Balance:      grantPlan.Balance,
		Concurrency:  grantPlan.Concurrency,
		Status:       StatusActive,
		SignupSource: signupSource,
	}

	if err := s.createUserWithRegistrationEmailGuard(ctx, user); err != nil {
		switch {
		case errors.Is(err, ErrEmailExists):
			return nil, nil, ErrEmailExists
		case errors.Is(err, ErrEmailDomainRegistrationLimit):
			return nil, nil, ErrEmailDomainRegistrationLimit
		default:
			slog.Error("oauth email register: userRepo.Create failed", "email", email, "signup_source", signupSource, "error", err.Error())
			return nil, nil, ErrServiceUnavailable
		}
	}

	tokenPair, err := s.GenerateTokenPair(ctx, user, "")
	if err != nil {
		_ = s.RollbackOAuthEmailAccountCreation(ctx, user.ID, "")
		return nil, nil, fmt.Errorf("generate token pair: %w", err)
	}
	return tokenPair, user, nil
}

// RegisterVerifiedOAuthEmailAccount creates a local account from an OAuth
// provider that has already returned a verified email address.
func (s *AuthService) RegisterVerifiedOAuthEmailAccount(
	ctx context.Context,
	email string,
	password string,
	invitationCode string,
	signupSource string,
) (*TokenPair, *User, error) {
	if s == nil {
		return nil, nil, ErrServiceUnavailable
	}
	if s.settingService == nil || (!s.settingService.IsRegistrationEnabled(ctx) && !s.canBypassRegistrationDisabledForOAuth(ctx, signupSource)) {
		return nil, nil, ErrRegDisabled
	}

	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" || len(email) > 255 {
		return nil, nil, ErrEmailVerifyRequired
	}
	if _, err := mail.ParseAddress(email); err != nil {
		return nil, nil, ErrEmailVerifyRequired
	}
	if isReservedEmail(email) {
		return nil, nil, ErrEmailReserved
	}
	if strings.TrimSpace(password) == "" {
		return nil, nil, infraerrors.BadRequest("PASSWORD_REQUIRED", "password is required")
	}
	if _, err := s.validateOAuthRegistrationInvitation(ctx, invitationCode); err != nil {
		return nil, nil, err
	}

	// 与本地注册同口径：同一收件箱的别名变体不能各自建号（该路径也发放注册赠额）。
	existsEmail, err := s.existsByEmailOrAlias(ctx, email)
	if err != nil {
		return nil, nil, ErrServiceUnavailable
	}
	if existsEmail {
		return nil, nil, ErrEmailExists
	}
	if err := s.validateRegistrationEmailQuota(ctx, email); err != nil {
		return nil, nil, err
	}

	hashedPassword, err := s.HashPassword(password)
	if err != nil {
		return nil, nil, fmt.Errorf("hash password: %w", err)
	}

	signupSource = normalizeOAuthSignupSource(signupSource)
	grantPlan := s.resolveSignupGrantPlan(ctx, signupSource)
	var defaultRPMLimit int
	if s.settingService != nil {
		defaultRPMLimit = s.settingService.GetDefaultUserRPMLimit(ctx)
	}
	user := &User{
		Email:        email,
		PasswordHash: hashedPassword,
		Role:         RoleUser,
		Balance:      grantPlan.Balance,
		Concurrency:  grantPlan.Concurrency,
		RPMLimit:     defaultRPMLimit,
		Status:       StatusActive,
		SignupSource: signupSource,
	}

	if err := s.createUserWithRegistrationEmailGuard(ctx, user); err != nil {
		switch {
		case errors.Is(err, ErrEmailExists):
			return nil, nil, ErrEmailExists
		case errors.Is(err, ErrEmailDomainRegistrationLimit):
			return nil, nil, ErrEmailDomainRegistrationLimit
		default:
			return nil, nil, ErrServiceUnavailable
		}
	}

	tokenPair, err := s.GenerateTokenPair(ctx, user, "")
	if err != nil {
		_ = s.RollbackOAuthEmailAccountCreation(ctx, user.ID, "")
		return nil, nil, fmt.Errorf("generate token pair: %w", err)
	}
	return tokenPair, user, nil
}

// FinalizeOAuthEmailAccount applies invitation usage and normal signup bootstrap
// only after the pending OAuth flow has fully reached its last reversible step.
func (s *AuthService) FinalizeOAuthEmailAccount(
	ctx context.Context,
	user *User,
	invitationCode string,
	signupSource string,
	affiliateCode string,
) error {
	if s == nil || user == nil || user.ID <= 0 {
		return ErrServiceUnavailable
	}

	signupSource = normalizeOAuthSignupSource(signupSource)
	invitationRedeemCode, err := s.validateOAuthRegistrationInvitation(ctx, invitationCode)
	if err != nil {
		return err
	}
	if invitationRedeemCode != nil {
		if err := s.useOAuthRegistrationInvitation(ctx, invitationRedeemCode.ID, user.ID); err != nil {
			return ErrInvitationCodeInvalid
		}
	}

	s.updateOAuthSignupSource(ctx, user.ID, signupSource)
	grantPlan := s.resolveSignupGrantPlan(ctx, signupSource)
	s.assignSubscriptions(ctx, user.ID, grantPlan.Subscriptions, "auto assigned by signup defaults")
	// snapshot user × platform quota（fail-open）
	_ = s.snapshotPlatformQuotaDefaults(ctx, user.ID, &grantPlan)
	s.bindOAuthAffiliate(ctx, user.ID, affiliateCode)
	return nil
}

// RollbackOAuthEmailAccountCreation removes a partially-created local account
// and restores any invitation code already consumed by that account.
func (s *AuthService) RollbackOAuthEmailAccountCreation(ctx context.Context, userID int64, invitationCode string) error {
	if s == nil || s.userRepo == nil || userID <= 0 {
		return ErrServiceUnavailable
	}
	if err := s.restoreOAuthRegistrationInvitation(ctx, invitationCode, userID); err != nil {
		return err
	}
	if err := s.userRepo.Delete(ctx, userID); err != nil {
		return fmt.Errorf("delete created oauth user: %w", err)
	}
	return nil
}

func (s *AuthService) restoreOAuthRegistrationInvitation(ctx context.Context, invitationCode string, userID int64) error {
	if s == nil || s.settingService == nil || !s.settingService.IsInvitationCodeEnabled(ctx) {
		return nil
	}
	if s.redeemRepo == nil && s.oauthEmailFlowClient(ctx) == nil {
		return ErrServiceUnavailable
	}

	invitationCode = strings.TrimSpace(invitationCode)
	if invitationCode == "" || userID <= 0 {
		return nil
	}

	redeemCode, err := s.loadOAuthRegistrationInvitation(ctx, invitationCode)
	if err != nil {
		if errors.Is(err, ErrRedeemCodeNotFound) {
			return nil
		}
		return fmt.Errorf("load invitation code: %w", err)
	}
	if redeemCode.Type != RedeemTypeInvitation {
		return nil
	}
	if restorer, ok := s.redeemRepo.(RedeemCodeInvitationRollbacker); ok {
		return restorer.RestoreInvitationUse(ctx, redeemCode.ID, userID)
	}
	return s.restoreOAuthInvitationWithoutRepository(ctx, redeemCode, userID)
}

func (s *AuthService) oauthEmailFlowClient(ctx context.Context) *dbent.Client {
	if s == nil || s.entClient == nil {
		return nil
	}
	if tx := dbent.TxFromContext(ctx); tx != nil {
		return tx.Client()
	}
	return s.entClient
}

func (s *AuthService) restoreOAuthInvitationWithoutRepository(ctx context.Context, code *RedeemCode, userID int64) error {
	client := s.oauthEmailFlowClient(ctx)
	if code == nil {
		return nil
	}
	if client == nil {
		if code.Status == StatusDeleted {
			return ErrServiceUnavailable
		}
		code.Status = StatusUnused
		code.UsedBy = nil
		code.UsedAt = nil
		code.UsedCount = 0
		return s.updateOAuthRegistrationInvitation(ctx, code)
	}
	if dbent.TxFromContext(ctx) == nil {
		tx, err := s.entClient.Tx(ctx)
		if err != nil {
			return err
		}
		txCtx := dbent.NewTxContext(ctx, tx)
		defer func() { _ = tx.Rollback() }()
		if err := s.restoreOAuthInvitationWithoutRepository(txCtx, code, userID); err != nil {
			return err
		}
		return tx.Commit()
	}
	client = dbent.TxFromContext(ctx).Client()
	if code.Status == StatusDeleted {
		result, err := client.RedeemCodeRedemption.Update().Where(
			redeemcoderedemption.RedeemCodeIDEQ(code.ID),
			redeemcoderedemption.UserIDEQ(userID),
			redeemcoderedemption.TypeEQ(RedeemTypeInvitation),
			redeemcoderedemption.ReleasedAtIsNil(),
		).SetReleasedAt(time.Now().UTC()).Save(ctx)
		if err != nil {
			return err
		}
		if result == 0 {
			return nil
		}
		_, err = client.ExecContext(ctx, `UPDATE redeem_code_identities SET used_count = GREATEST(used_count - 1, 0), used_by = NULL WHERE code = $1 AND deleted_at IS NOT NULL`, code.Code)
		return err
	}
	entityQuery := client.RedeemCode.Query().Where(redeemcode.IDEQ(code.ID))
	var entity *dbent.RedeemCode
	var err error
	if client.Driver().Dialect() == dialect.Postgres {
		entity, err = entityQuery.ForUpdate().Only(ctx)
	} else {
		entity, err = entityQuery.Only(ctx)
	}
	if err != nil {
		return err
	}
	if entity.Type != RedeemTypeInvitation {
		return nil
	}
	result, err := client.RedeemCodeRedemption.Update().Where(
		redeemcoderedemption.RedeemCodeIDEQ(code.ID),
		redeemcoderedemption.UserIDEQ(userID),
		redeemcoderedemption.TypeEQ(RedeemTypeInvitation),
		redeemcoderedemption.ReleasedAtIsNil(),
	).SetReleasedAt(time.Now().UTC()).Save(ctx)
	if err != nil {
		return err
	}
	if result == 0 {
		return nil
	}
	remaining := entity.UsedCount - 1
	if remaining < 0 {
		remaining = 0
	}
	status := entity.Status
	if status != StatusDisabled && status != StatusExpired {
		status = StatusUnused
		if entity.MaxUses > 0 && remaining >= entity.MaxUses {
			status = StatusUsed
		} else if remaining > 0 {
			status = StatusActive
		}
	}
	update := client.RedeemCode.UpdateOneID(entity.ID).SetUsedCount(remaining).SetStatus(status)
	remainingUse, findErr := client.RedeemCodeRedemption.Query().
		Where(redeemcoderedemption.RedeemCodeIDEQ(entity.ID), redeemcoderedemption.ReleasedAtIsNil(), redeemcoderedemption.UserIDNotNil()).
		Order(redeemcoderedemption.ByRedeemedAt(entsql.OrderAsc()), redeemcoderedemption.ByID(entsql.OrderAsc())).
		First(ctx)
	if findErr != nil && !dbent.IsNotFound(findErr) {
		return findErr
	}
	if dbent.IsNotFound(findErr) {
		update.ClearUsedBy().ClearUsedAt()
	} else {
		update.SetUsedBy(*remainingUse.UserID).SetUsedAt(remainingUse.RedeemedAt)
	}
	updated, err := update.Save(ctx)
	if err != nil {
		return err
	}
	var remainingUsedBy any
	if !dbent.IsNotFound(findErr) {
		remainingUsedBy = *remainingUse.UserID
	}
	if _, err := client.ExecContext(ctx, `
		UPDATE redeem_code_identities SET status = $2, used_by = $3, used_count = $4
		WHERE code = $1 AND deleted_at IS NULL`, updated.Code, status, remainingUsedBy, remaining); err != nil {
		return err
	}
	return nil
}

func (s *AuthService) loadOAuthRegistrationInvitation(ctx context.Context, invitationCode string) (*RedeemCode, error) {
	if client := s.oauthEmailFlowClient(ctx); client != nil {
		entity, err := client.RedeemCode.Query().Where(redeemcode.CodeEQ(invitationCode)).Only(ctx)
		if err != nil {
			if dbent.IsNotFound(err) && s.redeemRepo != nil {
				return s.redeemRepo.GetByCode(ctx, invitationCode)
			}
			if dbent.IsNotFound(err) {
				return loadOAuthInvitationIdentity(ctx, client, invitationCode)
			}
			return nil, err
		}
		return &RedeemCode{
			ID: entity.ID, Code: entity.Code, Type: entity.Type, Value: entity.Value, Status: entity.Status,
			UsedBy: entity.UsedBy, UsedAt: entity.UsedAt, Notes: oauthEmailFlowStringValue(entity.Notes),
			CreatedAt: entity.CreatedAt, ExpiresAt: entity.ExpiresAt, GroupID: entity.GroupID,
			ValidityDays: entity.ValidityDays, MaxUses: entity.MaxUses, UsedCount: entity.UsedCount,
			Source: entity.Source, CreatedByUserID: entity.CreatedByUserID,
		}, nil
	}
	return s.redeemRepo.GetByCode(ctx, invitationCode)
}

func loadOAuthInvitationIdentity(ctx context.Context, client *dbent.Client, code string) (result *RedeemCode, resultErr error) {
	rows, err := client.QueryContext(ctx, `
		SELECT COALESCE(redeem_code_id, 0), code, type, value, status, used_by, used_count,
			source, created_at, expires_at, group_id, validity_days, max_uses, notes, deleted_at
		FROM redeem_code_identities WHERE code = $1`, code)
	if err != nil {
		return nil, err
	}
	defer func() {
		if closeErr := rows.Close(); resultErr == nil && closeErr != nil {
			resultErr = closeErr
		}
	}()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, ErrRedeemCodeNotFound
	}
	var out RedeemCode
	var usedBy, groupID sql.NullInt64
	var expiresAt, deletedAt sql.NullTime
	var notes string
	if err := rows.Scan(&out.ID, &out.Code, &out.Type, &out.Value, &out.Status, &usedBy,
		&out.UsedCount, &out.Source, &out.CreatedAt, &expiresAt, &groupID,
		&out.ValidityDays, &out.MaxUses, &notes, &deletedAt); err != nil {
		return nil, err
	}
	out.Notes = notes
	if usedBy.Valid {
		out.UsedBy = &usedBy.Int64
	}
	if groupID.Valid {
		out.GroupID = &groupID.Int64
	}
	if expiresAt.Valid {
		out.ExpiresAt = &expiresAt.Time
	}
	if deletedAt.Valid {
		out.Status = StatusDeleted
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *AuthService) useOAuthRegistrationInvitation(ctx context.Context, invitationID, userID int64) error {
	if s.redeemRepo != nil {
		return s.redeemRepo.Use(ctx, invitationID, userID)
	}
	client := s.oauthEmailFlowClient(ctx)
	if client == nil {
		return ErrServiceUnavailable
	}
	if dbent.TxFromContext(ctx) == nil {
		tx, err := s.entClient.Tx(ctx)
		if err != nil {
			return err
		}
		txCtx := dbent.NewTxContext(ctx, tx)
		defer func() { _ = tx.Rollback() }()
		if err := s.useOAuthRegistrationInvitation(txCtx, invitationID, userID); err != nil {
			return err
		}
		return tx.Commit()
	}
	client = dbent.TxFromContext(ctx).Client()
	codeQuery := client.RedeemCode.Query().Where(redeemcode.IDEQ(invitationID))
	var code *dbent.RedeemCode
	var err error
	if client.Driver().Dialect() == dialect.Postgres {
		code, err = codeQuery.ForUpdate().Only(ctx)
	} else {
		code, err = codeQuery.Only(ctx)
	}
	if err != nil {
		if dbent.IsNotFound(err) {
			return ErrRedeemCodeNotFound
		}
		return err
	}
	now := time.Now().UTC()
	if code.Type != RedeemTypeInvitation || code.Status == StatusDisabled || code.Status == StatusExpired ||
		(code.ExpiresAt != nil && !code.ExpiresAt.After(now)) ||
		(code.MaxUses > 0 && code.UsedCount >= code.MaxUses) ||
		(code.Status != StatusUnused && code.Status != StatusActive && code.Status != StatusUsed) {
		return ErrRedeemCodeUsed
	}
	alreadyUsed, err := client.RedeemCodeRedemption.Query().Where(
		redeemcoderedemption.RedeemCodeIDEQ(code.ID), redeemcoderedemption.UserIDEQ(userID), redeemcoderedemption.ReleasedAtIsNil(),
	).Exist(ctx)
	if err != nil {
		return err
	}
	if alreadyUsed {
		return ErrRedeemCodeUsed
	}
	user, err := client.User.Get(ctx, userID)
	if err != nil {
		return err
	}
	usedCount := code.UsedCount + 1
	status := StatusActive
	if code.MaxUses > 0 && usedCount >= code.MaxUses {
		status = StatusUsed
	}
	if _, err := client.RedeemCode.UpdateOneID(code.ID).SetStatus(status).
		SetUsedBy(userID).SetUsedAt(now).SetUsedCount(usedCount).Save(ctx); err != nil {
		return err
	}
	if err := client.RedeemCodeRedemption.Create().SetRedeemCodeID(code.ID).
		SetCode(code.Code).SetNotes(oauthEmailFlowStringValue(code.Notes)).
		SetCodeCreatedAt(code.CreatedAt).SetNillableExpiresAt(code.ExpiresAt).SetUserID(userID).SetUserEmail(user.Email).
		SetRedeemedAt(now).SetType(code.Type).SetValue(code.Value).
		SetNillableGroupID(code.GroupID).SetValidityDays(code.ValidityDays).
		SetSource(code.Source).Exec(ctx); err != nil {
		return err
	}
	_, err = client.ExecContext(ctx, `
		UPDATE redeem_code_identities SET status = $2, used_by = $3, used_count = $4
		WHERE code = $1 AND deleted_at IS NULL`, code.Code, status, userID, usedCount)
	return err
}

func (s *AuthService) updateOAuthRegistrationInvitation(ctx context.Context, code *RedeemCode) error {
	if code == nil {
		return nil
	}
	if client := s.oauthEmailFlowClient(ctx); client != nil {
		update := client.RedeemCode.UpdateOneID(code.ID).
			SetCode(code.Code).
			SetType(code.Type).
			SetValue(code.Value).
			SetStatus(code.Status).
			SetNotes(code.Notes).
			SetValidityDays(code.ValidityDays)
		if code.ExpiresAt != nil {
			update = update.SetExpiresAt(*code.ExpiresAt)
		} else {
			update = update.ClearExpiresAt()
		}
		if code.UsedBy != nil {
			update = update.SetUsedBy(*code.UsedBy)
		} else {
			update = update.ClearUsedBy()
		}
		if code.UsedAt != nil {
			update = update.SetUsedAt(*code.UsedAt)
		} else {
			update = update.ClearUsedAt()
		}
		if code.GroupID != nil {
			update = update.SetGroupID(*code.GroupID)
		} else {
			update = update.ClearGroupID()
		}
		_, err := update.Save(ctx)
		return err
	}
	return s.redeemRepo.Update(ctx, code)
}

func (s *AuthService) updateOAuthSignupSource(ctx context.Context, userID int64, signupSource string) {
	client := s.oauthEmailFlowClient(ctx)
	if client == nil || userID <= 0 || strings.TrimSpace(signupSource) == "" {
		return
	}
	_ = client.User.UpdateOneID(userID).SetSignupSource(signupSource).Exec(ctx)
}

func oauthEmailFlowStringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

// ValidatePasswordCredentials checks the local password without completing the
// login flow. This is used by pending third-party account adoption flows before
// the external identity has been bound.
func (s *AuthService) ValidatePasswordCredentials(ctx context.Context, email, password string) (*User, error) {
	if s == nil {
		return nil, ErrServiceUnavailable
	}

	user, err := s.userRepo.GetByEmail(ctx, strings.TrimSpace(strings.ToLower(email)))
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, ErrServiceUnavailable
	}
	if !user.IsActive() {
		return nil, ErrUserNotActive
	}
	if !s.CheckPassword(password, user.PasswordHash) {
		return nil, ErrInvalidCredentials
	}
	return user, nil
}

// RecordSuccessfulLogin updates last-login activity after a non-standard login
// flow finishes with a real session.
func (s *AuthService) RecordSuccessfulLogin(ctx context.Context, userID int64) {
	if s != nil && s.userRepo != nil && userID > 0 {
		user, err := s.userRepo.GetByID(ctx, userID)
		if err == nil && user != nil && !isReservedEmail(user.Email) {
			s.backfillEmailIdentityOnSuccessfulLogin(ctx, user)
		}
	}
	s.touchUserLogin(ctx, userID)
}

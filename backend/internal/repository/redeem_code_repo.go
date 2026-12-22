package repository

import (
	"context"
	"database/sql"
	"sort"
	"strings"
	"time"

	"entgo.io/ent/dialect"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/redeemcode"
	"github.com/Wei-Shaw/sub2api/ent/redeemcoderedemption"
	"github.com/Wei-Shaw/sub2api/ent/user"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/service"

	entsql "entgo.io/ent/dialect/sql"
)

type redeemCodeRepository struct {
	client *dbent.Client
}

func NewRedeemCodeRepository(client *dbent.Client) service.RedeemCodeRepository {
	return &redeemCodeRepository{client: client}
}

func (r *redeemCodeRepository) Create(ctx context.Context, code *service.RedeemCode) error {
	if dbent.TxFromContext(ctx) != nil {
		return r.create(ctx, clientFromContext(ctx, r.client), code)
	}
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return err
	}
	txCtx := dbent.NewTxContext(ctx, tx)
	defer func() { _ = tx.Rollback() }()
	if err := r.create(txCtx, tx.Client(), code); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *redeemCodeRepository) create(ctx context.Context, client *dbent.Client, code *service.RedeemCode) error {
	if code == nil {
		return service.ErrRedeemCodeInvalid
	}
	if code.Type == "" {
		code.Type = service.RedeemTypeBalance
	}
	if code.Status == "" {
		code.Status = service.StatusUnused
	}
	if code.MaxUses < 0 {
		return service.ErrRedeemCodeInvalid
	}
	if code.Source == "" {
		code.Source = "legacy"
	}
	if code.MaxUses == 0 && code.Source != "admin_generated" {
		code.MaxUses = 1
	}
	if err := reserveRedeemCodeIdentity(ctx, client, code.Code, code); err != nil {
		return err
	}
	if code.Status == service.StatusUsed && code.UsedCount == 0 {
		code.UsedCount = 1
	}
	created, err := client.RedeemCode.Create().
		SetCode(code.Code).SetType(code.Type).SetValue(code.Value).SetStatus(code.Status).
		SetMaxUses(code.MaxUses).SetUsedCount(code.UsedCount).SetSource(code.Source).
		SetNillableCreatedByUserID(code.CreatedByUserID).SetNotes(code.Notes).SetValidityDays(code.ValidityDays).
		SetNillableExpiresAt(code.ExpiresAt).SetNillableUsedBy(code.UsedBy).SetNillableUsedAt(code.UsedAt).
		SetNillableGroupID(code.GroupID).Save(ctx)
	if err != nil {
		return err
	}
	code.ID = created.ID
	code.CreatedAt = created.CreatedAt
	if err := syncRedeemCodeIdentity(ctx, client, code); err != nil {
		return err
	}
	if code.Status == service.StatusUsed {
		return preserveLegacyRedemption(ctx, client, created)
	}
	return nil
}

func (r *redeemCodeRepository) CreateBatch(ctx context.Context, codes []service.RedeemCode) error {
	if len(codes) == 0 {
		return nil
	}
	client := clientFromContext(ctx, r.client)
	if dbent.TxFromContext(ctx) == nil {
		tx, err := r.client.Tx(ctx)
		if err != nil {
			return err
		}
		txCtx := dbent.NewTxContext(ctx, tx)
		defer func() { _ = tx.Rollback() }()
		if err := r.createBatch(txCtx, tx.Client(), codes); err != nil {
			return err
		}
		return tx.Commit()
	}
	return r.createBatch(ctx, client, codes)
}

func (r *redeemCodeRepository) createBatch(ctx context.Context, client *dbent.Client, codes []service.RedeemCode) error {
	builders := make([]*dbent.RedeemCodeCreate, 0, len(codes))
	for i := range codes {
		c := &codes[i]
		if c.Type == "" {
			c.Type = service.RedeemTypeBalance
		}
		if c.Status == "" {
			c.Status = service.StatusUnused
		}
		if c.MaxUses < 0 {
			return service.ErrRedeemCodeInvalid
		}
		if c.Source == "" {
			c.Source = "legacy"
		}
		if c.MaxUses == 0 && c.Source != "admin_generated" {
			c.MaxUses = 1
		}
		if err := reserveRedeemCodeIdentity(ctx, client, c.Code, c); err != nil {
			return err
		}
		if c.Status == service.StatusUsed && c.UsedCount == 0 {
			c.UsedCount = 1
		}
		b := client.RedeemCode.Create().
			SetCode(c.Code).
			SetType(c.Type).
			SetValue(c.Value).
			SetStatus(c.Status).
			SetMaxUses(c.MaxUses).
			SetUsedCount(c.UsedCount).
			SetSource(c.Source).
			SetNillableCreatedByUserID(c.CreatedByUserID).
			SetNotes(c.Notes).
			SetValidityDays(c.ValidityDays).
			SetNillableExpiresAt(c.ExpiresAt).
			SetNillableUsedBy(c.UsedBy).
			SetNillableUsedAt(c.UsedAt).
			SetNillableGroupID(c.GroupID)
		builders = append(builders, b)
	}

	if err := client.RedeemCode.CreateBulk(builders...).Exec(ctx); err != nil {
		return err
	}
	for i := range codes {
		code := &codes[i]
		row, err := client.RedeemCode.Query().Where(redeemcode.CodeEQ(code.Code)).Only(ctx)
		if err != nil {
			return err
		}
		code.ID = row.ID
		code.CreatedAt = row.CreatedAt
		if err := syncRedeemCodeIdentity(ctx, client, code); err != nil {
			return err
		}
		if code.Status == service.StatusUsed {
			if err := preserveLegacyRedemption(ctx, client, row); err != nil {
				return err
			}
		}
	}
	return nil
}

func nonZeroTimePtr(value time.Time) *time.Time {
	if value.IsZero() {
		return nil
	}
	return &value
}

func supportsRedeemCodeIdentity(client *dbent.Client) bool {
	return client != nil && client.Driver().Dialect() == dialect.Postgres
}

func queryRowScan(ctx context.Context, client *dbent.Client, query string, destinations []any, args ...any) (resultErr error) {
	rows, err := client.QueryContext(ctx, query, args...)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := rows.Close(); resultErr == nil && closeErr != nil {
			resultErr = closeErr
		}
	}()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return err
		}
		return sql.ErrNoRows
	}
	return rows.Scan(destinations...)
}

func reserveRedeemCodeIdentity(ctx context.Context, client *dbent.Client, code string, value *service.RedeemCode) error {
	if !supportsRedeemCodeIdentity(client) {
		return nil
	}
	if value == nil {
		return service.ErrRedeemCodeInvalid
	}
	_, err := client.ExecContext(ctx, `
		INSERT INTO redeem_code_identities (
			code, type, value, status, used_by, used_count, source, created_at,
			expires_at, group_id, validity_days, max_uses, notes
		) VALUES ($1, $2, $3, $4, $5, $6, $7, COALESCE($8::timestamptz, NOW()),
			$9, $10, $11, $12, $13)
		ON CONFLICT (code) DO NOTHING`,
		code, value.Type, value.Value, value.Status, value.UsedBy, value.UsedCount,
		normalizeRedeemCodeSource(value.Source, "legacy"), nonZeroTimePtr(value.CreatedAt),
		value.ExpiresAt, value.GroupID, value.ValidityDays, value.MaxUses, value.Notes,
	)
	if err != nil {
		return err
	}
	var reserved bool
	var existingID sql.NullInt64
	var existingStatus, existingSource, existingType string
	var existingValue float64
	var existingUsedCount, existingMaxUses int
	var existingDeletedAt sql.NullTime
	if err := queryRowScan(ctx, client, `
		SELECT redeem_code_id IS NULL, redeem_code_id, status, source, type, value, used_count, max_uses, deleted_at
		FROM redeem_code_identities WHERE code = $1`, []any{
		&reserved, &existingID, &existingStatus, &existingSource, &existingType, &existingValue,
		&existingUsedCount, &existingMaxUses, &existingDeletedAt,
	}, code); err != nil {
		if err == sql.ErrNoRows {
			return service.ErrRedeemCodeInvalid
		}
		return err
	}
	if !existingDeletedAt.Valid && ((reserved && !existingID.Valid) || (existingID.Valid && value.ID > 0 && existingID.Int64 == value.ID)) {
		return nil
	}
	if value.Source == "payment" && value.Status == service.StatusUnused && existingSource == "payment" &&
		existingStatus == service.StatusDeleted && existingUsedCount == 0 &&
		existingType == value.Type && existingValue == value.Value && existingMaxUses == value.MaxUses {
		result, err := client.ExecContext(ctx, `
			UPDATE redeem_code_identities SET status = $2, deleted_at = NULL
			WHERE code = $1 AND source = 'payment' AND status = $3 AND used_count = 0 AND deleted_at IS NOT NULL`,
			code, value.Status, service.StatusDeleted)
		if err != nil {
			return err
		}
		rows, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if rows == 1 {
			return nil
		}
	}
	return service.ErrRedeemCodeInvalid
}

func syncRedeemCodeIdentity(ctx context.Context, client *dbent.Client, code *service.RedeemCode) error {
	if !supportsRedeemCodeIdentity(client) {
		return nil
	}
	if code == nil {
		return service.ErrRedeemCodeInvalid
	}
	result, err := client.ExecContext(ctx, `
		UPDATE redeem_code_identities
		SET redeem_code_id = $2, type = $3, value = $4, status = $5, used_by = $6,
			used_count = $7, source = $8, created_at = $9, expires_at = $10,
			group_id = $11, validity_days = $12, max_uses = $13, notes = $14
		WHERE code = $1 AND deleted_at IS NULL`,
		code.Code, code.ID, code.Type, code.Value, code.Status, code.UsedBy,
		code.UsedCount, normalizeRedeemCodeSource(code.Source, "legacy"), code.CreatedAt,
		code.ExpiresAt, code.GroupID, code.ValidityDays, code.MaxUses, code.Notes,
	)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		if err := reserveRedeemCodeIdentity(ctx, client, code.Code, code); err != nil {
			return err
		}
		result, err = client.ExecContext(ctx, `
			UPDATE redeem_code_identities
			SET redeem_code_id = $2, type = $3, value = $4, status = $5, used_by = $6,
				used_count = $7, source = $8, created_at = $9, expires_at = $10,
				group_id = $11, validity_days = $12, max_uses = $13, notes = $14
			WHERE code = $1 AND deleted_at IS NULL`,
			code.Code, code.ID, code.Type, code.Value, code.Status, code.UsedBy,
			code.UsedCount, normalizeRedeemCodeSource(code.Source, "legacy"), code.CreatedAt,
			code.ExpiresAt, code.GroupID, code.ValidityDays, code.MaxUses, code.Notes,
		)
		if err != nil {
			return err
		}
		rows, err = result.RowsAffected()
		if err != nil {
			return err
		}
	}
	if rows != 1 {
		return service.ErrRedeemCodeInvalid
	}
	return nil
}

func loadRedeemCodeIdentity(ctx context.Context, client *dbent.Client, code string) (*service.RedeemCode, error) {
	if !supportsRedeemCodeIdentity(client) {
		return nil, service.ErrRedeemCodeNotFound
	}
	var out service.RedeemCode
	var usedBy, groupID, redeemCodeID sql.NullInt64
	var expiresAt, deletedAt sql.NullTime
	err := queryRowScan(ctx, client, `
		SELECT code, COALESCE(redeem_code_id, 0), type, value, status, used_by, used_count,
			source, created_at, expires_at, group_id, validity_days, max_uses, notes, deleted_at
		FROM redeem_code_identities WHERE code = $1`, []any{
		&out.Code, &redeemCodeID, &out.Type, &out.Value, &out.Status, &usedBy,
		&out.UsedCount, &out.Source, &out.CreatedAt, &expiresAt, &groupID,
		&out.ValidityDays, &out.MaxUses, &out.Notes, &deletedAt,
	}, code)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, service.ErrRedeemCodeNotFound
		}
		return nil, err
	}
	out.ID = redeemCodeID.Int64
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
		out.Status = service.StatusDeleted
	}
	return &out, nil
}

func ensureRedeemCodeIdentity(ctx context.Context, client *dbent.Client, row *dbent.RedeemCode) error {
	if !supportsRedeemCodeIdentity(client) {
		return nil
	}
	if row == nil {
		return service.ErrRedeemCodeInvalid
	}
	code := redeemCodeEntityToService(row)
	if err := reserveRedeemCodeIdentity(ctx, client, row.Code, code); err != nil {
		var existingID sql.NullInt64
		if queryErr := queryRowScan(ctx, client, `SELECT redeem_code_id FROM redeem_code_identities WHERE code = $1`, []any{&existingID}, row.Code); queryErr != nil {
			return err
		}
		if existingID.Valid && existingID.Int64 != row.ID {
			return service.ErrRedeemCodeInvalid
		}
	}
	_, err := client.ExecContext(ctx, `
		UPDATE redeem_code_identities SET redeem_code_id = $2, type = $3, value = $4,
			status = $5, used_by = $6, used_count = $7, source = $8, created_at = $9,
			expires_at = $10, group_id = $11, validity_days = $12, max_uses = $13, notes = $14,
			deleted_at = NULL WHERE code = $1`,
		row.Code, row.ID, row.Type, row.Value, row.Status, row.UsedBy, row.UsedCount,
		row.Source, row.CreatedAt, row.ExpiresAt, row.GroupID, row.ValidityDays, row.MaxUses, derefString(row.Notes),
	)
	return err
}

func preserveLegacyRedemption(ctx context.Context, client *dbent.Client, code *dbent.RedeemCode) error {
	if code == nil || (code.UsedCount == 0 && code.UsedBy == nil && code.Status != service.StatusUsed) {
		return nil
	}
	activeCount, err := client.RedeemCodeRedemption.Query().Where(
		redeemcoderedemption.RedeemCodeIDEQ(code.ID), redeemcoderedemption.ReleasedAtIsNil(),
	).Count(ctx)
	if err != nil {
		return err
	}
	expectedCount := code.UsedCount
	if expectedCount == 0 {
		expectedCount = 1
	}
	missing := expectedCount - activeCount
	if missing <= 0 {
		return nil
	}
	groupName := ""
	if code.GroupID != nil {
		group, groupErr := client.Group.Get(ctx, *code.GroupID)
		if groupErr == nil {
			groupName = group.Name
		}
	}
	attachUser := code.UsedBy != nil
	if attachUser {
		alreadyUsed, err := client.RedeemCodeRedemption.Query().Where(
			redeemcoderedemption.RedeemCodeIDEQ(code.ID),
			redeemcoderedemption.UserIDEQ(*code.UsedBy),
			redeemcoderedemption.ReleasedAtIsNil(),
		).Exist(ctx)
		if err != nil {
			return err
		}
		attachUser = !alreadyUsed
	}
	for i := 0; i < missing; i++ {
		usedAt := time.Now().UTC()
		if i == 0 && code.UsedAt != nil {
			usedAt = *code.UsedAt
		}
		builder := client.RedeemCodeRedemption.Create().
			SetRedeemCodeID(code.ID).SetCode(code.Code).SetNotes(derefString(code.Notes)).
			SetNillableCodeCreatedAt(nonZeroTimePtr(code.CreatedAt)).SetNillableExpiresAt(code.ExpiresAt).SetGroupName(groupName).
			SetRedeemedAt(usedAt).SetType(code.Type).SetValue(code.Value).
			SetNillableGroupID(code.GroupID).SetValidityDays(code.ValidityDays).
			SetSource(normalizeRedeemCodeSource(code.Source, "legacy"))
		if i == 0 && attachUser {
			userRow, userErr := client.User.Get(ctx, *code.UsedBy)
			if userErr != nil {
				return userErr
			}
			builder.SetUserID(*code.UsedBy).SetUserEmail(userRow.Email)
		}
		if err := builder.Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}

func normalizeRedeemCodeSource(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return strings.TrimSpace(value)
}

func (r *redeemCodeRepository) GetByID(ctx context.Context, id int64) (*service.RedeemCode, error) {
	client := clientFromContext(ctx, r.client)
	m, err := client.RedeemCode.Query().
		Where(redeemcode.IDEQ(id)).
		Only(ctx)
	if err != nil {
		if dbent.IsNotFound(err) {
			return nil, service.ErrRedeemCodeNotFound
		}
		return nil, err
	}
	return redeemCodeEntityToService(m), nil
}

func (r *redeemCodeRepository) GetByCode(ctx context.Context, code string) (*service.RedeemCode, error) {
	client := clientFromContext(ctx, r.client)
	m, err := client.RedeemCode.Query().Where(redeemcode.CodeEQ(code)).Only(ctx)
	if err == nil {
		return redeemCodeEntityToService(m), nil
	}
	if !dbent.IsNotFound(err) {
		return nil, err
	}
	return loadRedeemCodeIdentity(ctx, client, code)
}

func (r *redeemCodeRepository) Delete(ctx context.Context, id int64) error {
	client := clientFromContext(ctx, r.client)
	if dbent.TxFromContext(ctx) != nil {
		return r.delete(ctx, client, id)
	}
	tx, err := client.Tx(ctx)
	if err != nil {
		return err
	}
	txCtx := dbent.NewTxContext(ctx, tx)
	defer func() { _ = tx.Rollback() }()
	if err := r.delete(txCtx, tx.Client(), id); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *redeemCodeRepository) delete(ctx context.Context, client *dbent.Client, id int64) error {
	code, err := client.RedeemCode.Query().Where(redeemcode.IDEQ(id)).ForUpdate().Only(ctx)
	if err != nil {
		if dbent.IsNotFound(err) {
			return service.ErrRedeemCodeNotFound
		}
		return err
	}
	if err := ensureRedeemCodeIdentity(ctx, client, code); err != nil {
		return err
	}
	if err := preserveLegacyRedemption(ctx, client, code); err != nil {
		return err
	}
	now := time.Now().UTC()
	if _, err := client.RedeemCode.Delete().Where(redeemcode.IDEQ(id)).Exec(ctx); err != nil {
		return err
	}
	if !supportsRedeemCodeIdentity(client) {
		return nil
	}
	result, err := client.ExecContext(ctx, `
		UPDATE redeem_code_identities
		SET status = $2, deleted_at = $3
		WHERE code = $1 AND redeem_code_id = $4`, code.Code, service.StatusDeleted, now, id)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows != 1 {
		return service.ErrRedeemCodeInvalid
	}
	return nil
}

func (r *redeemCodeRepository) List(ctx context.Context, params pagination.PaginationParams) ([]service.RedeemCode, *pagination.PaginationResult, error) {
	return r.ListWithFilters(ctx, params, "", "", "")
}

func (r *redeemCodeRepository) ListWithFilters(ctx context.Context, params pagination.PaginationParams, codeType, status, search string) ([]service.RedeemCode, *pagination.PaginationResult, error) {
	return r.ListWithSourceFilter(ctx, params, codeType, status, search, "", "")
}

func (r *redeemCodeRepository) ListWithSourceFilter(ctx context.Context, params pagination.PaginationParams, codeType, status, search, source, excludeSource string) ([]service.RedeemCode, *pagination.PaginationResult, error) {
	q := clientFromContext(ctx, r.client).RedeemCode.Query()

	if codeType != "" {
		q = q.Where(redeemcode.TypeEQ(codeType))
	}
	if source != "" {
		q = q.Where(redeemcode.SourceEQ(source))
	}
	if excludeSource != "" {
		q = q.Where(redeemcode.SourceNEQ(excludeSource))
	}
	if status == service.StatusDeleted {
		return []service.RedeemCode{}, paginationResultFromTotal(0, params), nil
	}
	if status != "" {
		now := time.Now()
		switch status {
		case service.StatusExpired:
			q = q.Where(redeemcode.Or(
				redeemcode.StatusEQ(service.StatusExpired),
				redeemcode.And(
					redeemcode.StatusIn(service.StatusUnused, service.StatusActive),
					redeemcode.ExpiresAtNotNil(),
					redeemcode.ExpiresAtLTE(now),
				),
				redeemcode.And(redeemcode.StatusEQ(service.StatusUsed), redeemcode.MaxUsesEQ(0), redeemcode.ExpiresAtNotNil(), redeemcode.ExpiresAtLTE(now)),
			))
		case service.StatusUnused:
			q = q.Where(
				redeemcode.StatusEQ(service.StatusUnused),
				redeemcode.Or(redeemcode.ExpiresAtIsNil(), redeemcode.ExpiresAtGT(now)),
			)
		case service.StatusActive:
			q = q.Where(
				redeemcode.StatusEQ(service.StatusActive),
				redeemcode.Or(redeemcode.ExpiresAtIsNil(), redeemcode.ExpiresAtGT(now)),
			)
		default:
			q = q.Where(redeemcode.StatusEQ(status))
		}
	}
	if search != "" {
		q = q.Where(
			redeemcode.Or(
				redeemcode.CodeContainsFold(search),
				redeemcode.HasUserWith(user.EmailContainsFold(search)),
			),
		)
	}

	total, err := q.Count(ctx)
	if err != nil {
		return nil, nil, err
	}

	codesQuery := q.
		WithUser().
		WithGroup().
		Offset(params.Offset()).
		Limit(params.Limit())
	for _, order := range redeemCodeListOrder(params) {
		codesQuery = codesQuery.Order(order)
	}

	codes, err := codesQuery.All(ctx)
	if err != nil {
		return nil, nil, err
	}

	outCodes := redeemCodeEntitiesToService(codes)

	return outCodes, paginationResultFromTotal(int64(total), params), nil
}

func redeemCodeListOrder(params pagination.PaginationParams) []func(*entsql.Selector) {
	sortBy := strings.ToLower(strings.TrimSpace(params.SortBy))
	sortOrder := params.NormalizedSortOrder(pagination.SortOrderDesc)

	var field string
	switch sortBy {
	case "type":
		field = redeemcode.FieldType
	case "value":
		field = redeemcode.FieldValue
	case "status":
		field = redeemcode.FieldStatus
	case "used_at":
		field = redeemcode.FieldUsedAt
	case "created_at":
		field = redeemcode.FieldCreatedAt
	case "expires_at":
		field = redeemcode.FieldExpiresAt
	case "code":
		field = redeemcode.FieldCode
	default:
		field = redeemcode.FieldID
	}

	if sortOrder == pagination.SortOrderAsc {
		return []func(*entsql.Selector){dbent.Asc(field), dbent.Asc(redeemcode.FieldID)}
	}
	return []func(*entsql.Selector){dbent.Desc(field), dbent.Desc(redeemcode.FieldID)}
}

func sameNullableID(left, right *int64) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return *left == *right
}

func sameNullableTime(left, right *time.Time) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return left.Equal(*right)
}

func (r *redeemCodeRepository) Update(ctx context.Context, code *service.RedeemCode) error {
	if code == nil || code.ID <= 0 {
		return service.ErrRedeemCodeNotFound
	}
	client := clientFromContext(ctx, r.client)
	if dbent.TxFromContext(ctx) == nil {
		tx, err := client.Tx(ctx)
		if err != nil {
			return err
		}
		txCtx := dbent.NewTxContext(ctx, tx)
		defer func() { _ = tx.Rollback() }()
		if err := r.updateWhole(txCtx, tx.Client(), code); err != nil {
			return err
		}
		return tx.Commit()
	}
	return r.updateWhole(ctx, client, code)
}

func (r *redeemCodeRepository) updateWhole(ctx context.Context, client *dbent.Client, code *service.RedeemCode) error {
	current, err := client.RedeemCode.Query().Where(redeemcode.IDEQ(code.ID)).ForUpdate().Only(ctx)
	if err != nil {
		if dbent.IsNotFound(err) {
			return service.ErrRedeemCodeNotFound
		}
		return err
	}
	if current.UsedCount > 0 && (code.Code != current.Code || code.Type != current.Type || code.Value != current.Value || code.ValidityDays != current.ValidityDays || !sameNullableID(code.GroupID, current.GroupID)) {
		return service.ErrRedeemCodeUsed
	}
	if (strings.HasPrefix(current.Type, "admin_") || current.Source == "admin_adjustment") &&
		(code.Code != current.Code || code.Type != current.Type || code.Value != current.Value || code.Status != current.Status || code.UsedCount != current.UsedCount || code.MaxUses != current.MaxUses || code.ValidityDays != current.ValidityDays || !sameNullableID(code.GroupID, current.GroupID) || !sameNullableTime(code.ExpiresAt, current.ExpiresAt)) {
		return service.ErrRedeemCodeInvalid
	}
	if current.Source == "payment" && (code.Code != current.Code || code.Type != current.Type || code.Value != current.Value || code.Status != current.Status || code.MaxUses != current.MaxUses || code.ValidityDays != current.ValidityDays || !sameNullableID(code.GroupID, current.GroupID) || !sameNullableTime(code.ExpiresAt, current.ExpiresAt)) {
		return service.ErrRedeemCodeInvalid
	}
	if code.Code != current.Code {
		reserved := redeemCodeEntityToService(current)
		reserved.Code = code.Code
		if err := reserveRedeemCodeIdentity(ctx, client, code.Code, reserved); err != nil {
			return err
		}
	}
	up := client.RedeemCode.UpdateOneID(code.ID).
		SetCode(code.Code).
		SetType(code.Type).
		SetValue(code.Value).
		SetStatus(code.Status).
		SetNotes(code.Notes).
		SetValidityDays(code.ValidityDays)

	if code.UsedBy != nil {
		up.SetUsedBy(*code.UsedBy)
	} else {
		up.ClearUsedBy()
	}
	if code.UsedAt != nil {
		up.SetUsedAt(*code.UsedAt)
	} else {
		up.ClearUsedAt()
	}
	if code.GroupID != nil {
		up.SetGroupID(*code.GroupID)
	} else {
		up.ClearGroupID()
	}
	if code.ExpiresAt != nil {
		up.SetExpiresAt(*code.ExpiresAt)
	} else {
		up.ClearExpiresAt()
	}

	updated, err := up.Save(ctx)
	if err != nil {
		if dbent.IsNotFound(err) {
			return service.ErrRedeemCodeNotFound
		}
		return err
	}
	code.CreatedAt = updated.CreatedAt
	if err := syncRedeemCodeIdentity(ctx, client, redeemCodeEntityToService(updated)); err != nil {
		return err
	}
	if current.Code != code.Code {
		_, err = client.ExecContext(ctx, `UPDATE redeem_code_identities SET status = $2, deleted_at = NOW() WHERE code = $1 AND redeem_code_id = $3`, current.Code, service.StatusDeleted, code.ID)
	}
	return err
}

func (r *redeemCodeRepository) UpdateFields(ctx context.Context, id int64, fields service.RedeemCodeUpdateFields) error {
	client := clientFromContext(ctx, r.client)
	if dbent.TxFromContext(ctx) == nil {
		tx, err := client.Tx(ctx)
		if err != nil {
			return err
		}
		txCtx := dbent.NewTxContext(ctx, tx)
		defer func() { _ = tx.Rollback() }()
		if err := r.updateFields(txCtx, tx.Client(), id, fields); err != nil {
			return err
		}
		return tx.Commit()
	}
	return r.updateFields(ctx, client, id, fields)
}

func (r *redeemCodeRepository) updateFields(ctx context.Context, client *dbent.Client, id int64, fields service.RedeemCodeUpdateFields) error {
	code, err := client.RedeemCode.Query().Where(redeemcode.IDEQ(id)).ForUpdate().Only(ctx)
	if err != nil {
		if dbent.IsNotFound(err) {
			return service.ErrRedeemCodeNotFound
		}
		return err
	}
	systemLedger := strings.HasPrefix(code.Type, "admin_") || code.Source == "admin_adjustment"
	if systemLedger && (fields.Code != nil || fields.Status != nil || fields.Type != nil || fields.Value != nil || fields.MaxUses != nil || fields.ValidityDays != nil || fields.ExpiresAt.Set || fields.GroupID.Set) {
		return service.ErrRedeemCodeInvalid
	}
	if code.Source == "payment" && (fields.Code != nil || fields.Status != nil || fields.Type != nil || fields.Value != nil || fields.MaxUses != nil || fields.ValidityDays != nil || fields.ExpiresAt.Set || fields.GroupID.Set) {
		return service.ErrRedeemCodeInvalid
	}
	if fields.TouchesUsedSensitiveFields() && code.UsedCount > 0 {
		return service.ErrRedeemCodeUsed
	}
	typeValue, value, validityDays, groupID := code.Type, code.Value, code.ValidityDays, code.GroupID
	codeValue := code.Code
	if fields.Code != nil {
		codeValue = strings.TrimSpace(*fields.Code)
	}
	if fields.Code != nil && codeValue != code.Code {
		other, err := client.RedeemCode.Query().Where(redeemcode.CodeEQ(codeValue), redeemcode.IDNEQ(id)).Exist(ctx)
		if err != nil {
			return err
		}
		if other {
			return service.ErrRedeemCodeInvalid
		}
	}
	if fields.Type != nil {
		typeValue = *fields.Type
		if typeValue != service.RedeemTypeSubscription {
			groupID = nil
			validityDays = 0
		}
	}
	if fields.Value != nil {
		value = *fields.Value
	}
	if fields.ValidityDays != nil {
		validityDays = *fields.ValidityDays
	}
	if fields.GroupID.Set {
		groupID = fields.GroupID.Value
	}
	if typeValue == service.RedeemTypeInvitation {
		if value != 0 || groupID != nil {
			return service.ErrRedeemCodeInvalid
		}
	} else if (typeValue == service.RedeemTypeBalance || typeValue == service.RedeemTypeConcurrency) && value == 0 {
		return service.ErrRedeemCodeInvalid
	}
	if typeValue == service.RedeemTypeSubscription {
		if groupID == nil || validityDays == 0 {
			return service.ErrRedeemCodeInvalid
		}
		group, err := client.Group.Get(ctx, *groupID)
		if err != nil || group.SubscriptionType != service.SubscriptionTypeSubscription {
			return service.ErrRedeemCodeInvalid
		}
	}
	if fields.MaxUses != nil && *fields.MaxUses < code.UsedCount && *fields.MaxUses != 0 {
		return service.ErrRedeemCodeInvalid
	}
	up := client.RedeemCode.UpdateOneID(id)
	if fields.Code != nil {
		up.SetCode(codeValue)
	}
	if fields.Status != nil {
		up.SetStatus(*fields.Status)
	}
	if fields.Type != nil {
		up.SetType(typeValue)
	}
	if fields.Value != nil || (fields.Type != nil && typeValue == service.RedeemTypeInvitation) {
		up.SetValue(value)
	}
	if fields.MaxUses != nil {
		up.SetMaxUses(*fields.MaxUses)
	}
	if fields.ValidityDays != nil || (fields.Type != nil && typeValue != service.RedeemTypeSubscription) {
		up.SetValidityDays(validityDays)
	}
	if fields.Notes != nil {
		up.SetNotes(*fields.Notes)
	}
	if fields.ExpiresAt.Set {
		if fields.ExpiresAt.Value == nil {
			up.ClearExpiresAt()
		} else {
			up.SetExpiresAt(*fields.ExpiresAt.Value)
		}
	}
	if fields.GroupID.Set || (fields.Type != nil && typeValue != service.RedeemTypeSubscription) {
		if groupID == nil {
			up.ClearGroupID()
		} else {
			up.SetGroupID(*groupID)
		}
	}
	shouldDeriveStatus := fields.Status != nil && (*fields.Status == service.StatusUnused || *fields.Status == service.StatusActive || *fields.Status == service.StatusUsed) ||
		fields.Status == nil && fields.MaxUses != nil && code.Status != service.StatusDisabled && code.Status != service.StatusExpired
	if shouldDeriveStatus {
		maxUses := code.MaxUses
		if fields.MaxUses != nil {
			maxUses = *fields.MaxUses
		}
		usedCount := code.UsedCount
		if maxUses > 0 && usedCount >= maxUses {
			up.SetStatus(service.StatusUsed)
		} else if usedCount > 0 {
			up.SetStatus(service.StatusActive)
		} else if fields.Status != nil && *fields.Status == service.StatusActive {
			up.SetStatus(service.StatusActive)
		} else {
			up.SetStatus(service.StatusUnused)
		}
	}
	updated, err := up.Save(ctx)
	if err != nil {
		return err
	}
	updatedService := redeemCodeEntityToService(updated)
	if codeValue != code.Code {
		if err := reserveRedeemCodeIdentity(ctx, client, codeValue, updatedService); err != nil {
			return err
		}
	}
	if err := syncRedeemCodeIdentity(ctx, client, updatedService); err != nil {
		return err
	}
	if codeValue != code.Code {
		_, err = client.ExecContext(ctx, `UPDATE redeem_code_identities SET status = $2, deleted_at = NOW() WHERE code = $1 AND redeem_code_id = $3`, code.Code, service.StatusDeleted, id)
	}
	return err
}

func (r *redeemCodeRepository) BatchUpdate(ctx context.Context, ids []int64, fields service.RedeemCodeBatchUpdateFields) (int64, error) {
	uniqueIDs := make([]int64, 0, len(ids))
	seen := make(map[int64]struct{}, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		uniqueIDs = append(uniqueIDs, id)
	}
	if len(uniqueIDs) == 0 {
		return 0, nil
	}

	if tx := dbent.TxFromContext(ctx); tx != nil {
		return r.batchUpdate(ctx, tx.Client(), uniqueIDs, fields)
	}

	tx, err := r.client.Tx(ctx)
	if err != nil {
		return 0, err
	}
	txCtx := dbent.NewTxContext(ctx, tx)
	defer func() { _ = tx.Rollback() }()

	updated, err := r.batchUpdate(txCtx, tx.Client(), uniqueIDs, fields)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return updated, nil
}

func (r *redeemCodeRepository) batchUpdate(ctx context.Context, client *dbent.Client, ids []int64, fields service.RedeemCodeBatchUpdateFields) (int64, error) {
	existing, err := client.RedeemCode.Query().Where(redeemcode.IDIn(ids...)).Order(redeemcode.ByID()).ForUpdate().All(ctx)
	if err != nil {
		return 0, err
	}
	if len(existing) != len(ids) {
		return 0, service.ErrRedeemCodeNotFound
	}
	for _, code := range existing {
		systemLedger := strings.HasPrefix(code.Type, "admin_") || code.Source == "admin_adjustment"
		if systemLedger && (fields.Code != nil || fields.Status != nil || fields.Type != nil || fields.Value != nil || fields.MaxUses != nil || fields.ValidityDays != nil || fields.GroupID.Set || fields.ExpiresAt.Set) {
			return 0, service.ErrRedeemCodeInvalid
		}
		if code.Source == "payment" && (fields.Code != nil || fields.Status != nil || fields.Type != nil || fields.Value != nil || fields.MaxUses != nil || fields.ValidityDays != nil || fields.ExpiresAt.Set || fields.GroupID.Set) {
			return 0, service.ErrRedeemCodeInvalid
		}
	}
	for _, code := range existing {
		if err := r.updateFields(ctx, client, code.ID, fields); err != nil {
			return 0, err
		}
	}
	return int64(len(existing)), nil
}

func (r *redeemCodeRepository) Use(ctx context.Context, id, userID int64) error {
	client := clientFromContext(ctx, r.client)
	if dbent.TxFromContext(ctx) == nil {
		tx, err := client.Tx(ctx)
		if err != nil {
			return err
		}
		txCtx := dbent.NewTxContext(ctx, tx)
		defer func() { _ = tx.Rollback() }()
		if err := r.use(txCtx, tx.Client(), id, userID); err != nil {
			return err
		}
		return tx.Commit()
	}
	return r.use(ctx, client, id, userID)
}

func (r *redeemCodeRepository) use(ctx context.Context, client *dbent.Client, id, userID int64) error {
	code, err := client.RedeemCode.Query().Where(redeemcode.IDEQ(id)).ForUpdate().Only(ctx)
	if err != nil {
		if dbent.IsNotFound(err) {
			return service.ErrRedeemCodeNotFound
		}
		return err
	}
	now := time.Now().UTC()
	if code.ExpiresAt != nil && !code.ExpiresAt.After(now) {
		return service.ErrRedeemCodeExpired
	}
	if code.Status != service.StatusUnused && code.Status != service.StatusActive && code.Status != service.StatusUsed {
		return service.ErrRedeemCodeUsed
	}
	if code.Status == service.StatusUsed && (code.MaxUses != 0 || code.UsedCount == 0) {
		return service.ErrRedeemCodeUsed
	}
	if code.MaxUses > 0 && code.UsedCount >= code.MaxUses {
		return service.ErrRedeemCodeUsed
	}
	alreadyUsed, err := client.RedeemCodeRedemption.Query().Where(
		redeemcoderedemption.RedeemCodeIDEQ(id), redeemcoderedemption.UserIDEQ(userID), redeemcoderedemption.ReleasedAtIsNil(),
	).Exist(ctx)
	if err != nil {
		return err
	}
	if alreadyUsed {
		return service.ErrRedeemCodeUsed
	}
	userRow, err := client.User.Get(ctx, userID)
	if err != nil {
		return err
	}
	usedCount := code.UsedCount + 1
	status := service.StatusActive
	if code.MaxUses > 0 && usedCount >= code.MaxUses {
		status = service.StatusUsed
	}
	usedAt := now
	if _, err := client.RedeemCode.UpdateOneID(id).
		SetUsedCount(usedCount).SetStatus(status).SetUsedBy(userID).SetUsedAt(usedAt).Save(ctx); err != nil {
		return err
	}
	groupName := ""
	if code.GroupID != nil {
		group, groupErr := client.Group.Get(ctx, *code.GroupID)
		if groupErr == nil {
			groupName = group.Name
		}
	}
	if _, err := client.RedeemCodeRedemption.Create().SetRedeemCodeID(id).SetCode(code.Code).
		SetNotes(derefString(code.Notes)).SetNillableCodeCreatedAt(nonZeroTimePtr(code.CreatedAt)).
		SetNillableExpiresAt(code.ExpiresAt).SetGroupName(groupName).SetUserID(userID).SetUserEmail(userRow.Email).
		SetRedeemedAt(now).SetType(code.Type).SetValue(code.Value).
		SetNillableGroupID(code.GroupID).SetValidityDays(code.ValidityDays).
		SetSource(normalizeRedeemCodeSource(code.Source, "redeem")).Save(ctx); err != nil {
		return err
	}
	codeSnapshot := redeemCodeEntityToService(code)
	codeSnapshot.UsedCount = usedCount
	codeSnapshot.Status = status
	codeSnapshot.UsedBy = &userID
	codeSnapshot.UsedAt = &usedAt
	return syncRedeemCodeIdentity(ctx, client, codeSnapshot)
}

func (r *redeemCodeRepository) RestoreInvitationUse(ctx context.Context, redeemCodeID, userID int64) error {
	client := clientFromContext(ctx, r.client)
	if dbent.TxFromContext(ctx) != nil {
		return r.restoreInvitationUse(ctx, client, redeemCodeID, userID)
	}
	tx, err := client.Tx(ctx)
	if err != nil {
		return err
	}
	txCtx := dbent.NewTxContext(ctx, tx)
	defer func() { _ = tx.Rollback() }()
	if err := r.restoreInvitationUse(txCtx, tx.Client(), redeemCodeID, userID); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *redeemCodeRepository) restoreInvitationUse(ctx context.Context, client *dbent.Client, redeemCodeID, userID int64) error {
	codeQuery := client.RedeemCode.Query().Where(redeemcode.IDEQ(redeemCodeID))
	var (
		code *dbent.RedeemCode
		err  error
	)
	if client.Driver().Dialect() == dialect.Postgres {
		code, err = codeQuery.ForUpdate().Only(ctx)
	} else {
		// SQLite has no row-lock syntax. The caller still runs inside the
		// surrounding transaction, so use the portable query form for unit fixtures.
		code, err = codeQuery.Only(ctx)
	}
	if err != nil {
		if dbent.IsNotFound(err) {
			return r.restoreDeletedInvitationUse(ctx, client, redeemCodeID, userID)
		}
		return err
	}
	if code.Type != service.RedeemTypeInvitation {
		return nil
	}
	redemptionQuery := client.RedeemCodeRedemption.Query().Where(
		redeemcoderedemption.RedeemCodeIDEQ(redeemCodeID),
		redeemcoderedemption.UserIDEQ(userID),
		redeemcoderedemption.ReleasedAtIsNil(),
	)
	var redemption *dbent.RedeemCodeRedemption
	if client.Driver().Dialect() == dialect.Postgres {
		redemption, err = redemptionQuery.ForUpdate().Only(ctx)
	} else {
		redemption, err = redemptionQuery.Only(ctx)
	}
	if err != nil {
		if dbent.IsNotFound(err) {
			return nil
		}
		return err
	}
	if _, err := client.RedeemCodeRedemption.UpdateOneID(redemption.ID).SetReleasedAt(time.Now().UTC()).Save(ctx); err != nil {
		return err
	}
	remaining := code.UsedCount - 1
	if remaining < 0 {
		remaining = 0
	}
	status := code.Status
	if code.Status != service.StatusDisabled && code.Status != service.StatusExpired {
		status = service.StatusUnused
		if code.MaxUses > 0 && remaining >= code.MaxUses {
			status = service.StatusUsed
		} else if remaining > 0 {
			status = service.StatusActive
		}
	}
	update := client.RedeemCode.UpdateOneID(redeemCodeID).SetUsedCount(remaining).SetStatus(status)
	if code.UsedBy != nil && *code.UsedBy == userID {
		remainingUse, err := client.RedeemCodeRedemption.Query().
			Where(redeemcoderedemption.RedeemCodeIDEQ(redeemCodeID), redeemcoderedemption.ReleasedAtIsNil(), redeemcoderedemption.UserIDNotNil()).
			Order(redeemcoderedemption.ByRedeemedAt(entsql.OrderAsc()), redeemcoderedemption.ByID(entsql.OrderAsc())).
			First(ctx)
		if err != nil && !dbent.IsNotFound(err) {
			return err
		}
		if dbent.IsNotFound(err) {
			update.ClearUsedBy().ClearUsedAt()
		} else {
			update.SetUsedBy(*remainingUse.UserID).SetUsedAt(remainingUse.RedeemedAt)
		}
	}
	updated, err := update.Save(ctx)
	if err != nil {
		return err
	}
	return syncRedeemCodeIdentity(ctx, client, redeemCodeEntityToService(updated))
}

func (r *redeemCodeRepository) restoreDeletedInvitationUse(ctx context.Context, client *dbent.Client, redeemCodeID, userID int64) error {
	redemptionQuery := client.RedeemCodeRedemption.Query().Where(
		redeemcoderedemption.RedeemCodeIDEQ(redeemCodeID),
		redeemcoderedemption.UserIDEQ(userID),
		redeemcoderedemption.TypeEQ(service.RedeemTypeInvitation),
		redeemcoderedemption.ReleasedAtIsNil(),
	)
	var (
		redemption *dbent.RedeemCodeRedemption
		err        error
	)
	if client.Driver().Dialect() == dialect.Postgres {
		redemption, err = redemptionQuery.ForUpdate().First(ctx)
	} else {
		redemption, err = redemptionQuery.First(ctx)
	}
	if err != nil {
		if dbent.IsNotFound(err) {
			return nil
		}
		return err
	}
	if _, err := client.RedeemCodeRedemption.UpdateOneID(redemption.ID).SetReleasedAt(time.Now().UTC()).Save(ctx); err != nil {
		return err
	}
	code, err := loadRedeemCodeIdentity(ctx, client, redemption.Code)
	if err != nil {
		return err
	}
	remaining := code.UsedCount - 1
	if remaining < 0 {
		remaining = 0
	}
	_, err = client.ExecContext(ctx, `
		UPDATE redeem_code_identities SET used_count = $2, used_by = NULL,
			status = $3 WHERE code = $1 AND deleted_at IS NOT NULL`,
		redemption.Code, remaining, service.StatusDeleted)
	return err
}

func (r *redeemCodeRepository) ListRedemptionsByCode(ctx context.Context, redeemCodeID int64, params pagination.PaginationParams) ([]service.RedeemCodeRedemption, *pagination.PaginationResult, error) {
	query := r.client.RedeemCodeRedemption.Query().Where(redeemcoderedemption.RedeemCodeIDEQ(redeemCodeID))
	total, err := query.Count(ctx)
	if err != nil {
		return nil, nil, err
	}
	rows, err := query.Order(redeemcoderedemption.ByRedeemedAt(entsql.OrderDesc()), redeemcoderedemption.ByID(entsql.OrderDesc())).
		Offset(params.Offset()).Limit(params.Limit()).All(ctx)
	if err != nil {
		return nil, nil, err
	}
	out := make([]service.RedeemCodeRedemption, 0, len(rows))
	for _, row := range rows {
		out = append(out, service.RedeemCodeRedemption{ID: row.ID, RedeemCodeID: row.RedeemCodeID,
			Code: row.Code, Notes: row.Notes, CodeCreatedAt: row.CodeCreatedAt, ExpiresAt: row.ExpiresAt, GroupName: row.GroupName,
			UserID: row.UserID, UserEmail: row.UserEmail, RedeemedAt: row.RedeemedAt,
			ReleasedAt: row.ReleasedAt, Type: row.Type, Value: row.Value,
			GroupID: row.GroupID, ValidityDays: row.ValidityDays, Source: row.Source})
	}
	return out, paginationResultFromTotal(int64(total), params), nil
}

func (r *redeemCodeRepository) ListByUser(ctx context.Context, userID int64, limit int) ([]service.RedeemCode, error) {
	if limit <= 0 {
		limit = 10
	}
	codes, _, err := r.ListByUserPaginated(ctx, userID, pagination.PaginationParams{Page: 1, PageSize: limit}, "")
	return codes, err
}

// ListByUserPaginated returns paginated balance/concurrency history for a user.
// Supports optional type filter (e.g. "balance", "admin_balance", "concurrency", "admin_concurrency", "subscription").
func (r *redeemCodeRepository) ListByUserPaginated(ctx context.Context, userID int64, params pagination.PaginationParams, codeType string) ([]service.RedeemCode, *pagination.PaginationResult, error) {
	client := clientFromContext(ctx, r.client)
	ledgerQuery := client.RedeemCodeRedemption.Query().Where(redeemcoderedemption.UserIDEQ(userID), redeemcoderedemption.ReleasedAtIsNil())
	if codeType != "" {
		ledgerQuery = ledgerQuery.Where(redeemcoderedemption.TypeEQ(codeType))
	}
	ledgerTotal, err := ledgerQuery.Count(ctx)
	if err != nil {
		return nil, nil, err
	}
	legacyIDs, err := legacyRedeemCodeIDs(ctx, client, userID, codeType)
	if err != nil {
		return nil, nil, err
	}
	legacyTotal := len(legacyIDs)
	window := params.Offset() + params.Limit()
	if window < params.Limit() {
		window = params.Limit()
	}
	ledgerRows, err := ledgerQuery.
		Order(redeemcoderedemption.ByRedeemedAt(entsql.OrderDesc()), redeemcoderedemption.ByID(entsql.OrderDesc())).
		Limit(window).All(ctx)
	if err != nil {
		return nil, nil, err
	}
	var legacyCodes []*dbent.RedeemCode
	if len(legacyIDs) > 0 {
		legacyCodes, err = client.RedeemCode.Query().Where(redeemcode.IDIn(legacyIDs...)).WithGroup().Order(redeemcode.ByUsedAt(entsql.OrderDesc()), redeemcode.ByID(entsql.OrderDesc())).Limit(window).All(ctx)
		if err != nil {
			return nil, nil, err
		}
	}

	out := make([]service.RedeemCode, 0, len(ledgerRows)+len(legacyCodes))
	for _, row := range ledgerRows {
		item := service.RedeemCode{
			ID: row.RedeemCodeID, Code: row.Code, Type: row.Type, Value: row.Value,
			Status: service.StatusUsed, UsedBy: row.UserID, UsedAt: &row.RedeemedAt,
			CreatedAt: row.RedeemedAt, ExpiresAt: row.ExpiresAt, Notes: row.Notes, GroupID: row.GroupID,
			ValidityDays: row.ValidityDays, MaxUses: 1, Source: row.Source,
			RedemptionID: row.ID, UserEmail: row.UserEmail,
		}
		if row.CodeCreatedAt != nil {
			item.CreatedAt = *row.CodeCreatedAt
		}
		if row.GroupID != nil {
			item.Group = &service.Group{ID: *row.GroupID, Name: row.GroupName}
		}
		out = append(out, item)
	}
	for _, code := range legacyCodes {
		item := redeemCodeEntityToService(code)
		out = append(out, *item)
	}
	sort.SliceStable(out, func(i, j int) bool {
		li, lj := out[i].CreatedAt, out[j].CreatedAt
		if out[i].UsedAt != nil {
			li = *out[i].UsedAt
		}
		if out[j].UsedAt != nil {
			lj = *out[j].UsedAt
		}
		if li.Equal(lj) {
			return out[i].ID > out[j].ID
		}
		return li.After(lj)
	})
	total := int64(ledgerTotal + legacyTotal)
	start := params.Offset()
	if start > len(out) {
		start = len(out)
	}
	end := start + params.Limit()
	if end > len(out) {
		end = len(out)
	}
	return out[start:end], paginationResultFromTotal(total, params), nil
}

// SumPositiveBalanceByUser returns total recharged amount (sum of value > 0 where type is balance/admin_balance).
func (r *redeemCodeRepository) SumPositiveBalanceByUser(ctx context.Context, userID int64) (result float64, resultErr error) {
	client := clientFromContext(ctx, r.client)
	var ledger []struct {
		Sum float64 `json:"sum"`
	}
	if err := client.RedeemCodeRedemption.Query().Where(
		redeemcoderedemption.UserIDEQ(userID), redeemcoderedemption.ReleasedAtIsNil(),
		redeemcoderedemption.ValueGT(0), redeemcoderedemption.TypeIn("balance", "admin_balance"),
	).Aggregate(dbent.As(dbent.Sum(redeemcoderedemption.FieldValue), "sum")).Scan(ctx, &ledger); err != nil {
		return 0, err
	}
	var total float64
	if len(ledger) > 0 {
		total = ledger[0].Sum
	}
	legacyRows, err := client.QueryContext(ctx, `
		SELECT COALESCE(SUM(rc.value), 0)
		FROM redeem_codes rc
		WHERE rc.used_by = $1 AND rc.value > 0 AND rc.type IN ('balance', 'admin_balance')
		  AND NOT EXISTS (SELECT 1 FROM redeem_code_redemptions r WHERE r.redeem_code_id = rc.id)`, userID)
	if err != nil {
		return 0, err
	}
	defer func() {
		if closeErr := legacyRows.Close(); resultErr == nil && closeErr != nil {
			resultErr = closeErr
		}
	}()
	if legacyRows.Next() {
		var legacyTotal float64
		if err := legacyRows.Scan(&legacyTotal); err != nil {
			return 0, err
		}
		total += legacyTotal
	}
	if err := legacyRows.Err(); err != nil {
		return 0, err
	}
	return total, nil
}

func legacyRedeemCodeIDs(ctx context.Context, client *dbent.Client, userID int64, codeType string) ([]int64, error) {
	query := `SELECT rc.id FROM redeem_codes rc WHERE rc.used_by = $1 AND NOT EXISTS (SELECT 1 FROM redeem_code_redemptions r WHERE r.redeem_code_id = rc.id)`
	args := []any{userID}
	if codeType != "" {
		query += ` AND rc.type = $2`
		args = append(args, codeType)
	}
	rows, err := client.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	ids := make([]int64, 0)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return ids, nil
}

func redeemCodeEntityToService(m *dbent.RedeemCode) *service.RedeemCode {
	if m == nil {
		return nil
	}
	out := &service.RedeemCode{
		ID:              m.ID,
		Code:            m.Code,
		Type:            m.Type,
		Value:           m.Value,
		Status:          m.Status,
		UsedBy:          m.UsedBy,
		UsedAt:          m.UsedAt,
		Notes:           derefString(m.Notes),
		CreatedAt:       m.CreatedAt,
		ExpiresAt:       m.ExpiresAt,
		GroupID:         m.GroupID,
		ValidityDays:    m.ValidityDays,
		MaxUses:         m.MaxUses,
		UsedCount:       m.UsedCount,
		Source:          m.Source,
		CreatedByUserID: m.CreatedByUserID,
	}
	if m.Edges.User != nil {
		out.User = userEntityToService(m.Edges.User)
	}
	if m.Edges.Group != nil {
		out.Group = groupEntityToService(m.Edges.Group)
	}
	return out
}

func redeemCodeEntitiesToService(models []*dbent.RedeemCode) []service.RedeemCode {
	out := make([]service.RedeemCode, 0, len(models))
	for i := range models {
		if s := redeemCodeEntityToService(models[i]); s != nil {
			out = append(out, *s)
		}
	}
	return out
}

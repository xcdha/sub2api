package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
)

var (
	ErrRedeemCodeNotFound  = infraerrors.NotFound("REDEEM_CODE_NOT_FOUND", "redeem code not found")
	ErrRedeemCodeUsed      = infraerrors.Conflict("REDEEM_CODE_USED", "redeem code already used")
	ErrRedeemCodeExpired   = infraerrors.Conflict("REDEEM_CODE_EXPIRED", "redeem code expired")
	ErrInsufficientBalance = infraerrors.BadRequest("INSUFFICIENT_BALANCE", "insufficient balance")
	ErrRedeemRateLimited   = infraerrors.TooManyRequests("REDEEM_RATE_LIMITED", "too many failed attempts, please try again later")
	ErrRedeemCodeLocked    = infraerrors.Conflict("REDEEM_CODE_LOCKED", "redeem code is being processed, please try again")
	ErrRedeemCodeInvalid   = infraerrors.BadRequest("REDEEM_CODE_INVALID", "invalid redeem code configuration")
)

const (
	redeemMaxFailedAttempts = 30
	redeemLockDuration      = 10 * time.Second // 锁超时时间，防止死锁
)

type redeemRateLimitPolicy uint8

const (
	enforceRedeemRateLimit redeemRateLimitPolicy = iota
	bypassRedeemRateLimit
)

type ctxKeySkipRedeemAffiliate struct{}
type ctxKeyRedeemActorID struct{}

func ContextWithRedeemActorID(ctx context.Context, actorID int64) context.Context {
	if actorID <= 0 {
		return ctx
	}
	return context.WithValue(ctx, ctxKeyRedeemActorID{}, actorID)
}

func RedeemActorIDFromContext(ctx context.Context) *int64 {
	actorID, ok := ctx.Value(ctxKeyRedeemActorID{}).(int64)
	if !ok || actorID <= 0 {
		return nil
	}
	return &actorID
}

// ContextSkipRedeemAffiliate returns a context that suppresses the redeem-level
// affiliate rebate. Used by payment fulfillment which handles rebate separately
// via applyAffiliateRebateForOrder (with audit-log deduplication).
func ContextSkipRedeemAffiliate(ctx context.Context) context.Context {
	return context.WithValue(ctx, ctxKeySkipRedeemAffiliate{}, true)
}

// RedeemCache defines cache operations for redeem service
type RedeemCache interface {
	GetRedeemAttemptCount(ctx context.Context, userID int64) (int, error)
	IncrementRedeemAttemptCount(ctx context.Context, userID int64) error

	AcquireRedeemLock(ctx context.Context, code string, ttl time.Duration) (bool, error)
	ReleaseRedeemLock(ctx context.Context, code string) error
}

type RedeemCodeRepository interface {
	Create(ctx context.Context, code *RedeemCode) error
	CreateBatch(ctx context.Context, codes []RedeemCode) error
	GetByID(ctx context.Context, id int64) (*RedeemCode, error)
	GetByCode(ctx context.Context, code string) (*RedeemCode, error)
	Update(ctx context.Context, code *RedeemCode) error
	BatchUpdate(ctx context.Context, ids []int64, fields RedeemCodeBatchUpdateFields) (int64, error)
	Delete(ctx context.Context, id int64) error
	Use(ctx context.Context, id, userID int64) error

	List(ctx context.Context, params pagination.PaginationParams) ([]RedeemCode, *pagination.PaginationResult, error)
	ListWithFilters(ctx context.Context, params pagination.PaginationParams, codeType, status, search string) ([]RedeemCode, *pagination.PaginationResult, error)
	ListByUser(ctx context.Context, userID int64, limit int) ([]RedeemCode, error)
	// ListByUserPaginated returns paginated balance/concurrency history for a specific user.
	// codeType filter is optional - pass empty string to return all types.
	ListByUserPaginated(ctx context.Context, userID int64, params pagination.PaginationParams, codeType string) ([]RedeemCode, *pagination.PaginationResult, error)
	// SumPositiveBalanceByUser returns the total recharged amount (sum of positive balance values) for a user.
	SumPositiveBalanceByUser(ctx context.Context, userID int64) (float64, error)
}

// GenerateCodesRequest 生成兑换码请求
type GenerateCodesRequest struct {
	Count           int     `json:"count"`
	Value           float64 `json:"value"`
	Type            string  `json:"type"`
	MaxUses         *int    `json:"max_uses"`
	GroupID         *int64  `json:"group_id"`
	ValidityDays    int     `json:"validity_days"`
	Source          string  `json:"source"`
	CreatedByUserID *int64  `json:"created_by_user_id"`
}

// RedeemCodeResponse 兑换码响应
type RedeemCodeResponse struct {
	Code      string    `json:"code"`
	Value     float64   `json:"value"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type RedeemCodeRedemption struct {
	ID            int64
	RedeemCodeID  int64
	Code          string
	Notes         string
	CodeCreatedAt *time.Time
	ExpiresAt     *time.Time
	GroupName     string
	UserID        *int64
	UserEmail     string
	RedeemedAt    time.Time
	ReleasedAt    *time.Time
	Type          string
	Value         float64
	GroupID       *int64
	ValidityDays  int
	Source        string
}

type NullableTimeUpdate struct {
	Set   bool
	Value *time.Time
}

type NullableInt64Update struct {
	Set   bool
	Value *int64
}

type RedeemCodeUpdateFields struct {
	Code         *string
	Notes        *string
	Status       *string
	Type         *string
	Value        *float64
	MaxUses      *int
	ValidityDays *int
	ExpiresAt    NullableTimeUpdate
	GroupID      NullableInt64Update
}

type RedeemCodeBatchUpdateFields = RedeemCodeUpdateFields

func (f RedeemCodeUpdateFields) HasChanges() bool {
	return f.Code != nil || f.Notes != nil || f.Status != nil || f.Type != nil || f.Value != nil || f.MaxUses != nil || f.ValidityDays != nil ||
		f.ExpiresAt.Set || f.GroupID.Set
}

func (f RedeemCodeUpdateFields) TouchesUsedSensitiveFields() bool {
	return f.Code != nil
}

type RedeemCodeBatchUpdateInput struct {
	IDs    []int64
	Fields RedeemCodeBatchUpdateFields
}

type RedeemCodeBatchUpdateResult struct {
	Updated int64 `json:"updated"`
}

// RedeemService 兑换码服务
type RedeemService struct {
	redeemRepo           RedeemCodeRepository
	userRepo             UserRepository
	redeemUserRepo       RedeemUserAdjustmentRepository
	subscriptionService  *SubscriptionService
	cache                RedeemCache
	billingCacheService  *BillingCacheService
	entClient            *dbent.Client
	authCacheInvalidator APIKeyAuthCacheInvalidator
	affiliateService     *AffiliateService
}

// NewRedeemService 创建兑换码服务实例
func NewRedeemService(
	redeemRepo RedeemCodeRepository,
	userRepo UserRepository,
	subscriptionService *SubscriptionService,
	cache RedeemCache,
	billingCacheService *BillingCacheService,
	entClient *dbent.Client,
	authCacheInvalidator APIKeyAuthCacheInvalidator,
	affiliateService *AffiliateService,
) *RedeemService {
	redeemUserRepo, _ := userRepo.(RedeemUserAdjustmentRepository)
	return &RedeemService{
		redeemRepo:           redeemRepo,
		userRepo:             userRepo,
		redeemUserRepo:       redeemUserRepo,
		subscriptionService:  subscriptionService,
		cache:                cache,
		billingCacheService:  billingCacheService,
		entClient:            entClient,
		authCacheInvalidator: authCacheInvalidator,
		affiliateService:     affiliateService,
	}
}

func redeemCodeSource(source, fallback string) string {
	if strings.TrimSpace(source) == "" {
		return fallback
	}
	return strings.TrimSpace(source)
}

// GenerateRandomCode 生成随机兑换码
func (s *RedeemService) GenerateRandomCode() (string, error) {
	// 生成16字节随机数据
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("generate random bytes: %w", err)
	}

	// 转换为十六进制字符串
	code := hex.EncodeToString(bytes)

	// 格式化为 XXXX-XXXX-XXXX-XXXX 格式
	parts := []string{
		strings.ToUpper(code[0:8]),
		strings.ToUpper(code[8:16]),
		strings.ToUpper(code[16:24]),
		strings.ToUpper(code[24:32]),
	}

	return strings.Join(parts, "-"), nil
}

// GenerateCodes 批量生成兑换码
func (s *RedeemService) GenerateCodes(ctx context.Context, req GenerateCodesRequest) ([]RedeemCode, error) {
	if req.Count <= 0 {
		return nil, errors.New("count must be greater than 0")
	}
	codeType := req.Type
	if codeType == "" {
		codeType = RedeemTypeBalance
	}
	switch codeType {
	case RedeemTypeBalance, RedeemTypeConcurrency, RedeemTypeSubscription, RedeemTypeInvitation:
	default:
		return nil, errors.New("unsupported redeem code type")
	}

	maxUses := 1
	if req.MaxUses != nil {
		maxUses = *req.MaxUses
	}
	if maxUses < 0 {
		return nil, errors.New("max_uses must not be negative")
	}
	if codeType == RedeemTypeInvitation && maxUses != 1 {
		return nil, errors.New("invitation codes must have max_uses=1")
	}
	if (codeType == RedeemTypeBalance || codeType == RedeemTypeConcurrency) && req.Value == 0 {
		return nil, errors.New("value must not be zero")
	}
	if codeType == RedeemTypeSubscription && (req.GroupID == nil || req.ValidityDays == 0) {
		return nil, errors.New("subscription codes require group_id and validity_days")
	}

	if req.Count > 1000 {
		return nil, errors.New("cannot generate more than 1000 codes at once")
	}

	// 邀请码类型的 value 设为 0
	value := req.Value
	if codeType == RedeemTypeInvitation {
		value = 0
	}

	codes := make([]RedeemCode, 0, req.Count)
	for i := 0; i < req.Count; i++ {
		code, err := s.GenerateRandomCode()
		if err != nil {
			return nil, fmt.Errorf("generate code: %w", err)
		}

		codes = append(codes, RedeemCode{
			Code:            code,
			Type:            codeType,
			Value:           value,
			Status:          StatusUnused,
			MaxUses:         maxUses,
			Source:          redeemCodeSource(req.Source, "admin_generated"),
			CreatedByUserID: req.CreatedByUserID,
			GroupID:         req.GroupID,
			ValidityDays:    req.ValidityDays,
		})
	}

	// 批量插入
	if err := s.redeemRepo.CreateBatch(ctx, codes); err != nil {
		return nil, fmt.Errorf("create batch codes: %w", err)
	}

	return codes, nil
}

// CreateCode creates a redeem code with caller-provided code value.
// It is primarily used by admin integrations that require an external order ID
// to be mapped to a deterministic redeem code.
func (s *RedeemService) CreateCode(ctx context.Context, code *RedeemCode) error {
	if code == nil {
		return errors.New("redeem code is required")
	}
	code.Code = strings.TrimSpace(code.Code)
	if code.Code == "" {
		return errors.New("code is required")
	}
	if code.Type == "" {
		code.Type = RedeemTypeBalance
	}
	if code.MaxUses == 0 && code.Source != "admin_generated" {
		code.MaxUses = 1
	}
	if code.Type == RedeemTypeInvitation {
		if code.MaxUses != 1 {
			return errors.New("invitation codes must have max_uses=1")
		}
		code.Value = 0
		code.GroupID = nil
	}
	if code.Type == RedeemTypeSubscription && (code.GroupID == nil || code.ValidityDays == 0) {
		return infraerrors.BadRequest("REDEEM_CODE_SUBSCRIPTION_FIELDS_REQUIRED", "subscription code requires group_id and non-zero validity_days")
	}
	if code.MaxUses < 0 {
		return errors.New("max_uses must not be negative")
	}
	if code.Source == "" {
		code.Source = "external"
	}
	if (code.Type == RedeemTypeBalance || code.Type == RedeemTypeConcurrency) && code.Value == 0 {
		return errors.New("value must not be zero")
	}
	if code.Status == "" {
		code.Status = StatusUnused
	}
	if code.IsExpired() {
		return ErrRedeemCodeExpired
	}

	if err := s.redeemRepo.Create(ctx, code); err != nil {
		return fmt.Errorf("create redeem code: %w", err)
	}
	return nil
}

func (s *RedeemService) BatchUpdate(ctx context.Context, input *RedeemCodeBatchUpdateInput) (*RedeemCodeBatchUpdateResult, error) {
	if input == nil {
		return nil, infraerrors.BadRequest("REDEEM_CODE_BATCH_UPDATE_INVALID", "batch update input is required")
	}
	if len(input.IDs) == 0 {
		return nil, infraerrors.BadRequest("REDEEM_CODE_BATCH_UPDATE_IDS_REQUIRED", "ids are required")
	}
	if !input.Fields.HasChanges() {
		return nil, infraerrors.BadRequest("REDEEM_CODE_BATCH_UPDATE_EMPTY", "at least one field must be selected")
	}
	if input.Fields.Code != nil {
		return nil, infraerrors.BadRequest("REDEEM_CODE_BATCH_UPDATE_FIELD_UNSUPPORTED", "code edits are single-record only; deletion uses the delete endpoint")
	}

	ids := make([]int64, 0, len(input.IDs))
	seen := make(map[int64]struct{}, len(input.IDs))
	for _, id := range input.IDs {
		if id <= 0 {
			return nil, infraerrors.BadRequest("REDEEM_CODE_BATCH_UPDATE_INVALID_ID", "ids must be positive")
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return nil, infraerrors.BadRequest("REDEEM_CODE_BATCH_UPDATE_IDS_REQUIRED", "ids are required")
	}

	if err := validateRedeemCodeUpdateFields(input.Fields); err != nil {
		return nil, err
	}
	if input.Fields.ExpiresAt.Set && input.Fields.ExpiresAt.Value != nil {
		expiresAt := input.Fields.ExpiresAt.Value.UTC()
		if !expiresAt.After(time.Now().UTC()) {
			return nil, infraerrors.BadRequest("REDEEM_CODE_EXPIRES_AT_INVALID", "expires_at must be in the future")
		}
		input.Fields.ExpiresAt.Value = &expiresAt
	}
	if input.Fields.GroupID.Set && input.Fields.GroupID.Value != nil && *input.Fields.GroupID.Value <= 0 {
		return nil, infraerrors.BadRequest("REDEEM_CODE_GROUP_ID_INVALID", "group_id must be positive")
	}
	if input.Fields.Type != nil && *input.Fields.Type == RedeemTypeSubscription && !input.Fields.GroupID.Set {
		return nil, infraerrors.BadRequest("REDEEM_CODE_GROUP_ID_REQUIRED", "subscription codes require a group_id")
	}
	if input.Fields.Type != nil && *input.Fields.Type != RedeemTypeSubscription && !input.Fields.GroupID.Set {
		input.Fields.GroupID = NullableInt64Update{Set: true}
	}
	if input.Fields.Type != nil && *input.Fields.Type == RedeemTypeInvitation {
		zero := 0.0
		maxUses := 1
		input.Fields.Value = &zero
		input.Fields.MaxUses = &maxUses
	}

	updated, err := s.redeemRepo.BatchUpdate(ctx, ids, input.Fields)
	if err != nil {
		return nil, err
	}
	return &RedeemCodeBatchUpdateResult{Updated: updated}, nil
}

// checkRedeemRateLimit 检查用户兑换错误次数是否超限
func (s *RedeemService) checkRedeemRateLimit(ctx context.Context, userID int64) error {
	if s.cache == nil {
		return nil
	}

	count, err := s.cache.GetRedeemAttemptCount(ctx, userID)
	if err != nil {
		// Redis 出错时不阻止用户操作
		return nil
	}

	if count >= redeemMaxFailedAttempts {
		return ErrRedeemRateLimited
	}

	return nil
}

// incrementRedeemErrorCount 增加用户兑换错误计数
func (s *RedeemService) incrementRedeemErrorCount(ctx context.Context, userID int64) {
	if s.cache == nil {
		return
	}

	_ = s.cache.IncrementRedeemAttemptCount(ctx, userID)
}

// acquireRedeemLock 尝试获取兑换码的分布式锁
// 返回 true 表示获取成功，false 表示锁已被占用
func (s *RedeemService) acquireRedeemLock(ctx context.Context, code string) bool {
	if s.cache == nil {
		return true // 无 Redis 时降级为不加锁
	}

	ok, err := s.cache.AcquireRedeemLock(ctx, code, redeemLockDuration)
	if err != nil {
		// Redis 出错时不阻止操作，依赖数据库层面的状态检查
		return true
	}
	return ok
}

// releaseRedeemLock 释放兑换码的分布式锁
func (s *RedeemService) releaseRedeemLock(ctx context.Context, code string) {
	if s.cache == nil {
		return
	}

	_ = s.cache.ReleaseRedeemLock(ctx, code)
}

func unsupportedRedeemTypeError(codeType string) error {
	if codeType == RedeemTypeInvitation {
		return infraerrors.BadRequest("REDEEM_CODE_UNSUPPORTED_TYPE", "invitation codes can only be used during registration")
	}
	return infraerrors.BadRequest("REDEEM_CODE_UNSUPPORTED_TYPE", fmt.Sprintf("unsupported redeem type: %s", codeType))
}

// Redeem 使用兑换码
func (s *RedeemService) Redeem(ctx context.Context, userID int64, code string) (*RedeemCode, error) {
	return s.redeem(ctx, userID, code, enforceRedeemRateLimit)
}

// redeemForPaymentFulfillment is restricted to trusted payment fulfillment.
// Payment retries must not be blocked by, or contribute to, a user's public
// redeem failure counter. All code validation and transactional updates remain
// identical to the public redemption path.
func (s *RedeemService) redeemForPaymentFulfillment(ctx context.Context, userID int64, code string) (*RedeemCode, error) {
	return s.redeem(ContextSkipRedeemAffiliate(ctx), userID, code, bypassRedeemRateLimit)
}

// RedeemForAdminFulfillment is restricted to trusted admin fulfillment.
// Admin retries must not be blocked by, or contribute to, a user's public
// redeem failure counter. Unlike payment fulfillment, the normal redeem-level
// affiliate rebate remains enabled.
func (s *RedeemService) RedeemForAdminFulfillment(ctx context.Context, userID int64, code string) (*RedeemCode, error) {
	return s.redeem(ctx, userID, code, bypassRedeemRateLimit)
}

func (s *RedeemService) redeem(ctx context.Context, userID int64, code string, rateLimitPolicy redeemRateLimitPolicy) (*RedeemCode, error) {
	if rateLimitPolicy == enforceRedeemRateLimit {
		if err := s.checkRedeemRateLimit(ctx, userID); err != nil {
			return nil, err
		}
	}

	// 获取分布式锁，防止同一兑换码并发使用
	if !s.acquireRedeemLock(ctx, code) {
		return nil, ErrRedeemCodeLocked
	}
	defer s.releaseRedeemLock(ctx, code)

	// 查找兑换码
	redeemCode, err := s.redeemRepo.GetByCode(ctx, code)
	if err != nil {
		if errors.Is(err, ErrRedeemCodeNotFound) {
			if rateLimitPolicy == enforceRedeemRateLimit {
				s.incrementRedeemErrorCount(ctx, userID)
			}
			return nil, ErrRedeemCodeNotFound
		}
		return nil, fmt.Errorf("get redeem code: %w", err)
	}

	// 检查兑换码状态和码本身的过期时间
	if redeemCode.IsExpired() {
		if rateLimitPolicy == enforceRedeemRateLimit {
			s.incrementRedeemErrorCount(ctx, userID)
		}
		return nil, ErrRedeemCodeExpired
	}
	if !redeemCode.CanUse() {
		if rateLimitPolicy == enforceRedeemRateLimit {
			s.incrementRedeemErrorCount(ctx, userID)
		}
		return nil, ErrRedeemCodeUsed
	}

	// 验证兑换码类型的前置条件。邀请码属于注册流程，不能通过普通兑换接口使用。
	switch redeemCode.Type {
	case RedeemTypeBalance, RedeemTypeConcurrency:
	case RedeemTypeSubscription:
		if redeemCode.GroupID == nil {
			return nil, infraerrors.BadRequest("REDEEM_CODE_INVALID", "invalid subscription redeem code: missing group_id")
		}
	default:
		return nil, unsupportedRedeemTypeError(redeemCode.Type)
	}

	// 获取用户信息
	_, err = s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}

	// 使用数据库事务保证兑换码标记与权益发放的原子性
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// 将事务放入 context，使 repository 方法能够使用同一事务
	txCtx := dbent.NewTxContext(ctx, tx)

	// 【关键】先标记兑换码为已使用，确保并发安全
	// 利用数据库乐观锁（WHERE status = 'unused'）保证原子性
	if err := s.redeemRepo.Use(txCtx, redeemCode.ID, userID); err != nil {
		if errors.Is(err, ErrRedeemCodeExpired) {
			return nil, ErrRedeemCodeExpired
		}
		if errors.Is(err, ErrRedeemCodeNotFound) || errors.Is(err, ErrRedeemCodeUsed) {
			return nil, ErrRedeemCodeUsed
		}
		return nil, fmt.Errorf("mark code as used: %w", err)
	}
	// Use locks and claims the row inside this transaction; reread its canonical fields before granting value.
	redeemCode, err = s.redeemRepo.GetByID(txCtx, redeemCode.ID)
	if err != nil {
		return nil, fmt.Errorf("reload claimed redeem code: %w", err)
	}
	if redeemCode.Code != code {
		return nil, ErrRedeemCodeNotFound
	}

	// 执行兑换逻辑（兑换码已被锁定，此时可安全操作）
	switch redeemCode.Type {
	case RedeemTypeBalance:
		amount := redeemCode.Value
		if amount < 0 {
			if s.redeemUserRepo == nil {
				return nil, errors.New("user repository does not support atomic redeem balance adjustments")
			}
			if err := s.redeemUserRepo.ApplyRedeemBalanceAdjustment(txCtx, userID, amount); err != nil {
				return nil, fmt.Errorf("update user balance: %w", err)
			}
		} else if err := s.userRepo.UpdateBalance(txCtx, userID, amount); err != nil {
			return nil, fmt.Errorf("update user balance: %w", err)
		}

	case RedeemTypeConcurrency:
		delta := int(redeemCode.Value)
		if delta < 0 {
			if s.redeemUserRepo == nil {
				return nil, errors.New("user repository does not support atomic redeem concurrency adjustments")
			}
			if err := s.redeemUserRepo.ApplyRedeemConcurrencyAdjustment(txCtx, userID, delta); err != nil {
				return nil, fmt.Errorf("update user concurrency: %w", err)
			}
		} else if err := s.userRepo.UpdateConcurrency(txCtx, userID, delta); err != nil {
			return nil, fmt.Errorf("update user concurrency: %w", err)
		}

	case RedeemTypeSubscription:
		validityDays := redeemCode.ValidityDays
		if validityDays < 0 {
			// 负数天数：缩短订阅，减到 0 则取消订阅
			if err := s.reduceOrCancelSubscription(txCtx, userID, *redeemCode.GroupID, -validityDays, redeemCode.Code); err != nil {
				return nil, fmt.Errorf("reduce or cancel subscription: %w", err)
			}
		} else {
			if validityDays == 0 {
				validityDays = 30
			}
			_, _, err := s.subscriptionService.AssignOrExtendSubscription(txCtx, &AssignSubscriptionInput{
				UserID:       userID,
				GroupID:      *redeemCode.GroupID,
				ValidityDays: validityDays,
				AssignedBy:   0, // 系统分配
				Notes:        fmt.Sprintf("通过兑换码 %s 兑换", redeemCode.Code),
			})
			if err != nil {
				return nil, fmt.Errorf("assign or extend subscription: %w", err)
			}
		}

	default:
		return nil, unsupportedRedeemTypeError(redeemCode.Type)
	}

	// 提交事务
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit transaction: %w", err)
	}

	// 事务提交成功后失效缓存
	s.invalidateRedeemCaches(ctx, userID, redeemCode)

	// 余额类正数兑换码触发邀请返利（best-effort，失败不影响兑换结果）
	if redeemCode.Type == RedeemTypeBalance && redeemCode.Value > 0 {
		s.tryAccrueAffiliateRebateForRedeem(ctx, userID, redeemCode.Value)
	}

	// Use reloaded this redemption's own ledger entry within the transaction.
	// Avoid a post-commit reread, which could return another user's use of an unlimited code.
	return redeemCode, nil
}

// invalidateRedeemCaches 失效兑换相关的缓存
func (s *RedeemService) invalidateRedeemCaches(ctx context.Context, userID int64, redeemCode *RedeemCode) {
	switch redeemCode.Type {
	case RedeemTypeBalance:
		if s.authCacheInvalidator != nil {
			s.authCacheInvalidator.InvalidateAuthCacheByUserID(ctx, userID)
		}
		if s.billingCacheService == nil {
			return
		}
		go func() {
			cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = s.billingCacheService.InvalidateUserBalance(cacheCtx, userID)
		}()
	case RedeemTypeConcurrency:
		if s.authCacheInvalidator != nil {
			s.authCacheInvalidator.InvalidateAuthCacheByUserID(ctx, userID)
		}
		if s.billingCacheService == nil {
			return
		}
	case RedeemTypeSubscription:
		if s.authCacheInvalidator != nil {
			s.authCacheInvalidator.InvalidateAuthCacheByUserID(ctx, userID)
		}
		if s.billingCacheService == nil {
			return
		}
		if redeemCode.GroupID != nil {
			groupID := *redeemCode.GroupID
			go func() {
				cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				_ = s.billingCacheService.InvalidateSubscription(cacheCtx, userID, groupID)
			}()
		}
	}
}

func (s *RedeemService) tryAccrueAffiliateRebateForRedeem(ctx context.Context, userID int64, amount float64) {
	if ctx.Value(ctxKeySkipRedeemAffiliate{}) != nil {
		return
	}
	if s.affiliateService == nil {
		return
	}
	if !s.affiliateService.IsEnabled(ctx) {
		return
	}
	rebate, err := s.affiliateService.AccrueInviteRebate(ctx, userID, amount)
	if err != nil {
		logger.LegacyPrintf("service.redeem", "[Redeem] affiliate rebate failed for user %d amount %.2f: %v", userID, amount, err)
		return
	}
	if rebate > 0 {
		logger.LegacyPrintf("service.redeem", "[Redeem] affiliate rebate accrued %.8f for inviter of user %d", rebate, userID)
	}
}

// GetByID 根据ID获取兑换码
func (s *RedeemService) GetByID(ctx context.Context, id int64) (*RedeemCode, error) {
	code, err := s.redeemRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get redeem code: %w", err)
	}
	return code, nil
}

// GetByCode 根据Code获取兑换码
func (s *RedeemService) GetByCode(ctx context.Context, code string) (*RedeemCode, error) {
	redeemCode, err := s.redeemRepo.GetByCode(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("get redeem code: %w", err)
	}
	return redeemCode, nil
}

// List 获取兑换码列表（管理员功能）
func (s *RedeemService) List(ctx context.Context, params pagination.PaginationParams) ([]RedeemCode, *pagination.PaginationResult, error) {
	codes, pagination, err := s.redeemRepo.List(ctx, params)
	if err != nil {
		return nil, nil, fmt.Errorf("list redeem codes: %w", err)
	}
	return codes, pagination, nil
}

// Delete 删除兑换码（管理员功能）
func validateRedeemCodeUpdateFields(fields RedeemCodeUpdateFields) error {
	if fields.Code != nil && (strings.TrimSpace(*fields.Code) == "" || len(strings.TrimSpace(*fields.Code)) > 32) {
		return infraerrors.BadRequest("REDEEM_CODE_VALUE_INVALID", "code must contain 1 to 32 characters")
	}
	if fields.Status != nil {
		switch *fields.Status {
		case StatusUnused, StatusActive, StatusUsed, StatusDisabled, StatusExpired:
		default:
			return infraerrors.BadRequest("REDEEM_CODE_STATUS_INVALID", "status must be unused, active, or disabled")
		}
	}
	if fields.Type != nil {
		switch *fields.Type {
		case RedeemTypeBalance, RedeemTypeConcurrency, RedeemTypeSubscription, RedeemTypeInvitation:
		default:
			return infraerrors.BadRequest("REDEEM_CODE_TYPE_INVALID", "unsupported redeem code type")
		}
	}
	if fields.MaxUses != nil && *fields.MaxUses < 0 {
		return infraerrors.BadRequest("REDEEM_CODE_MAX_USES_INVALID", "max_uses must be zero (unlimited) or greater")
	}
	if fields.Value != nil && (math.IsNaN(*fields.Value) || math.IsInf(*fields.Value, 0)) {
		return infraerrors.BadRequest("REDEEM_CODE_VALUE_INVALID", "value must be finite")
	}
	if fields.Type != nil && *fields.Type == RedeemTypeSubscription && fields.GroupID.Set && fields.GroupID.Value == nil {
		return infraerrors.BadRequest("REDEEM_CODE_GROUP_ID_REQUIRED", "subscription codes require a group_id")
	}
	if fields.Type != nil && *fields.Type == RedeemTypeInvitation && fields.Value != nil && *fields.Value != 0 {
		return infraerrors.BadRequest("REDEEM_CODE_VALUE_INVALID", "invitation code value must be zero")
	}
	if fields.Type != nil && (*fields.Type == RedeemTypeBalance || *fields.Type == RedeemTypeConcurrency) && fields.Value == nil {
		return infraerrors.BadRequest("REDEEM_CODE_VALUE_REQUIRED", "a value is required when changing redeem code type")
	}
	if fields.Type != nil && *fields.Type == RedeemTypeInvitation && fields.MaxUses != nil && *fields.MaxUses != 1 {
		return infraerrors.BadRequest("REDEEM_CODE_MAX_USES_INVALID", "invitation codes are single-use")
	}
	if fields.ValidityDays != nil && (*fields.ValidityDays == 0 || *fields.ValidityDays > MaxValidityDays || *fields.ValidityDays < -MaxValidityDays) {
		return infraerrors.BadRequest("REDEEM_CODE_VALIDITY_DAYS_INVALID", "validity_days must be non-zero and within the supported range")
	}
	return nil
}

type RedeemCodeFieldUpdater interface {
	UpdateFields(ctx context.Context, id int64, fields RedeemCodeUpdateFields) error
}

func (s *RedeemService) UpdateFields(ctx context.Context, id int64, fields RedeemCodeUpdateFields) error {
	if id <= 0 {
		return infraerrors.BadRequest("REDEEM_CODE_ID_INVALID", "id must be positive")
	}
	if !fields.HasChanges() {
		return infraerrors.BadRequest("REDEEM_CODE_UPDATE_EMPTY", "at least one field must be selected")
	}
	if err := validateRedeemCodeUpdateFields(fields); err != nil {
		return err
	}
	if fields.ExpiresAt.Set && fields.ExpiresAt.Value != nil {
		expires := fields.ExpiresAt.Value.UTC()
		if !expires.After(time.Now().UTC()) {
			return infraerrors.BadRequest("REDEEM_CODE_EXPIRES_AT_INVALID", "expires_at must be in the future")
		}
		fields.ExpiresAt.Value = &expires
	}
	if fields.GroupID.Set && fields.GroupID.Value != nil && *fields.GroupID.Value <= 0 {
		return infraerrors.BadRequest("REDEEM_CODE_GROUP_ID_INVALID", "group_id must be positive")
	}
	if fields.Type != nil && *fields.Type == RedeemTypeSubscription && !fields.GroupID.Set {
		return infraerrors.BadRequest("REDEEM_CODE_GROUP_ID_REQUIRED", "subscription codes require a group_id")
	}
	if fields.Type != nil && *fields.Type == RedeemTypeInvitation {
		zero := 0.0
		maxUses := 1
		fields.Value = &zero
		fields.MaxUses = &maxUses
		if !fields.GroupID.Set {
			fields.GroupID = NullableInt64Update{Set: true}
		}
	}
	updater, ok := s.redeemRepo.(RedeemCodeFieldUpdater)
	if !ok {
		return infraerrors.InternalServer("REDEEM_CODE_UPDATE_UNAVAILABLE", "redeem code updates are unavailable")
	}
	return updater.UpdateFields(ctx, id, fields)
}

func (s *RedeemService) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return infraerrors.BadRequest("REDEEM_CODE_ID_INVALID", "id must be positive")
	}
	return s.redeemRepo.Delete(ctx, id)
}

// GetStats 获取兑换码统计信息
func (s *RedeemService) GetStats(ctx context.Context) (map[string]any, error) {
	// TODO: 实现统计逻辑
	// 统计未使用、已使用的兑换码数量
	// 统计总面值等

	stats := map[string]any{
		"total_codes":  0,
		"unused_codes": 0,
		"used_codes":   0,
		"total_value":  0.0,
	}

	return stats, nil
}

// GetUserHistory 获取用户的兑换历史
func (s *RedeemService) GetUserHistory(ctx context.Context, userID int64, limit int) ([]RedeemCode, error) {
	codes, err := s.redeemRepo.ListByUser(ctx, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("get user redeem history: %w", err)
	}
	return codes, nil
}

// reduceOrCancelSubscription 缩短订阅天数，剩余天数 <= 0 时取消订阅
func (s *RedeemService) reduceOrCancelSubscription(ctx context.Context, userID, groupID int64, reduceDays int, code string) error {
	sub, err := s.subscriptionService.userSubRepo.GetByUserIDAndGroupID(ctx, userID, groupID)
	if err != nil {
		return ErrSubscriptionNotFound
	}

	// Redemption already owns a transaction. Lock and reread the subscription
	// before computing changes: the redeem-code lock cannot serialize different
	// codes (or an administrator renewal) targeting the same subscription.
	sub, err = s.subscriptionService.userSubRepo.GetByIDForUpdate(ctx, sub.ID)
	if err != nil {
		return fmt.Errorf("lock subscription for reduction: %w", err)
	}

	now := time.Now()
	if s.subscriptionService.now != nil {
		now = s.subscriptionService.now()
	}
	// Preserve calendar-day semantics without rounding away the remaining hours.
	newExpiresAt := sub.ExpiresAt.AddDate(0, 0, -reduceDays)

	notes := fmt.Sprintf("通过兑换码 %s 退款扣减 %d 天", code, reduceDays)

	if !newExpiresAt.After(now) {
		// 剩余天数不足，直接取消订阅
		if err := s.subscriptionService.userSubRepo.UpdateStatus(ctx, sub.ID, SubscriptionStatusExpired); err != nil {
			return fmt.Errorf("cancel subscription: %w", err)
		}
		// 设置过期时间为当前时间
		if err := s.subscriptionService.userSubRepo.ExtendExpiry(ctx, sub.ID, now); err != nil {
			return fmt.Errorf("set subscription expiry: %w", err)
		}
	} else {
		// 缩短天数
		if err := s.subscriptionService.userSubRepo.ExtendExpiry(ctx, sub.ID, newExpiresAt); err != nil {
			return fmt.Errorf("reduce subscription: %w", err)
		}
	}

	// 追加备注
	newNotes := sub.Notes
	if newNotes != "" {
		newNotes += "\n"
	}
	newNotes += notes
	if err := s.subscriptionService.userSubRepo.UpdateNotes(ctx, sub.ID, newNotes); err != nil {
		return fmt.Errorf("update subscription notes: %w", err)
	}

	// 失效缓存
	s.subscriptionService.InvalidateSubCache(userID, groupID)

	return nil
}

// GetUserHistoryPaginated returns all redemption types for the authenticated user.
func (s *RedeemService) GetUserHistoryPaginated(ctx context.Context, userID int64, params pagination.PaginationParams) ([]RedeemCode, *pagination.PaginationResult, error) {
	return s.redeemRepo.ListByUserPaginated(ctx, userID, params, "")
}

type RedeemCodeRedemptionLister interface {
	ListRedemptionsByCode(ctx context.Context, redeemCodeID int64, params pagination.PaginationParams) ([]RedeemCodeRedemption, *pagination.PaginationResult, error)
}

type RedeemCodeInvitationRollbacker interface {
	RestoreInvitationUse(ctx context.Context, redeemCodeID, userID int64) error
}

func (s *RedeemService) ListRedemptionsByCode(ctx context.Context, id int64, params pagination.PaginationParams) ([]RedeemCodeRedemption, *pagination.PaginationResult, error) {
	if id <= 0 {
		return nil, nil, infraerrors.BadRequest("REDEEM_CODE_ID_INVALID", "id must be positive")
	}
	lister, ok := s.redeemRepo.(RedeemCodeRedemptionLister)
	if !ok {
		return nil, nil, infraerrors.InternalServer("REDEEM_CODE_HISTORY_UNAVAILABLE", "redemption history is unavailable")
	}
	return lister.ListRedemptionsByCode(ctx, id, params)
}

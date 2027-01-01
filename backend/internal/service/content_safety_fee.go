package service

import (
	"context"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	"strings"
)

// ChargeGroupContentSafetyFee 按分组统一配置收取内容安全拦截固定费用。
// 本地风控 pre_block 拦截和上游内容安全拒审都走这里；同一请求只应调用一次。
func chargeGroupContentSafetyFee(
	ctx context.Context,
	deps *billingDeps,
	usageLogRepo UsageLogRepository,
	usageBillingRepo UsageBillingRepository,
	apiKey *APIKey,
	account *Account,
	requestID string,
	model string,
	reason string,
	apiKeyService APIKeyQuotaUpdater,
) {
	if deps == nil || apiKey == nil || apiKey.User == nil || apiKey.Group == nil || apiKey.GroupID == nil {
		return
	}
	group := apiKey.Group
	if !group.ContentSafetyFeeEnabled || group.ContentSafetyFee <= 0 {
		return
	}
	fee := QuantizeUsageBillingAmount(group.ContentSafetyFee)
	if fee <= 0 {
		return
	}

	// 本地风控在选号前拦截，拿不到账号；从分组绑定账号中取一个用于 usage_logs 归属。
	if account == nil && deps.accountRepo != nil {
		if accounts, err := deps.accountRepo.ListSchedulableByGroupID(ctx, *apiKey.GroupID); err == nil && len(accounts) > 0 {
			account = &accounts[0]
		} else if accounts, err := deps.accountRepo.ListByGroup(ctx, *apiKey.GroupID); err == nil && len(accounts) > 0 {
			account = &accounts[0]
		}
	}
	if account == nil {
		logger.LegacyPrintf("service.content_safety_fee", "skip fixed fee: no account for group=%d request=%s", *apiKey.GroupID, requestID)
		return
	}

	if strings.TrimSpace(requestID) == "" {
		requestID = generateRequestID()
	}
	model = strings.TrimSpace(model)
	if model == "" {
		model = "content_safety_fee"
	}

	var subscription *UserSubscription
	isSubscription := group.IsSubscriptionType()
	if isSubscription && deps.userSubRepo != nil {
		if sub, err := deps.userSubRepo.GetActiveByUserIDAndGroupID(ctx, apiKey.User.ID, group.ID); err == nil {
			subscription = sub
		}
	}
	billingType := BillingTypeBalance
	if isSubscription && subscription != nil {
		billingType = BillingTypeSubscription
	}

	accountRate := account.BillingRateMultiplier()
	accountStatsCost := fee
	if group.RateMultiplier > 0 && accountRate > 0 {
		accountStatsCost = QuantizeUsageBillingAmount(fee * accountRate / group.RateMultiplier)
	}
	billingMode := "fixed"
	billingTier := "content_safety_fee"
	usageLog := &UsageLog{
		UserID:                apiKey.User.ID,
		APIKeyID:              apiKey.ID,
		AccountID:             account.ID,
		RequestID:             requestID,
		Model:                 model,
		RequestedModel:        model,
		GroupID:               apiKey.GroupID,
		InputTokens:           0,
		OutputTokens:          0,
		CacheCreationTokens:   0,
		CacheReadTokens:       0,
		TotalCost:             fee,
		ActualCost:            fee,
		RateMultiplier:        1,
		AccountRateMultiplier: &accountRate,
		AccountStatsCost:      &accountStatsCost,
		BillingType:           billingType,
		BillingMode:           &billingMode,
		BillingTier:           &billingTier,
		RequestType:           RequestTypeCyberBlocked,
		Stream:                false,
		CreatedAt:             timezone.Now(),
	}
	if subscription != nil {
		usageLog.SubscriptionID = &subscription.ID
	}

	cost := &CostBreakdown{
		TotalCost:   fee,
		ActualCost:  fee,
		BillingMode: "fixed",
	}
	params := &postUsageBillingParams{
		Cost:                  cost,
		User:                  apiKey.User,
		APIKey:                apiKey,
		Account:               account,
		Subscription:          subscription,
		IsSubscriptionBill:    isSubscription && subscription != nil,
		AccountRateMultiplier: accountRate,
		APIKeyService:         apiKeyService,
		Platform:              group.Platform,
	}
	_, billingErr := applyUsageBilling(ctx, requestID, usageLog, params, deps, usageBillingRepo)
	if billingErr != nil {
		usageLog.ActualCost = 0
		writeUsageLogBestEffort(ctx, usageLogRepo, usageLog, "service.content_safety_fee")
		logger.LegacyPrintf("service.content_safety_fee", "charge failed: request_id=%s group=%d reason=%s err=%v", requestID, group.ID, reason, billingErr)
		return
	}
	writeUsageLogBestEffort(ctx, usageLogRepo, usageLog, "service.content_safety_fee")
	logger.LegacyPrintf("service.content_safety_fee", "charged fixed fee: request_id=%s group=%d account=%d fee=%.8f reason=%s", requestID, group.ID, account.ID, fee, reason)
}

// ChargeGroupContentSafetyFee 为 Anthropic/Gemini/通用网关提供内容安全固定收费入口。
func (s *GatewayService) ChargeGroupContentSafetyFee(ctx context.Context, apiKey *APIKey, account *Account, requestID, model, reason string, apiKeyService APIKeyQuotaUpdater) {
	if s == nil {
		return
	}
	chargeGroupContentSafetyFee(ctx, s.billingDeps(), s.usageLogRepo, s.usageBillingRepo, apiKey, account, requestID, model, reason, apiKeyService)
}

// ChargeGroupContentSafetyFee 为 OpenAI/Grok 网关提供内容安全固定收费入口。
func (s *OpenAIGatewayService) ChargeGroupContentSafetyFee(ctx context.Context, apiKey *APIKey, account *Account, requestID, model, reason string, apiKeyService APIKeyQuotaUpdater) {
	if s == nil {
		return
	}
	chargeGroupContentSafetyFee(ctx, s.billingDeps(), s.usageLogRepo, s.usageBillingRepo, apiKey, account, requestID, model, reason, apiKeyService)
}

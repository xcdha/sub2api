//go:build unit

package service

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/ent/paymentauditlog"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/stretchr/testify/require"
)

func TestCreateOrderPurchasesSwitch(t *testing.T) {
	repo := &paymentConfigSettingRepoStub{values: map[string]string{
		SettingPaymentEnabled:      "true",
		SettingKeyPurchasesEnabled: "false",
	}}
	svc := &PaymentService{configService: &PaymentConfigService{settingRepo: repo}}
	ctx := context.Background()
	// No user, database or payment provider is needed to reject a new order.
	for _, orderType := range []string{"", payment.OrderTypeBalance, payment.OrderTypeSubscription} {
		res, err := svc.CreateOrder(ctx, CreateOrderRequest{OrderType: orderType, Amount: 20, PlanID: 1})
		require.Nil(t, res)
		require.Equal(t, "PURCHASES_DISABLED", infraerrors.Reason(err))
	}

	repo.values[SettingKeyPurchasesEnabled] = "true"
	repo.values[SettingKeySubscriptionEnabled] = "false"
	_, err := svc.CreateOrder(ctx, CreateOrderRequest{OrderType: payment.OrderTypeSubscription, PlanID: 1})
	require.Equal(t, "SUBSCRIPTION_PAYMENT_DISABLED", infraerrors.Reason(err))

	repo.values[SettingKeySubscriptionEnabled] = "true"
	repo.values[SettingBalancePayDisabled] = "true"
	_, err = svc.CreateOrder(ctx, CreateOrderRequest{OrderType: payment.OrderTypeBalance, Amount: 20})
	require.Equal(t, "BALANCE_PAYMENT_DISABLED", infraerrors.Reason(err))

	// With pre-upgrade settings, both order types still reach input validation.
	repo.values = map[string]string{SettingPaymentEnabled: "true"}
	_, err = svc.CreateOrder(ctx, CreateOrderRequest{OrderType: payment.OrderTypeBalance})
	require.Equal(t, "INVALID_AMOUNT", infraerrors.Reason(err))
	_, err = svc.CreateOrder(ctx, CreateOrderRequest{OrderType: payment.OrderTypeSubscription})
	require.Equal(t, "INVALID_INPUT", infraerrors.Reason(err))
	repo.values[SettingPaymentEnabled] = "false"
	_, err = svc.CreateOrder(ctx, CreateOrderRequest{OrderType: payment.OrderTypeBalance, Amount: 20})
	require.Equal(t, "PAYMENT_DISABLED", infraerrors.Reason(err))
}

func TestValidateOrderInputRejectsUnknownOrderType(t *testing.T) {
	svc := &PaymentService{}
	for _, orderType := range []string{"x", "Balance", " balance", "subscription "} {
		for _, disabled := range []bool{false, true} {
			cfg := &PaymentConfig{BalanceDisabled: disabled}
			plan, err := svc.validateOrderInput(context.Background(), CreateOrderRequest{OrderType: orderType, Amount: 10}, cfg)
			require.Nil(t, plan)
			require.Error(t, err, "order type %q must be rejected", orderType)
			require.Equal(t, "INVALID_ORDER_TYPE", infraerrors.Reason(err), "order type %q", orderType)
		}
	}
}

func TestValidateOrderInputKeepsBalanceDisabledSwitch(t *testing.T) {
	svc := &PaymentService{}
	_, err := svc.validateOrderInput(context.Background(), CreateOrderRequest{OrderType: payment.OrderTypeBalance, Amount: 10}, &PaymentConfig{BalanceDisabled: true})
	require.Equal(t, "BALANCE_PAYMENT_DISABLED", infraerrors.Reason(err))

	plan, err := svc.validateOrderInput(context.Background(), CreateOrderRequest{OrderType: payment.OrderTypeBalance, Amount: 10}, &PaymentConfig{})
	require.NoError(t, err)
	require.Nil(t, plan)
}

func TestFulfillmentRejectsUnknownOrderType(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	order := createPaymentFulfillmentSubscriptionOrder(t, ctx, client, OrderStatusPaid, time.Now())
	order, err := client.PaymentOrder.UpdateOneID(order.ID).
		SetOrderType("x").
		ClearPlanID().
		ClearSubscriptionGroupID().
		ClearSubscriptionDays().
		Save(ctx)
	require.NoError(t, err)

	userRepo := &mockUserRepo{getByIDUser: &User{ID: order.UserID}}
	userRepo.updateBalanceFn = func(context.Context, int64, float64) error {
		t.Fatal("unknown order type must not credit balance")
		return nil
	}
	svc := &PaymentService{entClient: client, userRepo: userRepo}

	err = svc.ExecuteBalanceFulfillment(ctx, order.ID)
	require.Equal(t, "INVALID_ORDER_TYPE", infraerrors.Reason(err))

	// 不履约，但标记 FAILED 并正常返回，使支付回调得到确认而不是无限重试。
	require.NoError(t, svc.executeFulfillment(ctx, order.ID))
	reloaded, err := client.PaymentOrder.Get(ctx, order.ID)
	require.NoError(t, err)
	require.Equal(t, OrderStatusFailed, reloaded.Status)
	require.NotNil(t, reloaded.FailedReason)
	require.Contains(t, *reloaded.FailedReason, "unsupported order type")

	// 回调重试经 alreadyProcessed 再次进入履约：幂等，不重复写审计。
	require.NoError(t, svc.executeFulfillment(ctx, order.ID))
	audits, err := client.PaymentAuditLog.Query().
		Where(paymentauditlog.OrderIDEQ(strconv.FormatInt(order.ID, 10)), paymentauditlog.ActionEQ("FULFILLMENT_FAILED")).
		Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, audits)

	err = svc.RetryFulfillment(ctx, order.ID)
	require.Equal(t, "INVALID_ORDER_TYPE", infraerrors.Reason(err))
}

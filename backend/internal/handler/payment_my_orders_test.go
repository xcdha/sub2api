//go:build unit

package handler

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/enttest"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

type myOrdersSettingsStub struct {
	service.SettingRepository
	value string
	err   error
}

func (s *myOrdersSettingsStub) GetValue(_ context.Context, key string) (string, error) {
	if key != service.SettingKeyMyOrdersEnabled {
		return "", service.ErrSettingNotFound
	}
	return s.value, s.err
}

func TestMyOrdersEndpoints(t *testing.T) {
	db, err := sql.Open("sqlite", "file:my_orders_gate?mode=memory&cache=shared")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	db.SetMaxOpenConns(1)
	_, err = db.Exec("PRAGMA foreign_keys = ON")
	require.NoError(t, err)
	client := enttest.NewClient(t, enttest.WithOptions(dbent.Driver(entsql.OpenDB(dialect.SQLite, db))))
	t.Cleanup(func() { _ = client.Close() })
	repo := &myOrdersSettingsStub{}
	cfg := service.NewPaymentConfigService(client, repo, nil)
	payments := service.NewPaymentService(client, payment.NewRegistry(), nil, nil, nil, cfg, nil, nil, nil)
	h := NewPaymentHandler(payments, cfg)

	for _, endpoint := range []struct {
		path   string
		handle gin.HandlerFunc
	}{
		{"my", h.GetMyOrders},
		{"refund-eligible-providers", h.GetRefundEligibleProviders},
	} {
		for _, tc := range []struct {
			name   string
			value  string
			err    error
			status int
		}{
			{"missing", "", service.ErrSettingNotFound, http.StatusForbidden},
			{"enabled", "true", nil, http.StatusOK},
			{"disabled", "false", nil, http.StatusForbidden},
			{"invalid", "invalid", nil, http.StatusForbidden},
			{"read error", "", errors.New("setting read failed"), http.StatusInternalServerError},
			{"reopened", "true", nil, http.StatusOK},
		} {
			t.Run(endpoint.path+"/"+tc.name, func(t *testing.T) {
				repo.value, repo.err = tc.value, tc.err
				rec := httptest.NewRecorder()
				c, _ := gin.CreateTestContext(rec)
				c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/payment/orders/"+endpoint.path, nil)
				c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 42})
				endpoint.handle(c)
				require.Equal(t, tc.status, rec.Code, rec.Body.String())
				if tc.status == http.StatusForbidden {
					require.Contains(t, rec.Body.String(), `"reason":"MY_ORDERS_DISABLED"`)
				}
				if tc.status != http.StatusOK {
					require.NotContains(t, rec.Body.String(), `"data":`)
				}
			})
		}
	}
}

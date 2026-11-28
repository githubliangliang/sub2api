package admin

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/antigravity"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type antigravityQuotaAccountRepo struct {
	service.AccountRepository
	account *service.Account
}

func (r antigravityQuotaAccountRepo) GetByID(_ context.Context, id int64) (*service.Account, error) {
	if id != r.account.ID {
		return nil, service.ErrAccountNotFound
	}
	return r.account, nil
}

func TestAntigravityAccountUsageHTTPPreservesFraction(t *testing.T) {
	var calls atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1internal:fetchAvailableModels":
			_, _ = w.Write([]byte(`{"models":{"gemini-3-pro-low":{"quotaInfo":{"remainingFraction":0.998766}},"gemini-3-flash":{"quotaInfo":{"remainingFraction":0.00022}}}}`))
		case "/v1internal:loadCodeAssist":
			_, _ = w.Write([]byte(`{"currentTier":{"id":"free-tier"}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(upstream.Close)
	previousURLs := antigravity.BaseURLs
	antigravity.BaseURLs = []string{upstream.URL}
	t.Cleanup(func() { antigravity.BaseURLs = previousURLs })

	account := &service.Account{ID: 7, Platform: service.PlatformAntigravity, Type: service.AccountTypeOAuth,
		Status: service.StatusActive, Credentials: map[string]any{"access_token": "fixture"}}
	usage := service.NewAccountUsageService(antigravityQuotaAccountRepo{account: account}, nil, nil, nil,
		service.NewAntigravityQuotaFetcher(nil), nil, nil, nil, &service.UsageCache{}, nil, nil)
	handler := &AccountHandler{accountUsageService: usage}
	router := gin.New()
	router.GET("/accounts/:id/usage", handler.GetUsage)
	server := httptest.NewServer(router)
	t.Cleanup(server.Close)

	resp, err := server.Client().Get(server.URL + "/accounts/7/usage")
	require.NoError(t, err)
	defer func() { require.NoError(t, resp.Body.Close()) }()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var payload struct {
		Data struct {
			Quota map[string]struct {
				Utilization float64 `json:"utilization"`
			} `json:"antigravity_quota"`
		} `json:"data"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&payload))
	require.InDelta(t, 0.1234, payload.Data.Quota["gemini-3-pro-low"].Utilization, 1e-12)
	require.InDelta(t, 99.978, payload.Data.Quota["gemini-3-flash"].Utilization, 1e-12)
	require.EqualValues(t, 2, calls.Load())
}

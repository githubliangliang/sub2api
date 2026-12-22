//go:build unit

package handler

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	"github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"
	middleware "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

type recordingCountTokensUpstream struct {
	mu   sync.Mutex
	reqs []*http.Request
}

func (u *recordingCountTokensUpstream) Do(req *http.Request, _ string, _ int64, _ int) (*http.Response, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.reqs = append(u.reqs, req)
	return nil, http.ErrNotSupported
}

func (u *recordingCountTokensUpstream) DoWithTLS(req *http.Request, proxy string, accountID int64, concurrency int, _ *tlsfingerprint.Profile) (*http.Response, error) {
	return u.Do(req, proxy, accountID, concurrency)
}

func (u *recordingCountTokensUpstream) count() int {
	u.mu.Lock()
	defer u.mu.Unlock()
	return len(u.reqs)
}

// Handler 级流量证据：选中 Anthropic Vertex service_account 时，
// /v1/messages/count_tokens 必须在取 token / 出站前返回 404，不发出任何上游请求。
func TestGatewayCountTokensVertexServiceAccountReturnsNotFoundWithoutUpstream(t *testing.T) {
	gin.SetMode(gin.TestMode)
	groupID := int64(41011)
	group := &service.Group{
		ID:       groupID,
		Hydrated: true,
		Platform: service.PlatformAnthropic,
		Status:   service.StatusActive,
	}
	account := &service.Account{
		ID:            41601,
		Name:          "anthropic-vertex-sa-41601",
		Platform:      service.PlatformAnthropic,
		Type:          service.AccountTypeServiceAccount,
		Status:        service.StatusActive,
		Schedulable:   true,
		Concurrency:   1,
		Priority:      0,
		AccountGroups: []service.AccountGroup{{AccountID: 41601, GroupID: groupID}},
		Credentials: map[string]any{
			"project_id":    "vertex-proj",
			"location":      "us-east5",
			"model_mapping": map[string]any{"my-model": "claude-sonnet-4-6"},
		},
	}
	upstream := &recordingCountTokensUpstream{}
	snapshot := service.NewSchedulerSnapshotService(&fakeSchedulerCache{accounts: []*service.Account{account}}, nil, nil, nil, nil)
	cfg := &config.Config{RunMode: config.RunModeSimple}
	gw := service.NewGatewayService(
		nil, &fakeGroupRepo{group: group}, nil, nil, nil, nil, nil, nil, cfg,
		snapshot, nil, service.NewBillingService(cfg, nil), nil, nil, nil, upstream,
		&service.DeferredService{}, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
	)
	billing := service.NewBillingCacheService(nil, nil, nil, nil, nil, nil, cfg, nil)
	t.Cleanup(billing.Stop)
	h := &GatewayHandler{
		gatewayService:      gw,
		billingCacheService: billing,
		concurrencyHelper:   NewConcurrencyHelper(service.NewConcurrencyService(&fakeConcurrencyCache{}), SSEPingFormatClaude, 0),
		cfg:                 cfg,
	}
	key := &service.APIKey{
		ID:      41012,
		UserID:  41013,
		GroupID: &groupID,
		Group:   group,
		Status:  service.StatusActive,
		User:    &service.User{ID: 41013, Concurrency: 10, Balance: 100},
	}

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	body := `{"model":"my-model","messages":[{"role":"user","content":"hello"}]}`
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages/count_tokens", bytes.NewBufferString(body)).
		WithContext(context.WithValue(context.Background(), ctxkey.Group, group))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Set(string(middleware.ContextKeyAPIKey), key)
	c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: key.UserID, Concurrency: 10})

	h.CountTokens(c)

	require.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())
	require.Equal(t, "error", gjson.GetBytes(rec.Body.Bytes(), "type").String(), rec.Body.String())
	require.Equal(t, "not_found_error", gjson.GetBytes(rec.Body.Bytes(), "error.type").String(), rec.Body.String())
	require.Contains(t, gjson.GetBytes(rec.Body.Bytes(), "error.message").String(), "count_tokens")
	require.Zero(t, upstream.count(), "must not forward count_tokens for Anthropic Vertex service account")
}

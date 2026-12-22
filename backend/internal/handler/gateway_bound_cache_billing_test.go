//go:build unit

package handler

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"
	middleware "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

type stickyWritebackUpstream struct {
	mu        sync.Mutex
	seen      []int64
	responses map[int64]func() *http.Response
}

func (u *stickyWritebackUpstream) Do(_ *http.Request, _ string, accountID int64, _ int) (*http.Response, error) {
	u.mu.Lock()
	u.seen = append(u.seen, accountID)
	fn := u.responses[accountID]
	u.mu.Unlock()
	if fn == nil {
		return nil, http.ErrNotSupported
	}
	return fn(), nil
}

func (u *stickyWritebackUpstream) DoWithTLS(req *http.Request, proxy string, accountID int64, concurrency int, _ *tlsfingerprint.Profile) (*http.Response, error) {
	return u.Do(req, proxy, accountID, concurrency)
}

type boundCacheBillingUsageLogRepo struct {
	service.UsageLogRepository
	mu   sync.Mutex
	logs []*service.UsageLog
}

func (r *boundCacheBillingUsageLogRepo) Create(_ context.Context, log *service.UsageLog) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	copied := *log
	r.logs = append(r.logs, &copied)
	return true, nil
}

func (r *boundCacheBillingUsageLogRepo) snapshot() []*service.UsageLog {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*service.UsageLog, len(r.logs))
	copy(out, r.logs)
	return out
}

// TestGatewayMessagesForceCacheBillingFollowsServingAccount covers #9298: a
// sticky request that fails over and ends on its originally bound account is
// billed with that account's real usage, while ending on another account still
// reclassifies input as cache reads.
func TestGatewayMessagesForceCacheBillingFollowsServingAccount(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const boundID, otherID = int64(9801), int64(9802)
	for _, tt := range []struct {
		name  string
		bound int64
		// boundUnavailable keeps the bound account out of the first selection,
		// so the request starts on the other account and fails back to it.
		boundUnavailable bool
		boundStatus      int
		otherStatus      int
		wantSeen         []int64
		wantForced       bool
	}{
		{
			name: "back on the bound account", bound: boundID, boundUnavailable: true,
			boundStatus: http.StatusOK, otherStatus: http.StatusInternalServerError,
			wantSeen: []int64{otherID, boundID},
		},
		{
			name: "switched off the bound account", bound: boundID,
			boundStatus: http.StatusInternalServerError, otherStatus: http.StatusOK,
			wantSeen: []int64{boundID, otherID}, wantForced: true,
		},
		{
			name:        "no bound session",
			boundStatus: http.StatusInternalServerError, otherStatus: http.StatusOK,
			wantSeen: []int64{boundID, otherID},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			groupID := int64(9800)
			group := &service.Group{
				ID: groupID, Hydrated: true, Platform: service.PlatformAnthropic, Status: service.StatusActive,
				RateMultiplier: 1, SubscriptionType: service.SubscriptionTypeStandard,
			}
			newAccount := func(id int64, priority int) *service.Account {
				return &service.Account{
					ID: id, Platform: service.PlatformAnthropic, Type: service.AccountTypeAPIKey,
					Status: service.StatusActive, Schedulable: true, Concurrency: 1, Priority: priority,
					Credentials:   map[string]any{"api_key": "test-key"},
					Extra:         map[string]any{"anthropic_passthrough": true},
					AccountGroups: []service.AccountGroup{{AccountID: id, GroupID: groupID}},
				}
			}
			bound := newAccount(boundID, 0)
			other := newAccount(otherID, 1)
			bound.Schedulable = !tt.boundUnavailable

			okBody := `{"id":"msg_1","type":"message","role":"assistant","model":"claude-sonnet-4.5","content":[{"type":"text","text":"ok"}],"stop_reason":"end_turn","usage":{"input_tokens":12,"output_tokens":3}}`
			errBody := `{"type":"error","error":{"type":"api_error","message":"upstream boom"}}`
			respond := func(status int, onDone func()) func() *http.Response {
				return func() *http.Response {
					if onDone != nil {
						onDone()
					}
					body := okBody
					if status != http.StatusOK {
						body = errBody
					}
					return &http.Response{
						StatusCode: status,
						Header:     http.Header{"Content-Type": []string{"application/json"}},
						Body:       io.NopCloser(strings.NewReader(body)),
					}
				}
			}
			// The bound account becomes available again while the other account fails.
			upstream := &stickyWritebackUpstream{responses: map[int64]func() *http.Response{
				boundID: respond(tt.boundStatus, nil),
				otherID: respond(tt.otherStatus, func() { bound.Schedulable = true }),
			}}
			usageRepo := &boundCacheBillingUsageLogRepo{}
			cfg := &config.Config{RunMode: config.RunModeSimple}
			snapshot := service.NewSchedulerSnapshotService(&fakeSchedulerCache{accounts: []*service.Account{bound, other}}, nil, nil, nil, nil)
			gw := service.NewGatewayService(
				nil, &fakeGroupRepo{group: group}, usageRepo, nil, nil, nil, nil, &stickyWritebackCache{accountID: tt.bound}, cfg,
				snapshot, nil, service.NewBillingService(cfg, nil), nil, nil, nil, upstream,
				&service.DeferredService{}, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
			)
			billingCache := service.NewBillingCacheService(nil, nil, nil, nil, nil, nil, cfg, nil)
			t.Cleanup(billingCache.Stop)
			h := &GatewayHandler{
				gatewayService: gw, billingCacheService: billingCache, cfg: cfg, maxAccountSwitches: 2,
				concurrencyHelper: NewConcurrencyHelper(service.NewConcurrencyService(&fakeConcurrencyCache{}), SSEPingFormatClaude, 0),
			}

			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			requestBody := `{"model":"claude-sonnet-4.5","max_tokens":16,"stream":false,"messages":[{"role":"user","content":"bound cache billing test"}]}`
			c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", strings.NewReader(requestBody))
			c.Request.Header.Set("Content-Type", "application/json")
			key := &service.APIKey{ID: 9803, UserID: 9804, GroupID: &groupID, Group: group, User: &service.User{ID: 9804, Balance: 100}}
			c.Set(string(middleware.ContextKeyAPIKey), key)
			c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 9804})

			h.Messages(c)

			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			require.Equal(t, tt.wantSeen, upstream.seen)
			logs := usageRepo.snapshot()
			require.Len(t, logs, 1)
			require.Equal(t, tt.wantSeen[len(tt.wantSeen)-1], logs[0].AccountID)
			wantInput, wantCacheRead := 12, 0
			if tt.wantForced {
				wantInput, wantCacheRead = 0, 12
			}
			require.Equal(t, wantInput, logs[0].InputTokens)
			require.Equal(t, wantCacheRead, logs[0].CacheReadTokens)
			require.EqualValues(t, wantInput, gjson.GetBytes(rec.Body.Bytes(), "usage.input_tokens").Int(),
				"the client-facing usage must match the billed classification")
		})
	}
}

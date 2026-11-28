//go:build unit

package handler

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/repository"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

// The first account can become too expensive after it has admitted a request.
// This keeps its existing sticky binding while making the retry use account two.
type stickyProfitScheduler struct {
	fakeSchedulerCache
	firstCostly atomic.Bool
}

func (s *stickyProfitScheduler) GetSnapshot(_ context.Context, _ service.SchedulerBucket) ([]*service.Account, bool, error) {
	return []*service.Account{s.current(s.accounts[0]), s.accounts[1]}, true, nil
}

func (s *stickyProfitScheduler) GetAccount(ctx context.Context, id int64) (*service.Account, error) {
	account, err := s.fakeSchedulerCache.GetAccount(ctx, id)
	return s.current(account), err
}

func (s *stickyProfitScheduler) current(account *service.Account) *service.Account {
	if account != s.accounts[0] || !s.firstCostly.Load() {
		return account
	}
	updated := *account
	costly := 0.9
	updated.RateMultiplier = &costly
	return &updated
}

func TestGatewayMessagesStickyProfitTerminalRedis(t *testing.T) {
	const (
		firstAccount = int64(9401)
		finalAccount = int64(9402)
		thirdAccount = int64(9403)
		groupID      = int64(9410)
		otherGroup   = int64(9411)
		session      = "00000000-0000-0000-0000-000000000002"
		body         = `{"model":"claude-sonnet-4-6","max_tokens":16,"messages":[{"role":"user","content":"sticky fixture"}],"metadata":{"user_id":"user_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa_account_00000000-0000-0000-0000-000000000001_session_` + session + `"}}`
		okResponse   = `{"id":"msg_fixture","type":"message","role":"assistant","model":"claude-sonnet-4-6","content":[{"type":"text","text":"served"}],"stop_reason":"end_turn","usage":{"input_tokens":1,"output_tokens":1}}`
		errorBody    = `{"type":"error","error":{"type":"overloaded_error","message":"fixture overload"}}`
	)
	for _, tc := range []struct {
		name                  string
		profit, resetFailures bool
		concurrentAccount     int64
		want                  int64
	}{
		{name: "profit replaces its failed binding", profit: true, want: finalAccount},
		{name: "profit preserves replaceable ID through retry reset", profit: true, resetFailures: true, want: finalAccount},
		{name: "profit preserves concurrent binding", profit: true, concurrentAccount: thirdAccount, want: thirdAccount},
		{name: "ordinary failover preserves concurrent binding to failed account", concurrentAccount: firstAccount, want: firstAccount},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			mr := miniredis.RunT(t)
			rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
			otherRDB := redis.NewClient(&redis.Options{Addr: mr.Addr()})
			t.Cleanup(func() { _ = rdb.Close(); _ = otherRDB.Close() })
			cache, concurrentCache := repository.NewGatewayCache(rdb), repository.NewGatewayCache(otherRDB)
			require.NoError(t, cache.SetSessionAccountID(ctx, otherGroup, session, firstAccount, 3*time.Minute))

			arrived := make(chan struct{}, 1)
			finish := make(chan struct{})
			var firstRequests, secondRequests atomic.Int32
			scheduler := &stickyProfitScheduler{}
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch r.Header.Get("x-api-key") {
				case "fixture-a":
					firstRequests.Add(1)
					if tc.resetFailures {
						scheduler.firstCostly.Store(true)
					}
					w.WriteHeader(http.StatusServiceUnavailable)
					_, _ = io.WriteString(w, errorBody)
				case "fixture-b":
					if secondRequests.Add(1) == 1 && tc.resetFailures {
						w.WriteHeader(http.StatusServiceUnavailable)
						_, _ = io.WriteString(w, errorBody)
						return
					}
					arrived <- struct{}{}
					select {
					case <-finish:
						_, _ = io.WriteString(w, okResponse)
					case <-ctx.Done():
					}
				default:
					http.Error(w, "unexpected wire credential", http.StatusBadRequest)
				}
			}))
			t.Cleanup(upstream.Close)
			group := &service.Group{
				ID: groupID, Hydrated: true, Platform: service.PlatformAnthropic, Status: service.StatusActive,
				RateMultiplier: 1, SubscriptionType: service.SubscriptionTypeStandard,
				ProfitControlEnabled: tc.profit, ProfitMinMargin: 0.5,
			}
			cheap := 0.1
			newAccount := func(id int64, priority int, token string) *service.Account {
				return &service.Account{
					ID: id, Platform: service.PlatformAnthropic, Type: service.AccountTypeAPIKey,
					Status: service.StatusActive, Schedulable: true, Concurrency: 1, Priority: priority,
					RateMultiplier: &cheap, Credentials: map[string]any{"api_key": token, "base_url": upstream.URL},
					Extra:         map[string]any{"anthropic_passthrough": true},
					AccountGroups: []service.AccountGroup{{AccountID: id, GroupID: groupID}},
				}
			}
			scheduler.accounts = []*service.Account{newAccount(firstAccount, 0, "fixture-a"), newAccount(finalAccount, 1, "fixture-b")}
			snapshot := service.NewSchedulerSnapshotService(scheduler, nil, nil, nil, nil)
			cfg := &config.Config{RunMode: config.RunModeSimple, Security: config.SecurityConfig{
				URLAllowlist: config.URLAllowlistConfig{AllowInsecureHTTP: true},
			}}
			gw := service.NewGatewayService(nil, &fakeGroupRepo{group: group}, nil, nil, nil, nil, nil, cache, cfg,
				snapshot, nil, service.NewBillingService(cfg, nil), nil, nil, nil, repository.NewHTTPUpstream(cfg),
				&service.DeferredService{}, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
			billingCache := service.NewBillingCacheService(nil, nil, nil, nil, nil, nil, cfg, nil)
			t.Cleanup(billingCache.Stop)
			h := &GatewayHandler{
				gatewayService: gw, billingCacheService: billingCache, cfg: cfg, maxAccountSwitches: 3,
				concurrencyHelper: NewConcurrencyHelper(service.NewConcurrencyService(&fakeConcurrencyCache{}), SSEPingFormatClaude, 0),
			}
			router := gin.New()
			router.POST("/v1/messages", func(c *gin.Context) {
				key := &service.APIKey{ID: 100, UserID: 101, GroupID: &group.ID, Group: group, User: &service.User{ID: 101, Balance: 100}}
				c.Set(string(middleware.ContextKeyAPIKey), key)
				c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 101})
				h.Messages(c)
			})
			server := httptest.NewServer(router)
			t.Cleanup(server.Close)

			type exchange struct {
				status int
				body   string
				err    error
			}
			req, err := http.NewRequestWithContext(ctx, http.MethodPost, server.URL+"/v1/messages", strings.NewReader(body))
			require.NoError(t, err)
			req.Header.Set("Content-Type", "application/json")
			complete := make(chan exchange, 1)
			go func() {
				resp, err := server.Client().Do(req)
				if err != nil {
					complete <- exchange{err: err}
					return
				}
				defer func() { _ = resp.Body.Close() }()
				payload, err := io.ReadAll(resp.Body)
				complete <- exchange{resp.StatusCode, string(payload), err}
			}()
			select {
			case <-arrived:
			case response := <-complete:
				t.Fatalf("request ended before the second account could serve: %+v", response)
			case <-ctx.Done():
				t.Fatal("request did not reach the serving account")
			}
			got, err := cache.GetSessionAccountID(ctx, groupID, session)
			require.NoError(t, err)
			if tc.profit {
				require.Equal(t, firstAccount, got, "only the first profit-admitted attempt could bind before forwarding")
			} else {
				require.Equal(t, finalAccount, got, "ordinary selection binds its serving account eagerly")
			}
			if tc.concurrentAccount != 0 {
				require.NoError(t, concurrentCache.SetSessionAccountID(ctx, groupID, session, tc.concurrentAccount, 2*time.Minute))
			}
			close(finish)
			response := <-complete
			require.NoError(t, response.err)
			require.Equal(t, http.StatusOK, response.status, response.body)
			require.Contains(t, response.body, `"text":"served"`)
			require.EqualValues(t, 1, firstRequests.Load())
			wantAttempts := int32(1)
			if tc.resetFailures {
				wantAttempts = 2
			}
			require.Equal(t, wantAttempts, secondRequests.Load())
			got, err = cache.GetSessionAccountID(ctx, groupID, session)
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
			other, err := cache.GetSessionAccountID(ctx, otherGroup, session)
			require.NoError(t, err)
			require.Equal(t, firstAccount, other)
			require.Equal(t, 3*time.Minute, mr.TTL("sticky_session:9411:"+session))
			if tc.concurrentAccount != 0 {
				require.Equal(t, 2*time.Minute, mr.TTL("sticky_session:9410:"+session))
			}
		})
	}
}

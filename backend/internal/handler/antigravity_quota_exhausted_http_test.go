//go:build unit

package handler

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/model"
	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	"github.com/Wei-Shaw/sub2api/internal/repository"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestAntigravityQuotaExhaustedHTTPAndOpsRule(t *testing.T) {
	gin.SetMode(gin.TestMode)
	template := tier223SQLiteTemplate(t)
	const modelID = "gemini-3.1-pro-high"
	const upstreamModel = "gemini-pro-agent"
	const rawMarker = "quota-private-fixture-reason"
	quotaBody := `{"error":{"code":429,"message":"Quota exhausted","status":"RESOURCE_EXHAUSTED","details":[
		{"@type":"type.googleapis.com/google.rpc.ErrorInfo","reason":"QUOTA_EXHAUSTED","metadata":{"quotaResetDelay":"2h0m0s","private":"` +
		strings.Repeat("x", 2500) + rawMarker + `"}}]}}`
	for _, tc := range []struct {
		name string
		skip bool
	}{
		{"records exhausted pool", false},
		{"raw metadata suppresses Ops", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resetOpsErrorLoggerStateForTest(t)
			db, client := tier223SQLiteLedger(t, template, service.PlatformAntigravity)
			t.Cleanup(func() { StopOpsErrorLogWorkers() })
			_, err := db.Exec(`INSERT INTO accounts(id,name,platform,type,credentials,extra,status,schedulable) VALUES(5,'second','antigravity','oauth','{}','{}','active',1)`)
			require.NoError(t, err)
			_, err = db.Exec(`UPDATE accounts SET credentials=json_object('access_token','fixture-' || id,'project_id','project-' || id,'expires_at',?) WHERE id IN (3,5)`,
				time.Now().Add(time.Hour).UTC().Format(time.RFC3339))
			require.NoError(t, err)
			_, err = db.Exec(`INSERT INTO account_groups(account_id,group_id,priority,created_at) VALUES(3,4,1,CURRENT_TIMESTAMP),(5,4,2,CURRENT_TIMESTAMP)`)
			require.NoError(t, err)

			upstreamRequests := make(chan string, 16)
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				upstreamRequests <- r.Header.Get("Authorization")
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("X-Request-Id", strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = io.WriteString(w, quotaBody)
			}))
			t.Cleanup(upstream.Close)
			target, err := url.Parse(upstream.URL)
			require.NoError(t, err)
			transport := tier223LocalHTTP{client: upstream.Client(), target: target}

			cfg := &config.Config{RunMode: config.RunModeSimple, Ops: config.OpsConfig{Enabled: true}}
			groupID := int64(4)
			group := &service.Group{ID: groupID, Platform: service.PlatformAntigravity, Status: service.StatusActive, Hydrated: true, RateMultiplier: 1}
			key := &service.APIKey{ID: 2, UserID: 1, GroupID: &groupID, Group: group, User: &service.User{ID: 1, Balance: 10, Status: service.StatusActive}}
			repo := repository.NewAccountRepository(client, db, nil)
			billing := service.NewBillingCacheService(nil, nil, nil, nil, nil, nil, cfg, nil)
			t.Cleanup(billing.Stop)
			concurrency := service.NewConcurrencyService(&fakeConcurrencyCache{})
			gateway := service.NewGatewayService(repo, &fakeGroupRepo{group: group}, repository.NewUsageLogRepository(nil, db), repository.NewUsageBillingRepository(nil, db), nil, nil, nil, nil, cfg,
				nil, concurrency, service.NewBillingService(cfg, nil), nil, nil, nil, transport, &service.DeferredService{}, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
			antigravityGateway := service.NewAntigravityGatewayService(repo, nil, nil, service.NewAntigravityTokenProvider(repo, nil, nil), nil, transport, nil, nil)
			ruleRepo := repository.NewErrorPassthroughRepository(client)
			if tc.skip {
				_, err = ruleRepo.Create(context.Background(), &model.ErrorPassthroughRule{
					Name: "suppress quota fixture", Enabled: true, ErrorCodes: []int{429}, Keywords: []string{rawMarker},
					MatchMode: model.MatchModeAll, Platforms: []string{service.PlatformAntigravity}, PassthroughCode: true, PassthroughBody: true, SkipMonitoring: true,
				})
				require.NoError(t, err)
			}
			rules := service.NewErrorPassthroughService(ruleRepo, nil)
			handler := &GatewayHandler{
				gatewayService: gateway, antigravityGatewayService: antigravityGateway, billingCacheService: billing,
				concurrencyHelper: NewConcurrencyHelper(concurrency, SSEPingFormatNone, 0), errorPassthroughService: rules,
				cfg: cfg, maxAccountSwitchesGemini: 1,
			}
			router := gin.New()
			router.Use(OpsErrorLoggerMiddleware(service.NewOpsService(repository.NewOpsRepository(db), nil, cfg, nil, nil, nil, nil, nil, nil, nil, nil)))
			done := make(chan bool, 1)
			router.POST("/antigravity/v1beta/models/*modelAction", middleware.ForcePlatform(service.PlatformAntigravity), func(c *gin.Context) {
				c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), ctxkey.Group, group))
				c.Set(string(middleware.ContextKeyAPIKey), key)
				c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: key.UserID, Concurrency: 1})
				handler.GeminiV1BetaModels(c)
				done <- c.GetBool(service.OpsSkipPassthroughKey)
			})
			server := httptest.NewServer(router)
			t.Cleanup(server.Close)
			start := time.Now()
			resp, err := server.Client().Post(server.URL+"/antigravity/v1beta/models/"+modelID+":generateContent", "application/json",
				strings.NewReader(`{"contents":[{"role":"user","parts":[{"text":"hello"}]}]}`))
			require.NoError(t, err)
			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			require.NoError(t, resp.Body.Close())
			require.Equal(t, http.StatusBadGateway, resp.StatusCode, string(body))
			require.EqualValues(t, http.StatusBadGateway, gjson.GetBytes(body, "error.code").Int())
			require.Equal(t, "Upstream service temporarily unavailable", gjson.GetBytes(body, "error.message").String())
			require.NotContains(t, string(body), rawMarker)
			require.Len(t, upstreamRequests, 2)
			require.ElementsMatch(t, []string{"Bearer fixture-3", "Bearer fixture-5"}, []string{<-upstreamRequests, <-upstreamRequests})
			require.Equal(t, tc.skip, <-done)
			for _, id := range []int64{3, 5} {
				for _, scope := range []string{upstreamModel, "antigravity:gemini"} {
					var reset string
					path := `$.model_rate_limits."` + scope + `".rate_limit_reset_at`
					require.NoError(t, db.QueryRow(`SELECT json_extract(extra, ?) FROM accounts WHERE id=?`, path, id).Scan(&reset))
					resetAt, err := time.Parse(time.RFC3339, reset)
					require.NoError(t, err)
					require.WithinDuration(t, start.Add(2*time.Hour), resetAt, 5*time.Second)
				}
			}
			require.True(t, StopOpsErrorLogWorkers())
			var logs, usage, dedup int
			require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM ops_error_logs WHERE status_code=502`).Scan(&logs))
			require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM usage_logs`).Scan(&usage))
			require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM usage_billing_dedup`).Scan(&dedup))
			if tc.skip {
				require.Zero(t, logs)
			} else {
				require.Equal(t, 1, logs)
				var events string
				require.NoError(t, db.QueryRow(`SELECT upstream_errors FROM ops_error_logs WHERE status_code=502`).Scan(&events))
				attempts := gjson.Parse(events).Array()
				require.Len(t, attempts, 2)
				require.NotContains(t, events, rawMarker)
				for i, id := range []int64{3, 5} {
					require.Equal(t, id, attempts[i].Get("account_id").Int())
					require.EqualValues(t, http.StatusTooManyRequests, attempts[i].Get("upstream_status_code").Int())
					require.Equal(t, "failover", attempts[i].Get("kind").String())
				}
			}
			require.Zero(t, usage)
			require.Zero(t, dedup)
		})
	}
}

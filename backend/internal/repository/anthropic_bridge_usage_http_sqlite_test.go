//go:build unit

package repository

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

const anthropicBridgeUsageFixture = `event: message_start
data: {"type":"message_start","message":{"id":"msg_fixture","type":"message","role":"assistant","model":"claude-sonnet-4-6","content":[],"usage":{"input_tokens":11,"output_tokens":1}}}

event: content_block_start
data: {"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}

event: content_block_delta
data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"fixture"}}

event: content_block_stop
data: {"type":"content_block_stop","index":0}

event: message_delta
data: {"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":7}}

event: message_stop
data: {"type":"message_stop"}

`

func TestAnthropicBridgeUsageHTTPToSQLite(t *testing.T) {
	ctx := context.Background()
	db := openUsageStatsSQLite(t)
	require.NoError(t, EnsureSQLiteAuxTables(ctx, db))
	entClient := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.SQLite, db)))
	t.Cleanup(func() { _ = entClient.Close() })
	redisServer := miniredis.RunT(t)
	redisClient := redis.NewClient(&redis.Options{Addr: redisServer.Addr()})
	t.Cleanup(func() { _ = redisClient.Close() })
	scheduler := NewSchedulerCache(redisClient)
	accounts := newAccountRepositoryWithSQL(entClient, db, scheduler)
	usageLogs := newUsageLogRepositoryWithSQL(entClient, db)
	cfg := &config.Config{Security: config.SecurityConfig{URLAllowlist: config.URLAllowlistConfig{AllowInsecureHTTP: true}}}
	usage := service.NewAccountUsageService(accounts, usageLogs, nil, nil, nil, nil, nil, nil, service.NewUsageCache(), nil, nil)
	limits := service.NewRateLimitService(accounts, usageLogs, cfg, nil, nil)
	gateway := service.NewGatewayService(accounts, nil, usageLogs, nil, nil, nil, nil, nil, cfg,
		nil, nil, nil, limits, nil, nil, NewHTTPUpstream(cfg), nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)

	fiveReset := time.Now().UTC().Truncate(time.Second).Add(time.Hour)
	weekReset := fiveReset.Add(48 * time.Hour)
	type scenario struct {
		name, accountType, headers string
		stream                     bool
		status                     int
		wantFive, wantWeek         bool
		canceled                   bool
	}
	scenarios := []scenario{
		{name: "oauth-stream", accountType: service.AccountTypeOAuth, headers: "both", stream: true, wantFive: true, wantWeek: true},
		{name: "oauth-buffered", accountType: service.AccountTypeOAuth, headers: "both", wantFive: true, wantWeek: true},
		{name: "setup-stream", accountType: service.AccountTypeSetupToken, headers: "both", stream: true, wantFive: true, wantWeek: true},
		{name: "setup-buffered", accountType: service.AccountTypeSetupToken, headers: "both", wantFive: true, wantWeek: true},
		{name: "api-key", accountType: service.AccountTypeAPIKey, headers: "both"},
		{name: "non-2xx-body", accountType: service.AccountTypeOAuth, headers: "both", status: http.StatusBadRequest},
		{name: "non-2xx-sse", accountType: service.AccountTypeOAuth, headers: "both", stream: true, status: http.StatusFound},
		{name: "missing-headers", accountType: service.AccountTypeSetupToken},
		{name: "malformed-headers", accountType: service.AccountTypeSetupToken, headers: "malformed"},
		{name: "weekly-only", accountType: service.AccountTypeSetupToken, headers: "weekly", wantWeek: true},
		{name: "five-hour-only", accountType: service.AccountTypeSetupToken, headers: "five-hour", wantFive: true},
		{name: "canceled", accountType: service.AccountTypeOAuth, headers: "both", stream: true, canceled: true},
	}

	for _, path := range []string{"/v1/chat/completions", "/v1/responses"} {
		for _, tc := range scenarios {
			t.Run(strings.TrimPrefix(path, "/v1/")+"/"+tc.name, func(t *testing.T) {
				clientCtx, cancelClient := context.WithTimeout(ctx, 5*time.Second)
				defer cancelClient()
				requestCtx := make(chan context.Context, 1)
				var wireRequests atomic.Int32
				upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					wireRequests.Add(1)
					if r.Method != http.MethodPost || r.URL.Path != "/v1/messages" {
						t.Errorf("unexpected upstream request %s %s", r.Method, r.URL.Path)
					}
					if tc.accountType == service.AccountTypeAPIKey {
						if r.Header.Get("X-Api-Key") != "fixture" {
							t.Error("API key requests must use the existing key header")
						}
					} else if r.Header.Get("Authorization") != "Bearer fixture" {
						t.Error("subscription requests must use the existing bearer header")
					}
					if tc.canceled {
						cancelClient()
						incoming := <-requestCtx
						select {
						case <-incoming.Done():
						case <-time.After(2 * time.Second):
							t.Error("gateway did not receive the downstream cancellation")
						}
					}
					if tc.headers == "both" || tc.headers == "five-hour" {
						w.Header().Set("anthropic-ratelimit-unified-5h-status", "allowed")
						w.Header().Set("anthropic-ratelimit-unified-5h-reset", strconv.FormatInt(fiveReset.Unix(), 10))
						w.Header().Set("anthropic-ratelimit-unified-5h-utilization", "0.23")
					}
					if tc.headers == "both" || tc.headers == "weekly" {
						w.Header().Set("anthropic-ratelimit-unified-7d-reset", strconv.FormatInt(weekReset.Unix(), 10))
						w.Header().Set("anthropic-ratelimit-unified-7d-utilization", "0.41")
					}
					if tc.headers == "malformed" {
						w.Header().Set("anthropic-ratelimit-unified-5h-utilization", "invalid")
						w.Header().Set("anthropic-ratelimit-unified-7d-reset", "invalid")
						w.Header().Set("anthropic-ratelimit-unified-7d-utilization", "invalid")
					}
					if tc.status == http.StatusBadRequest {
						w.Header().Set("Content-Type", "application/json")
						w.WriteHeader(tc.status)
						_, _ = io.WriteString(w, `{"error":{"type":"invalid_request_error","message":"fixture error"}}`)
						return
					}
					w.Header().Set("Content-Type", "text/event-stream")
					if tc.status != 0 {
						w.WriteHeader(tc.status)
					}
					_, _ = io.WriteString(w, anthropicBridgeUsageFixture)
				}))
				defer upstream.Close()
				credentials := map[string]any{"access_token": "fixture"}
				extra := map[string]any{"custom_base_url_enabled": true, "custom_base_url": upstream.URL, "unrelated": "preserved"}
				if tc.accountType == service.AccountTypeAPIKey {
					credentials = map[string]any{"api_key": "fixture", "base_url": upstream.URL}
				}
				row, err := entClient.Account.Create().SetName(t.Name()).SetPlatform(service.PlatformAnthropic).
					SetType(tc.accountType).SetStatus(service.StatusActive).SetSchedulable(true).
					SetCredentials(credentials).SetExtra(extra).Save(ctx)
				require.NoError(t, err)
				account, err := accounts.GetByID(ctx, row.ID)
				require.NoError(t, err)
				require.NoError(t, scheduler.SetAccount(ctx, account))

				body := fmt.Sprintf(`{"model":"claude-sonnet-4-6","stream":%t,"messages":[{"role":"user","content":"hello"}]}`, tc.stream)
				forward := gateway.ForwardAsChatCompletions
				if path == "/v1/responses" {
					body = fmt.Sprintf(`{"model":"claude-sonnet-4-6","stream":%t,"input":"hello"}`, tc.stream)
					forward = gateway.ForwardAsResponses
				}
				finished := make(chan error, 1)
				router := gin.New()
				router.POST(path, func(c *gin.Context) {
					requestCtx <- c.Request.Context()
					raw, readErr := io.ReadAll(c.Request.Body)
					if readErr != nil {
						finished <- readErr
						return
					}
					_, forwardErr := forward(c.Request.Context(), c, account, raw, nil)
					finished <- forwardErr
				})
				server := httptest.NewServer(router)
				defer server.Close()
				req, err := http.NewRequestWithContext(clientCtx, http.MethodPost, server.URL+path, strings.NewReader(body))
				require.NoError(t, err)
				res, err := server.Client().Do(req)
				if tc.canceled {
					require.ErrorIs(t, err, context.Canceled)
				} else {
					require.NoError(t, err)
					payload, readErr := io.ReadAll(res.Body)
					require.NoError(t, res.Body.Close())
					require.NoError(t, readErr)
					if tc.status == http.StatusBadRequest {
						require.GreaterOrEqual(t, res.StatusCode, 400)
					} else {
						require.Equal(t, http.StatusOK, res.StatusCode)
						require.Contains(t, string(payload), "fixture")
					}
				}
				select {
				case forwardErr := <-finished:
					if tc.status == http.StatusBadRequest {
						require.Error(t, forwardErr)
					} else if !tc.canceled {
						require.NoError(t, forwardErr)
					}
				case <-time.After(5 * time.Second):
					t.Fatal("gateway did not finish the request")
				}
				require.EqualValues(t, 1, wireRequests.Load())

				persisted, err := accounts.GetByID(ctx, row.ID)
				require.NoError(t, err)
				cached, err := scheduler.GetAccount(ctx, row.ID)
				require.NoError(t, err)
				require.NotNil(t, cached)
				for _, actual := range []*service.Account{persisted, cached} {
					require.True(t, actual.IsSchedulable())
					require.Nil(t, actual.RateLimitResetAt)
					if tc.wantFive {
						require.NotNil(t, actual.SessionWindowStart)
						require.NotNil(t, actual.SessionWindowEnd)
						require.True(t, fiveReset.Add(-5*time.Hour).Equal(*actual.SessionWindowStart))
						require.True(t, fiveReset.Equal(*actual.SessionWindowEnd))
						require.Equal(t, "allowed", actual.SessionWindowStatus)
						require.Equal(t, 0.23, actual.Extra["session_window_utilization"])
					} else {
						require.Nil(t, actual.SessionWindowEnd)
						require.Nil(t, actual.Extra["session_window_utilization"])
					}
					if tc.wantWeek {
						require.Equal(t, 0.41, actual.Extra["passive_usage_7d_utilization"])
						require.EqualValues(t, weekReset.Unix(), actual.Extra["passive_usage_7d_reset"])
					} else {
						require.Nil(t, actual.Extra["passive_usage_7d_utilization"])
					}
					require.Equal(t, tc.wantFive || tc.wantWeek, actual.GetExtraString("passive_usage_sampled_at") != "")
				}
				require.Equal(t, "preserved", persisted.Extra["unrelated"])
				var outbox int
				require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM scheduler_outbox WHERE account_id=?`, row.ID).Scan(&outbox))
				if tc.wantFive {
					require.Positive(t, outbox)
				} else {
					require.Zero(t, outbox)
				}
				if tc.wantWeek {
					info, err := usage.GetPassiveUsage(ctx, row.ID)
					require.NoError(t, err)
					require.NotNil(t, info.SevenDay)
					require.InDelta(t, 41, info.SevenDay.Utilization, 1e-10)
				}
			})
		}
	}
}

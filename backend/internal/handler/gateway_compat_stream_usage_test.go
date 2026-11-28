//go:build unit

package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"
	middleware "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type compatStreamUsageUpstream struct {
	service.HTTPUpstream
	response     *http.Response
	calls        int
	cancelClient context.CancelFunc
}

func (u *compatStreamUsageUpstream) DoWithTLS(*http.Request, string, int64, int, *tlsfingerprint.Profile) (*http.Response, error) {
	u.calls++
	if u.cancelClient != nil {
		u.cancelClient()
	}
	return u.response, nil
}

type compatStreamUsageBillingRepo struct {
	service.UsageBillingRepository
	mu       sync.Mutex
	commands []*service.UsageBillingCommand
}

type compatStreamEligibilityCache struct{ service.BillingCache }

func (*compatStreamEligibilityCache) GetUserBalance(context.Context, int64) (float64, error) {
	return 100, nil
}

type compatStreamRateLimitRepo struct{ service.AccountRepository }

func (*compatStreamRateLimitRepo) SetOverloaded(context.Context, int64, time.Time) error {
	return nil
}

func (r *compatStreamUsageBillingRepo) Apply(ctx context.Context, cmd *service.UsageBillingCommand) (*service.UsageBillingApplyResult, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.commands = append(r.commands, cmd)
	if r.UsageBillingRepository != nil {
		return r.UsageBillingRepository.Apply(ctx, cmd)
	}
	return &service.UsageBillingApplyResult{Applied: true}, nil
}

const compatStreamUsagePartialStream = "event: message_start\n" +
	`data: {"type":"message_start","message":{"id":"msg_1","type":"message","role":"assistant","content":[],"model":"claude-sonnet-4.5","usage":{"input_tokens":12,"output_tokens":1,"output_tokens_details":{"thinking_tokens":1}}}}` + "\n\n" +
	"event: content_block_start\n" +
	`data: {"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}` + "\n\n" +
	"event: content_block_delta\n" +
	`data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"partial"}}` + "\n\n"

const compatStreamUsageCompletion = "event: content_block_stop\n" +
	`data: {"type":"content_block_stop","index":0}` + "\n\n" +
	"event: message_delta\n" +
	`data: {"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":7}}` + "\n\n" +
	"event: message_stop\n" +
	`data: {"type":"message_stop"}` + "\n\n"

type compatStreamUsageRun struct {
	rec         *httptest.ResponseRecorder
	upstream    *compatStreamUsageUpstream
	usageRepo   *openAIWSUsageHandlerUsageLogRepoStub
	billingRepo *compatStreamUsageBillingRepo
}

// runCompatStreamUsageHandler 经 GatewayHandler 转发一次流式请求；上游写完 upstreamStream 后，
// closeUpstream 为 false 时保持连接不再发送数据。
func runCompatStreamUsageHandler(t *testing.T, endpoint, upstreamStream string, closeUpstream bool) compatStreamUsageRun {
	return runCompatStreamUsageHandlerWithLedger(t, endpoint, upstreamStream, closeUpstream, nil, false)
}

func runCompatStreamUsageHandlerWithLedger(t *testing.T, endpoint, upstreamStream string, closeUpstream bool, ledger service.UsageBillingRepository, cancelDuringUpstream bool) compatStreamUsageRun {
	t.Helper()
	cfg := &config.Config{Gateway: config.GatewayConfig{StreamDataIntervalTimeout: 1}}
	groupID := int64(9300)
	group := &service.Group{ID: groupID, Hydrated: true, Platform: service.PlatformAnthropic, Status: service.StatusActive, RateMultiplier: 1}
	account := &service.Account{
		ID: 9301, Platform: service.PlatformAnthropic, Type: service.AccountTypeAPIKey,
		Status: service.StatusActive, Schedulable: true, Concurrency: 1,
		Credentials:   map[string]any{"api_key": "test-key"},
		Extra:         map[string]any{"quota_limit": 10.0},
		AccountGroups: []service.AccountGroup{{AccountID: 9301, GroupID: groupID}},
	}
	snapshot := service.NewSchedulerSnapshotService(&fakeSchedulerCache{accounts: []*service.Account{account}}, nil, nil, nil, nil)
	run := compatStreamUsageRun{
		rec:         httptest.NewRecorder(),
		usageRepo:   &openAIWSUsageHandlerUsageLogRepoStub{created: make(chan *service.UsageLog, 2)},
		billingRepo: &compatStreamUsageBillingRepo{UsageBillingRepository: ledger},
	}
	billingCache := service.NewBillingCacheService(&compatStreamEligibilityCache{}, nil, nil, nil, nil, nil, cfg, nil)
	t.Cleanup(billingCache.Stop)

	pr, pw := io.Pipe()
	t.Cleanup(func() { _ = pr.Close(); _ = pw.Close() })
	go func() {
		_, _ = io.WriteString(pw, upstreamStream)
		if closeUpstream {
			_ = pw.Close()
		}
	}()
	run.upstream = &compatStreamUsageUpstream{response: &http.Response{
		StatusCode: http.StatusOK, Body: pr,
		Header: http.Header{"X-Request-Id": []string{"compat-stream-usage"}},
	}}
	gw := service.NewGatewayService(
		nil, &fakeGroupRepo{group: group}, run.usageRepo, run.billingRepo, nil, nil, nil, nil, cfg,
		snapshot, nil, service.NewBillingService(cfg, nil), service.NewRateLimitService(&compatStreamRateLimitRepo{}, nil, cfg, nil, nil), nil, nil, run.upstream,
		&service.DeferredService{}, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
	)
	h := &GatewayHandler{
		gatewayService: gw, billingCacheService: billingCache, cfg: cfg, maxAccountSwitches: 1,
		concurrencyHelper: NewConcurrencyHelper(service.NewConcurrencyService(&fakeConcurrencyCache{}), SSEPingFormatClaude, 0),
	}

	body := `{"model":"claude-sonnet-4.5","stream":true,"input":"hello"}`
	if endpoint == "chat/completions" || endpoint == "messages" {
		body = `{"model":"claude-sonnet-4.5","stream":true,"messages":[{"role":"user","content":"hello"}]}`
	}
	apiKey := &service.APIKey{ID: 9302, UserID: 9303, GroupID: &groupID, Group: group, User: &service.User{ID: 9303, Balance: 100}}
	handle := func(c *gin.Context) {
		if cancelDuringUpstream {
			ctx, cancel := context.WithCancel(c.Request.Context())
			defer cancel()
			c.Request = c.Request.WithContext(ctx)
			run.upstream.cancelClient = cancel
		}
		c.Set(string(middleware.ContextKeyAPIKey), apiKey)
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 9303})
		switch endpoint {
		case "messages":
			h.Messages(c)
		case "chat/completions":
			h.ChatCompletions(c)
		default:
			h.Responses(c)
		}
	}
	path := "/v1/" + endpoint
	if endpoint == "messages" {
		finished := make(chan struct{})
		router := gin.New()
		router.POST(path, func(c *gin.Context) {
			defer close(finished)
			handle(c)
		})
		server := httptest.NewServer(router)
		defer server.Close()
		resp, err := server.Client().Post(server.URL+path, "application/json", strings.NewReader(body))
		require.NoError(t, err)
		_, err = io.Copy(run.rec.Body, resp.Body)
		require.NoError(t, err)
		require.NoError(t, resp.Body.Close())
		run.rec.Code = resp.StatusCode
		run.rec.HeaderMap = resp.Header.Clone()
		<-finished
	} else {
		c, _ := gin.CreateTestContext(run.rec)
		c.Request = httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(body))
		c.Request.Header.Set("Content-Type", "application/json")
		handle(c)
	}
	return run
}

// compatStreamUsageMarkers 返回成功收尾与终止错误的标记。
func compatStreamUsageMarkers(endpoint string) (success, failure string) {
	if endpoint == "responses" {
		return "event: response.completed", "event: response.failed"
	}
	return "[DONE]", `data: {"error":`
}

func TestGatewayCompatibilityHandlers_StreamUsageRecordedOnceWithTerminalEvent(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, endpoint := range []string{"chat/completions", "responses"} {
		for _, tc := range []struct {
			name       string
			completion string
			wantOutput int
		}{
			{name: "complete", completion: compatStreamUsageCompletion, wantOutput: 7},
			{name: "idle_before_message_stop", wantOutput: 1},
		} {
			t.Run(endpoint+"/"+tc.name, func(t *testing.T) {
				successMarker, failureMarker := compatStreamUsageMarkers(endpoint)
				wantMarker, denyMarker := successMarker, failureMarker
				if tc.completion == "" {
					wantMarker, denyMarker = failureMarker, successMarker
				}

				run := runCompatStreamUsageHandler(t, endpoint, compatStreamUsagePartialStream+tc.completion, tc.completion != "")

				require.Equal(t, 1, run.upstream.calls)
				out := run.rec.Body.String()
				require.Contains(t, out, "partial")
				require.Contains(t, out, wantMarker)
				require.NotContains(t, out, denyMarker)
				require.Equal(t, 1, strings.Count(out, wantMarker), "exactly one terminal event")
				require.NotContains(t, out, `data: {"type":"error"`, "the handler must not append a fallback frame")
				if tc.completion == "" {
					require.Contains(t, out, "stream_timeout")
				}

				run.billingRepo.mu.Lock()
				defer run.billingRepo.mu.Unlock()
				require.Len(t, run.billingRepo.commands, 1, "usage must be settled exactly once")
				require.Equal(t, 12, run.billingRepo.commands[0].InputTokens)
				require.Equal(t, tc.wantOutput, run.billingRepo.commands[0].OutputTokens)
				require.Len(t, run.usageRepo.created, 1)
			})
		}
	}
}

func TestGatewayCompatibilityHandlers_IdleBeforeAnyEventWritesStreamError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, endpoint := range []string{"chat/completions", "responses"} {
		t.Run(endpoint, func(t *testing.T) {
			successMarker, failureMarker := compatStreamUsageMarkers(endpoint)

			run := runCompatStreamUsageHandler(t, endpoint, "", false)

			require.Equal(t, 1, run.upstream.calls)
			require.Equal(t, http.StatusOK, run.rec.Code)
			require.Equal(t, "text/event-stream", run.rec.Header().Get("Content-Type"))
			out := run.rec.Body.String()
			require.Equal(t, 1, strings.Count(out, failureMarker), "exactly one terminal event")
			require.NotContains(t, out, `data: {"type":"error"`, "the handler must not append a fallback frame")
			require.Contains(t, out, "stream_timeout")
			require.NotContains(t, out, successMarker)

			run.billingRepo.mu.Lock()
			defer run.billingRepo.mu.Unlock()
			require.Empty(t, run.billingRepo.commands, "no usage was observed")
			require.Empty(t, run.usageRepo.created)
		})
	}
}

func TestGatewayCompatibilityHandlers_UpstreamErrorEventAfterOutputIsBilledOnce(t *testing.T) {
	gin.SetMode(gin.TestMode)
	upstreamError := "event: error\n" + `data: {"type":"error","error":{"type":"overloaded_error","message":"Overloaded"}}` + "\n\n"
	for _, endpoint := range []string{"chat/completions", "responses"} {
		t.Run(endpoint, func(t *testing.T) {
			successMarker, failureMarker := compatStreamUsageMarkers(endpoint)

			run := runCompatStreamUsageHandler(t, endpoint, compatStreamUsagePartialStream+upstreamError, true)

			require.Equal(t, 1, run.upstream.calls)
			out := run.rec.Body.String()
			require.Contains(t, out, "partial")
			require.Equal(t, 1, strings.Count(out, failureMarker), "exactly one terminal event")
			require.NotContains(t, out, `data: {"type":"error"`, "the handler must not append a fallback frame")
			require.Contains(t, out, "Overloaded")
			require.NotContains(t, out, successMarker)

			run.billingRepo.mu.Lock()
			defer run.billingRepo.mu.Unlock()
			require.Len(t, run.billingRepo.commands, 1, "observed usage after visible output must be settled once")
			require.Equal(t, 12, run.billingRepo.commands[0].InputTokens)
			require.Equal(t, 1, run.billingRepo.commands[0].OutputTokens)
			require.Len(t, run.usageRepo.created, 1)
		})
	}
}

func TestGatewayCompatibilityHandlers_PreOutputOverloadDoesNotBill(t *testing.T) {
	gin.SetMode(gin.TestMode)
	start := compatStreamUsagePartialStream[:strings.Index(compatStreamUsagePartialStream, "event: content_block_start")]
	errFrame := "event: error\ndata: {\"type\":\"error\",\"error\":{\"type\":\"overloaded_error\",\"message\":\"Overloaded\"}}\n\n"
	for _, endpoint := range []string{"chat/completions", "responses"} {
		t.Run(endpoint, func(t *testing.T) {
			run := runCompatStreamUsageHandler(t, endpoint, "event: ping\ndata: {\"type\":\"ping\"}\n\n"+start+errFrame, true)
			require.Equal(t, 1, run.upstream.calls)
			require.Empty(t, run.billingRepo.commands, "pre-output failover attempts must not be billed")
			require.Empty(t, run.usageRepo.created)
			require.NotContains(t, run.rec.Body.String(), "response.created")
			if endpoint == "chat/completions" {
				require.Contains(t, run.rec.Body.String(), ": ping\n\n")
				require.Equal(t, 1, strings.Count(run.rec.Body.String(), `data: {"error":`), "exhaustion after a transport comment must finish with a Chat SSE error")
			} else {
				require.GreaterOrEqual(t, run.rec.Code, http.StatusBadRequest)
			}
		})
	}
}

func TestCompatibilityExhaustionAfterCommentWritesOneProtocolFailure(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, responses := range []bool{false, true} {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Writer.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(c.Writer, ": waiting\n\n")
		c.Writer.Flush()
		failure := &service.UpstreamFailoverError{StatusCode: http.StatusServiceUnavailable, SafeToFailoverAfterWrite: true}
		h := &GatewayHandler{}
		if responses {
			h.handleResponsesFailoverExhausted(c, failure, true)
		} else {
			h.handleCCFailoverExhausted(c, failure, true)
		}
		require.True(t, service.IsResponseCommitted(c))
		count := 0
		for _, line := range strings.Split(rec.Body.String(), "\n") {
			if data, ok := strings.CutPrefix(line, "data: "); ok {
				count++
				var payload struct {
					Type           string `json:"type"`
					SequenceNumber *int64 `json:"sequence_number"`
					Response       struct {
						ID        string `json:"id"`
						CreatedAt int64  `json:"created_at"`
						Status    string `json:"status"`
					} `json:"response"`
					Error map[string]any `json:"error"`
				}
				require.NoError(t, json.Unmarshal([]byte(data), &payload))
				if responses {
					require.Equal(t, "response.failed", payload.Type)
					require.NotNil(t, payload.SequenceNumber)
					require.Positive(t, payload.Response.CreatedAt)
					require.NotEmpty(t, payload.Response.ID)
					require.Equal(t, "failed", payload.Response.Status)
				} else {
					require.NotEmpty(t, payload.Error)
				}
			}
		}
		require.Equal(t, 1, count)
	}
}

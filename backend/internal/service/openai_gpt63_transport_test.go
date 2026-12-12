//go:build unit

package service

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"
	coderws "github.com/coder/websocket"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

type astraTCPUpstream struct {
	client      *http.Client
	destination string
}

func (u astraTCPUpstream) Do(r *http.Request, _ string, _ int64, _ int) (*http.Response, error) {
	if u.destination != "" {
		target, err := url.Parse(u.destination)
		if err != nil {
			return nil, err
		}
		r = r.Clone(r.Context())
		r.URL.Scheme = target.Scheme
		r.URL.Host = target.Host
	}
	return u.client.Do(r)
}
func (u astraTCPUpstream) DoWithTLS(r *http.Request, p string, a int64, c int, _ *tlsfingerprint.Profile) (*http.Response, error) {
	return u.Do(r, p, a, c)
}

func TestGPT63TCPHTTPAndSSEUsage(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, passthrough := range []bool{false, true} {
		for _, stream := range []bool{false, true} {
			t.Run(fmt.Sprintf("passthrough=%v/stream=%v", passthrough, stream), func(t *testing.T) {
				seen := make(chan []byte, 1)
				upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					b, _ := io.ReadAll(r.Body)
					seen <- b
					response := `{"id":"resp_astra_tcp","model":"gpt-6.3-astra","status":"completed","service_tier":"priority","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"OK"}]}],"usage":{"input_tokens":120,"output_tokens":10,"input_tokens_details":{"cached_tokens":30,"cache_write_tokens":60,"cache_write_tokens_details":{"ttl_30m_tokens":40,"ttl_12h_tokens":20}}}}`
					if stream {
						w.Header().Set("Content-Type", "text/event-stream")
						fmt.Fprintf(w, "data: {\"type\":\"response.completed\",\"response\":%s}\n\n", response)
					} else {
						w.Header().Set("Content-Type", "application/json")
						fmt.Fprint(w, response)
					}
				}))
				defer upstream.Close()
				account := rawChatCompletionsTestAccount()
				account.Credentials["base_url"] = upstream.URL
				account.Extra = map[string]any{"openai_responses_supported": true, "openai_passthrough": passthrough}
				gateway := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: astraTCPUpstream{client: upstream.Client()}}
				results := make(chan *OpenAIForwardResult, 1)
				errs := make(chan error, 1)
				downstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					b, _ := io.ReadAll(r.Body)
					c, _ := gin.CreateTestContext(w)
					c.Request = r
					SetOpenAIClientTransport(c, OpenAIClientTransportHTTP)
					result, err := gateway.Forward(r.Context(), c, account, b)
					results <- result
					errs <- err
				}))
				defer downstream.Close()
				body := fmt.Sprintf(`{"model":"gpt-6.3-astra","instructions":"Answer briefly","input":"hi","stream":%v,"reasoning":{"effort":"max"},"temperature":0.7,"service_tier":"priority"}`, stream)
				client := &http.Client{Timeout: 5 * time.Second}
				resp, err := client.Post(downstream.URL+"/v1/responses", "application/json", strings.NewReader(body))
				require.NoError(t, err)
				wire, err := io.ReadAll(resp.Body)
				resp.Body.Close()
				require.NoError(t, err)
				require.Equal(t, 200, resp.StatusCode, string(wire))
				require.Contains(t, string(wire), "OK")
				require.NoError(t, <-errs)
				result := <-results
				require.NotNil(t, result)
				outbound := <-seen
				require.Equal(t, "max", gjson.GetBytes(outbound, "reasoning.effort").String())
				require.False(t, gjson.GetBytes(outbound, "temperature").Exists())
				tokens := result.Usage.billingUsageTokens()
				require.Equal(t, 30, tokens.InputTokens)
				require.Equal(t, 40, tokens.CacheCreation30mTokens)
				require.Equal(t, 20, tokens.CacheCreation12hTokens)
				cost, err := NewBillingService(nil, nil).CalculateCostUnified(CostInput{Model: result.Model, Tokens: tokens, ServiceTier: optionalStringValue(result.ServiceTier), RateMultiplier: 1})
				require.NoError(t, err)
				require.InDelta(t, 0.002904, cost.TotalCost, 1e-12)
			})
		}
	}
}

func TestGPT63CacheTTLDetailsAreAuthoritative(t *testing.T) {
	for _, detail := range []string{`{"ttl_30m_tokens":40}`, `{"ttl_30m_tokens":40,"ttl_12h_tokens":21}`, `{"ttl_30m_tokens":40.5,"ttl_12h_tokens":19.5}`, `{"ttl_30m_tokens":-1,"ttl_12h_tokens":61}`} {
		u, ok := extractOpenAIUsageFromJSONBytes([]byte(`{"usage":{"input_tokens":100,"input_tokens_details":{"cache_write_tokens":60,"cache_write_tokens_details":` + detail + `}}}`))
		require.True(t, ok)
		require.Zero(t, u.CacheCreation12hInputTokens)
		require.Equal(t, 60, u.CacheCreationInputTokens)
	}
}

func TestGPT63TCPWebSocketMappedModelAndFollowup(t *testing.T) {
	gin.SetMode(gin.TestMode)
	upstreamFrames := make(chan []byte, 2)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := coderws.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer conn.CloseNow()
		for i := 1; i <= 2; i++ {
			_, b, err := conn.Read(r.Context())
			if err != nil {
				return
			}
			upstreamFrames <- b
			event := fmt.Sprintf(`{"type":"response.completed","response":{"id":"resp_astra_%d","model":"gpt-6.3-astra","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"OK"}]}],"usage":{"input_tokens":1,"output_tokens":1}}}`, i)
			if conn.Write(r.Context(), coderws.MessageText, []byte(event)) != nil {
				return
			}
		}
	}))
	defer upstream.Close()
	cfg := newWSFailLoudTestConfig()
	pool := newOpenAIWSConnPool(cfg)
	defer pool.Close()
	svc := &OpenAIGatewayService{cfg: cfg, cache: &stubGatewayCache{}, openaiWSResolver: NewOpenAIWSProtocolResolver(cfg), openaiWSPool: pool, toolCorrector: NewCodexToolCorrector()}
	account := &Account{ID: 115, Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Concurrency: 1, Status: StatusActive, Schedulable: true, Credentials: map[string]any{"api_key": "sk-test", "base_url": upstream.URL, "model_mapping": map[string]any{"alias": "gpt-6.3-astra"}}, Extra: map[string]any{"responses_websockets_v2_enabled": true}}
	server, done := startWSIngressTestServer(t, svc, account)
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	client, _, err := coderws.Dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http"), nil)
	require.NoError(t, err)
	defer client.CloseNow()
	for _, frame := range []string{`{"type":"response.create","model":"alias","input":[],"reasoning":{"effort":"max"},"temperature":0.3}`, `{"type":"response.create","input":[],"reasoning":{"effort":"max"},"top_p":0.9}`} {
		require.NoError(t, client.Write(ctx, coderws.MessageText, []byte(frame)))
		_, event, err := client.Read(ctx)
		require.NoError(t, err)
		require.Equal(t, "response.completed", gjson.GetBytes(event, "type").String())
		actual := <-upstreamFrames
		require.Equal(t, "gpt-6.3-astra", gjson.GetBytes(actual, "model").String())
		require.Equal(t, "max", gjson.GetBytes(actual, "reasoning.effort").String())
		require.False(t, gjson.GetBytes(actual, "temperature").Exists())
		require.False(t, gjson.GetBytes(actual, "top_p").Exists())
	}
	client.CloseNow()
	select {
	case <-done:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
}

func TestGPT63RecordUsageKeepsTTLAndIndependentAccountCost(t *testing.T) {
	repo := &openAIRecordUsageLogRepoStub{inserted: true}
	svc := newOpenAIRecordUsageServiceForTest(repo, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{}, nil)
	svc.channelService = newTestChannelServiceForStats(t, &Channel{ID: 1, Status: StatusActive}, 17, PlatformOpenAI)
	group := &Group{ID: 17, Platform: PlatformOpenAI, RateMultiplier: 1}
	input, output, cacheWrite, cacheRead := 9e-6, 21e-6, 0.0, .3e-6
	group.ModelPricing = []ChannelModelPricing{{Models: []string{"gpt-6.3-astra"}, InputPrice: &input, OutputPrice: &output, CacheWritePrice: &cacheWrite, CacheReadPrice: &cacheRead}}
	svc.resolver = NewModelPricingResolver(svc.channelService, svc.billingService)
	tier := "priority"
	err := svc.RecordUsage(context.Background(), &OpenAIRecordUsageInput{
		Result: &OpenAIForwardResult{RequestID: "astra-independent-ttl", Model: "gpt-6.3-astra", UpstreamModel: "gpt-6.3-astra", ServiceTier: &tier,
			Usage: OpenAIUsage{InputTokens: 120, OutputTokens: 10, CacheCreationInputTokens: 60, CacheCreation30mInputTokens: 40, CacheCreation12hInputTokens: 20, CacheReadInputTokens: 30}},
		APIKey: &APIKey{ID: 1007, GroupID: i64p(17), Group: group}, User: &User{ID: 2007}, Account: &Account{ID: 3007, Platform: PlatformOpenAI, Type: AccountTypeAPIKey},
	})
	require.NoError(t, err)
	require.NotNil(t, repo.lastLog)
	require.Zero(t, repo.lastLog.CacheCreationCost)
	require.NotNil(t, repo.lastLog.AccountStatsCost)
	require.InDelta(t, .002904, *repo.lastLog.AccountStatsCost, 1e-12)
}

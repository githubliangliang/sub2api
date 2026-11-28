//go:build unit

package service

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestAntigravityForwardEntriesPropagateExhaustedQuota(t *testing.T) {
	setupBare429Test(t)
	gin.SetMode(gin.TestMode)
	const claudeHistory = `{"model":"claude-sonnet-4-6","max_tokens":4096,"thinking":{"type":"enabled","budget_tokens":2048},"messages":[
		{"role":"user","content":"find a file"},
		{"role":"assistant","content":[{"type":"thinking","thinking":"check path","signature":"fixture_sig"},{"type":"tool_use","name":"read_file","id":"tool_a","input":{"path":"main.go"}}]},
		{"role":"user","content":[{"type":"tool_result","tool_use_id":"tool_a","content":"found it"}]}
	]}`
	const quota = `{"error":{"code":429,"message":"Quota exhausted","status":"RESOURCE_EXHAUSTED","details":[{"@type":"type.googleapis.com/google.rpc.ErrorInfo","reason":"QUOTA_EXHAUSTED","metadata":{"quotaResetDelay":"2h0m0s"}}]}}`
	const badSignature = `Corrupted thought signature.`
	for _, tc := range []struct {
		name, protocol, model string
		body                  string
		rejections            []string
		wantOpsKinds          []string
	}{
		{"Claude second signature retry", "messages", "claude-sonnet-4-6", claudeHistory,
			[]string{badSignature, badSignature}, []string{"signature_error", "signature_retry_thinking-only", "failover"}},
		{"Claude budget retry", "messages", "claude-sonnet-4-6", `{"model":"claude-sonnet-4-6","max_tokens":4096,"thinking":{"type":"enabled","budget_tokens":512},"messages":[{"role":"user","content":"test"}]}`,
			[]string{"thinking budget_tokens must be >= 1024"}, []string{"budget_constraint_error", "failover"}},
		{"Gemini Responses", "responses", "gemini-3.1-pro-high", `{"model":"gemini-3.1-pro-high","input":"test","stream":true}`, nil, []string{"failover"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			upstream := &queuedHTTPUpstreamStub{}
			for _, rejection := range tc.rejections {
				upstream.responses = append(upstream.responses, &http.Response{
					StatusCode: http.StatusBadRequest,
					Header:     http.Header{"X-Request-Id": []string{"rectifier-fixture"}},
					Body:       io.NopCloser(strings.NewReader(fmt.Sprintf(`{"error":{"code":400,"message":%q,"status":"INVALID_ARGUMENT"}}`, rejection))),
				})
			}
			upstream.responses = append(upstream.responses, &http.Response{
				StatusCode: http.StatusTooManyRequests,
				Header:     http.Header{"X-Request-Id": []string{"quota-fixture"}},
				Body:       io.NopCloser(strings.NewReader(quota)),
			})
			repo := &stubAntigravityAccountRepo{}
			svc := newAntigravityCompatService(config.GatewayConfig{MaxLineSize: defaultMaxLineSize}, upstream)
			svc.accountRepo = repo
			account := newAntigravityCompatAccount(AccountTypeOAuth)
			c, recorder := newAntigravityCompatContext(http.MethodPost, "/v1/"+tc.protocol, []byte(tc.body))
			var result *ForwardResult
			var err error
			start := time.Now()
			if tc.protocol == "messages" {
				result, err = svc.Forward(c.Request.Context(), c, account, []byte(tc.body), true)
			} else {
				result, err = svc.ForwardAsResponses(c.Request.Context(), c, account, []byte(tc.body), nil)
			}
			require.Nil(t, result)
			var failover *UpstreamFailoverError
			require.ErrorAs(t, err, &failover)
			require.Equal(t, http.StatusServiceUnavailable, failover.StatusCode)
			require.Equal(t, tc.protocol == "messages", failover.ForceCacheBilling)
			require.Empty(t, failover.ResponseBody)
			require.False(t, c.Writer.Written())
			require.Empty(t, recorder.Body.String())
			require.Len(t, upstream.requestBodies, len(tc.rejections)+1)
			var cooledModels []string
			for _, call := range repo.modelRateLimitCalls {
				cooledModels = append(cooledModels, call.modelKey)
				require.Equal(t, account.ID, call.accountID)
				require.WithinDuration(t, start.Add(2*time.Hour), call.resetAt, 2*time.Second)
			}
			wantCooledModels := []string{tc.model}
			if tc.protocol == "responses" {
				wantCooledModels = append(wantCooledModels, antigravityGeminiModelRateLimitKey)
			}
			require.ElementsMatch(t, wantCooledModels, cooledModels)
			value, ok := c.Get(OpsUpstreamErrorsKey)
			require.True(t, ok)
			ops, ok := value.([]*OpsUpstreamErrorEvent)
			require.True(t, ok)
			var kinds []string
			for _, event := range ops {
				kinds = append(kinds, event.Kind)
			}
			require.Equal(t, tc.wantOpsKinds, kinds)
			require.Equal(t, http.StatusTooManyRequests, ops[len(ops)-1].UpstreamStatusCode)
			require.Equal(t, "quota-fixture", ops[len(ops)-1].UpstreamRequestID)
		})
	}
}

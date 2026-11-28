//go:build unit

package service

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestHandleSmartRetry_LastRetryInfoControlsCooldown(t *testing.T) {
	const model = "gemini-3-flash"
	for _, tt := range []struct {
		name, retryModel string
		delay, want      time.Duration
	}{
		{"same model short delay", model, 5 * time.Second, 5 * time.Second},
		{"same model long delay", model, time.Minute, time.Minute},
		{"different model", "gemini-3-pro", time.Minute, time.Second},
	} {
		t.Run(tt.name, func(t *testing.T) {
			makeBody := func(model string, delay time.Duration) string {
				return fmt.Sprintf(`{"error":{"status":"RESOURCE_EXHAUSTED","details":[{"@type":"type.googleapis.com/google.rpc.ErrorInfo","reason":"RATE_LIMIT_EXCEEDED","metadata":{"model":%q}},{"@type":"type.googleapis.com/google.rpc.RetryInfo","retryDelay":%q}]}}`, model, delay.String())
			}
			first := []byte(makeBody(model, time.Second))
			upstream := &mockSmartRetryUpstream{
				responses: []*http.Response{{StatusCode: http.StatusTooManyRequests, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(makeBody(tt.retryModel, tt.delay)))}},
				errors:    []error{nil},
			}
			repo := &stubAntigravityAccountRepo{}
			account := &Account{ID: 2, Type: AccountTypeOAuth, Platform: PlatformAntigravity}
			params := antigravityRetryLoopParams{
				ctx: context.Background(), prefix: "[test]", account: account,
				accessToken: "synthetic-test-token", action: "generateContent", body: []byte(`{"input":"test"}`),
				httpUpstream: upstream, accountRepo: repo,
			}
			resp := &http.Response{StatusCode: http.StatusTooManyRequests, Header: http.Header{}, Body: io.NopCloser(bytes.NewReader(first))}
			start := time.Now()
			result := (&AntigravityGatewayService{}).handleSmartRetry(params, resp, first, "https://ag-1.test", 0, []string{"https://ag-1.test"})
			end := time.Now()
			require.NotNil(t, result)
			require.NotNil(t, result.switchError)
			require.Len(t, upstream.calls, 1, "the final reset must not cause another retry")
			require.Len(t, repo.modelRateLimitCalls, 2)
			for _, call := range repo.modelRateLimitCalls {
				require.False(t, call.resetAt.Before(start.Add(tt.want)), "cooldown must honor the model's reset")
				require.False(t, call.resetAt.After(end.Add(tt.want)), "cooldown must not exceed the model's reset")
			}
		})
	}
}

//go:build unit

package service

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func sendAIStudioChatForTest(t *testing.T, origin string, body []byte) []byte {
	t.Helper()
	upstream := &anthropicHTTPUpstreamRecorder{resp: &http.Response{
		StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(`{}`)),
	}}
	svc := &OpenAIGatewayService{httpUpstream: upstream}
	account := &Account{ID: 26, Platform: PlatformOpenAI, Type: AccountTypeAPIKey,
		Credentials: map[string]any{"base_url": origin, "api_key": "synthetic-key"}}
	c, _ := newOpenAITransportErrTestContext()
	response, err := svc.sendCCUpstreamRequest(context.Background(), c, account,
		origin+"/chat/completions", body, false, "synthetic-key", "", "")
	require.NoError(t, err)
	require.NoError(t, response.Body.Close())
	return upstream.lastBody
}

func TestOpenAIChatAIStudioSignature(t *testing.T) {
	body := []byte(`{"messages":[{"role":"assistant","tool_calls":[{"id":"c","type":"function","function":{"name":"lookup","arguments":"{}"}}]}]}`)
	actual := sendAIStudioChatForTest(t, "https://generativelanguage.googleapis.com/v1beta/openai", body)
	require.Equal(t, "skip_thought_signature_validator", gjson.GetBytes(actual, "messages.0.tool_calls.0.extra_content.google.thought_signature").String())
}

func TestOpenAIChatAIStudioExistingSignatureControl(t *testing.T) {
	body := []byte(`{"messages":[{"role":"assistant","tool_calls":[{"id":"c","extra_content":{"google":{"thought_signature":"keep-existing"}},"function":{"name":"lookup","arguments":"{}"}}]}]}`)
	require.Equal(t, body, sendAIStudioChatForTest(t, "https://generativelanguage.googleapis.com/v1beta/openai", body))
}

func TestOpenAIChatAIStudioSignatureAcrossEntrypoints(t *testing.T) {
	const origin = "https://GENERATIVELANGUAGE.GOOGLEAPIS.COM:443/v1beta/openai"
	for _, tt := range []struct{ path, body string }{
		{"/v1/chat/completions", `{"model":"gemini","messages":[{"role":"assistant","tool_calls":[{"id":"lookup__thought__opaque","type":"function","function":{"name":"lookup","arguments":"{}"}},{"id":"parallel","type":"function","function":{"name":"lookup","arguments":"{}"},"extra_content":{"google":{"thought_signature":""}}}]},{"role":"tool","tool_call_id":"lookup__thought__opaque","content":"ok"}]}`},
		{"/v1/responses", `{"model":"gemini","input":[{"type":"function_call","call_id":"lookup__thought__opaque","name":"lookup","arguments":"{}"},{"type":"function_call_output","call_id":"lookup__thought__opaque","output":"ok"}]}`},
		{"/v1/messages", `{"model":"gemini","max_tokens":50,"messages":[{"role":"assistant","content":[{"type":"tool_use","id":"lookup__thought__opaque","name":"lookup","input":{}}]},{"role":"user","content":[{"type":"tool_result","tool_use_id":"lookup__thought__opaque","content":"ok"}]}]}`},
	} {
		t.Run(tt.path, func(t *testing.T) {
			body := []byte(tt.body)
			upstream := &httpUpstreamRecorder{resp: &http.Response{
				StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}},
				Body: io.NopCloser(strings.NewReader(`{"id":"chat","choices":[{"index":0,"message":{"role":"assistant","content":"done"},"finish_reason":"stop"}]}`)),
			}}
			svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: upstream}
			account := rawChatCompletionsTestAccount()
			account.Credentials["base_url"] = origin
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest(http.MethodPost, tt.path, strings.NewReader(tt.body))
			var err error
			switch tt.path {
			case "/v1/chat/completions":
				_, err = svc.forwardAsRawChatCompletions(t.Context(), c, account, body, "")
			case "/v1/responses":
				_, err = svc.forwardResponsesViaRawChatCompletions(t.Context(), c, account, body, time.Now())
			case "/v1/messages":
				_, err = svc.forwardAnthropicViaRawChatCompletions(t.Context(), c, account, body, "")
			}
			require.NoError(t, err)
			require.Equal(t, tt.body, string(body))
			calls := gjson.GetBytes(upstream.lastBody, "messages.#(role==\"assistant\").tool_calls").Array()
			require.NotEmpty(t, calls)
			require.Equal(t, "lookup__thought__opaque", calls[0].Get("id").String())
			for _, call := range calls {
				require.Equal(t, geminiDummyThoughtSignature, call.Get("extra_content.google.thought_signature").String())
			}
		})
	}
}

func TestOpenAIChatAIStudioOtherOriginsControl(t *testing.T) {
	body := []byte(`{"messages":[{"role":"assistant","tool_calls":[{"id":"c","function":{"name":"lookup","arguments":"{}"}}]}]}`)
	for _, origin := range []string{"https://api.openai.com/v1", "https://generativelanguage.googleapis.com.attacker.test/v1"} {
		t.Run(origin, func(t *testing.T) { require.Equal(t, body, sendAIStudioChatForTest(t, origin, body)) })
	}
}

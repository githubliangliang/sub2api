package service

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/openai_compat"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestOpenAIResponsesRejectedFieldRetryStateRejectsDuplicateBodyAndCap(t *testing.T) {
	initialBody := []byte(`{"model":"gpt-5.5"}`)
	state := newOpenAIResponsesRejectedFieldRetryState(initialBody)

	require.False(t, state.Allow(initialBody))
	for attempt := 0; attempt < maxOpenAIResponsesRejectedFieldRetries; attempt++ {
		nextBody := []byte(fmt.Sprintf(`{"model":"gpt-5.5","variant":%d}`, attempt))
		require.True(t, state.Allow(nextBody))
		require.False(t, state.Allow(nextBody))
	}
	require.False(t, state.Allow([]byte(`{"model":"gpt-5.5","variant":"overflow"}`)))
}

func TestNormalizeOpenAIResponsesRejectedFieldRetryBodyRejectsAmbiguousErrors(t *testing.T) {
	tests := []struct {
		name         string
		body         []byte
		responseBody []byte
	}{
		{
			name:         "namespace belongs to message",
			body:         []byte(`{"input":[{"type":"message","namespace":"keep"}]}`),
			responseBody: []byte(`{"error":{"code":"unknown_parameter","message":"Unknown parameter: 'input[0].namespace'.","param":"input[0].namespace"}}`),
		},
		{
			name:         "max output tokens only mentioned",
			body:         []byte(`{"max_output_tokens":4096}`),
			responseBody: []byte(`{"error":{"code":"invalid_request_error","message":"max_output_tokens must be positive","param":"max_output_tokens"}}`),
		},
		{
			name:         "structured param overrides namespace mention",
			body:         []byte(`{"input":[{"type":"function_call","namespace":"keep","arguments":"{}"}]}`),
			responseBody: []byte(`{"error":{"code":"unknown_parameter","message":"Unknown parameter: 'input[0].namespace'.","param":"tools"}}`),
		},
		{
			name:         "nested max output tokens param is not top level",
			body:         []byte(`{"max_output_tokens":4096,"input":[{"type":"message","content":{"max_output_tokens":"keep"}}]}`),
			responseBody: []byte(`{"error":{"code":"unknown_parameter","message":"Unknown parameter: input[0].content.max_output_tokens","param":"input[0].content.max_output_tokens"}}`),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			retryBody, _, changed, err := normalizeOpenAIResponsesRejectedFieldRetryBody(http.StatusBadRequest, tt.body, tt.responseBody)
			require.NoError(t, err)
			require.False(t, changed)
			require.Nil(t, retryBody)
		})
	}
}

func TestNormalizeOpenAIResponsesRejectedFieldRetryBodyFindsNamespacePathInMessage(t *testing.T) {
	body := []byte(`{"input":[{"type":"function_call","namespace":"keep","arguments":"{}"},{"type":"function_call","namespace":"remove","arguments":"{}"}]}`)
	responseBody := []byte(`{"error":{"code":"unknown_parameter","message":"input[0] was accepted; Unknown parameter: 'input[1].namespace'."}}`)

	retryBody, _, changed, err := normalizeOpenAIResponsesRejectedFieldRetryBody(http.StatusBadRequest, body, responseBody)

	require.NoError(t, err)
	require.True(t, changed)
	require.Equal(t, "keep", gjson.GetBytes(retryBody, "input.0.namespace").String())
	require.False(t, gjson.GetBytes(retryBody, "input.1.namespace").Exists())
}

func TestNormalizeOpenAIResponsesRejectedFieldRetryBodyBindsNamespacePathToRejectionPhrase(t *testing.T) {
	body := []byte(`{"input":[{"type":"function_call","namespace":"keep","arguments":"{}"},{"type":"function_call","namespace":"remove","arguments":"{}"}]}`)
	responseBody := []byte(`{"error":{"code":"unknown_parameter","message":"input[0].namespace is supported; Unknown parameter: input[1].namespace."}}`)

	retryBody, _, changed, err := normalizeOpenAIResponsesRejectedFieldRetryBody(http.StatusBadRequest, body, responseBody)

	require.NoError(t, err)
	require.True(t, changed)
	require.Equal(t, "keep", gjson.GetBytes(retryBody, "input.0.namespace").String())
	require.False(t, gjson.GetBytes(retryBody, "input.1.namespace").Exists())
}

func TestNormalizeOpenAIResponsesRejectedFieldRetryBodyStripsExternalMessageNamespace(t *testing.T) {
	body := []byte(`{"input":[{"type":"function_call_output","id":"fco_1","namespace":"agent","name":"browser_tabs","output":"<tabs/>"},{"type":"function_call_output","call_id":"call_1","namespace":"leftover","name":"exec","output":"ok"}]}`)
	responseBody := []byte(`{"error":{"code":"unknown_parameter","message":"Unknown parameter: 'input[0].namespace'.","param":"input[0].namespace"}}`)

	retryBody, _, changed, err := normalizeOpenAIResponsesRejectedFieldRetryBody(http.StatusBadRequest, body, responseBody)
	require.NoError(t, err)
	require.True(t, changed)
	require.False(t, gjson.GetBytes(retryBody, "input.0.namespace").Exists())
	require.Equal(t, "browser_tabs", gjson.GetBytes(retryBody, "input.0.name").String())

	// 带有效 call_id 的普通 function_call_output 不会被此反应式分支处理。
	ordinaryResp := []byte(`{"error":{"code":"unknown_parameter","message":"Unknown parameter: 'input[1].namespace'.","param":"input[1].namespace"}}`)
	retryBody, _, changed, err = normalizeOpenAIResponsesRejectedFieldRetryBody(http.StatusBadRequest, body, ordinaryResp)
	require.NoError(t, err)
	require.False(t, changed)
	require.Nil(t, retryBody)
}

func TestNormalizeOpenAIResponsesRejectedFieldRetryBodyDoesNotTreatMaxOutputTokensSuggestionAsRejection(t *testing.T) {
	body := []byte(`{"max_tokens":4096,"max_output_tokens":2048}`)
	responseBody := []byte(`{"error":{"code":"unknown_parameter","message":"Unknown parameter: max_tokens. Use max_output_tokens instead."}}`)

	retryBody, _, changed, err := normalizeOpenAIResponsesRejectedFieldRetryBody(http.StatusBadRequest, body, responseBody)

	require.NoError(t, err)
	require.False(t, changed)
	require.Nil(t, retryBody)
}

func TestNormalizeOpenAIResponsesRejectedFieldRetryBodyBindsMaxOutputTokensToRejectionPhrase(t *testing.T) {
	body := []byte(`{"max_output_tokens":2048}`)
	responseBody := []byte(`{"error":{"code":"unsupported_parameter","message":"Unsupported parameter: max_output_tokens."}}`)

	retryBody, _, changed, err := normalizeOpenAIResponsesRejectedFieldRetryBody(http.StatusBadRequest, body, responseBody)

	require.NoError(t, err)
	require.True(t, changed)
	require.False(t, gjson.GetBytes(retryBody, "max_output_tokens").Exists())
}

func TestOpenAIGatewayService_APIKeyStripsAllIndexedNamespacesBeforeFirstForward(t *testing.T) {
	body := []byte(`{"model":"gpt-5.5","stream":false,"input":[{"type":"function_call","name":"first","namespace":"remove-first","arguments":"{}"},{"type":"custom_tool_call","name":"second","namespace":"remove-second","input":"{}"}]}`)
	upstream := &httpUpstreamRecorder{responses: []*http.Response{
		newOpenAIRejectedFieldTestResponse(http.StatusOK, `{"output":[],"usage":{"input_tokens":1,"output_tokens":1,"input_tokens_details":{"cached_tokens":0}}}`),
	}}

	result, err := newOpenAIRejectedFieldTestService(upstream).Forward(
		context.Background(),
		newOpenAIRejectedFieldTestContext(body),
		newOpenAIRejectedFieldTestAccount(),
		body,
	)

	require.NoError(t, err)
	require.NotNil(t, result)
	require.Len(t, upstream.bodies, 1)
	require.False(t, gjson.GetBytes(upstream.bodies[0], "input.0.namespace").Exists())
	require.False(t, gjson.GetBytes(upstream.bodies[0], "input.1.namespace").Exists())
}

func TestOpenAIGatewayService_OpenAIHTTPStripsInputNamespacesBeforeFirstForward(t *testing.T) {
	accounts := []struct {
		name    string
		account *Account
	}{
		{name: "oauth", account: newOpenAIOAuthNamespaceTestAccount()},
		{name: "apikey", account: newOpenAIRejectedFieldTestAccount()},
	}
	for _, tt := range accounts {
		for _, path := range []string{"/v1/responses", "/v1/responses/compact"} {
			t.Run(tt.name+path, func(t *testing.T) {
				body := []byte(`{"model":"gpt-5.5","stream":false,"instructions":"test","input":[{"type":"message","role":"user","namespace":"remove","content":[{"type":"input_text","text":"hello","namespace":"nested-keep"}]}]}`)
				upstream := &httpUpstreamRecorder{responses: []*http.Response{
					newOpenAIRejectedFieldTestResponse(http.StatusOK, `{"id":"resp_namespace_ok","output":[],"usage":{"input_tokens":1,"output_tokens":1,"input_tokens_details":{"cached_tokens":0}}}`),
				}}
				c := newOpenAIRejectedFieldTestContext(body)
				c.Request.URL.Path = path

				result, err := newOpenAIRejectedFieldTestService(upstream).Forward(
					context.Background(),
					c,
					tt.account,
					body,
				)

				require.NoError(t, err)
				require.NotNil(t, result)
				require.Len(t, upstream.bodies, 1, "namespace must be removed before the first upstream request")
				require.False(t, gjson.GetBytes(upstream.bodies[0], "input.0.namespace").Exists())
				require.Equal(t, "nested-keep", gjson.GetBytes(upstream.bodies[0], "input.0.content.0.namespace").String())
			})
		}
	}
}

func TestOpenAIGatewayService_RetriesExplicitMaxOutputTokensRejection(t *testing.T) {
	body := []byte(`{"model":"gpt-5.5","stream":false,"max_output_tokens":4096,"input":[{"type":"message","role":"user","content":{"max_output_tokens":"keep"}}]}`)
	upstream := &httpUpstreamRecorder{responses: []*http.Response{
		newOpenAIRejectedFieldTestResponse(http.StatusBadRequest, `{"error":{"code":"unsupported_parameter","message":"Unsupported parameter: max_output_tokens","param":"max_output_tokens","type":"invalid_request_error"}}`),
		newOpenAIRejectedFieldTestResponse(http.StatusOK, `{"output":[],"usage":{"input_tokens":1,"output_tokens":1,"input_tokens_details":{"cached_tokens":0}}}`),
	}}

	result, err := newOpenAIRejectedFieldTestService(upstream).Forward(
		context.Background(),
		newOpenAIRejectedFieldTestContext(body),
		newOpenAIRejectedFieldTestAccount(),
		body,
	)

	require.NoError(t, err)
	require.NotNil(t, result)
	require.Len(t, upstream.bodies, 2)
	require.Equal(t, int64(4096), gjson.GetBytes(upstream.bodies[0], "max_output_tokens").Int())
	require.False(t, gjson.GetBytes(upstream.bodies[1], "max_output_tokens").Exists())
	require.Equal(t, "keep", gjson.GetBytes(upstream.bodies[1], "input.0.content.max_output_tokens").String())
}

func TestOpenAIGatewayService_ComposesProactiveNamespaceStripWithRejectedFieldRetry(t *testing.T) {
	body := []byte(`{"model":"gpt-5.5","stream":false,"max_output_tokens":2048,"input":[{"type":"function_call","name":"first","namespace":"remove-first","arguments":"{}"},{"type":"custom_tool_call","name":"second","namespace":"remove-second","input":"{}"}]}`)
	upstream := &httpUpstreamRecorder{responses: []*http.Response{
		newOpenAIRejectedFieldTestResponse(http.StatusBadRequest, `{"error":{"code":"unsupported_parameter","message":"Unsupported parameter: max_output_tokens","param":"max_output_tokens"}}`),
		newOpenAIRejectedFieldTestResponse(http.StatusOK, `{"output":[],"usage":{"input_tokens":1,"output_tokens":1,"input_tokens_details":{"cached_tokens":0}}}`),
	}}

	result, err := newOpenAIRejectedFieldTestService(upstream).Forward(
		context.Background(),
		newOpenAIRejectedFieldTestContext(body),
		newOpenAIRejectedFieldTestAccount(),
		body,
	)

	require.NoError(t, err)
	require.NotNil(t, result)
	require.Len(t, upstream.bodies, 2)
	for _, forwardedBody := range upstream.bodies {
		require.False(t, gjson.GetBytes(forwardedBody, "input.0.namespace").Exists())
		require.False(t, gjson.GetBytes(forwardedBody, "input.1.namespace").Exists())
	}
	require.Equal(t, int64(2048), gjson.GetBytes(upstream.bodies[0], "max_output_tokens").Int())
	require.False(t, gjson.GetBytes(upstream.bodies[1], "max_output_tokens").Exists())
}

func newOpenAIRejectedFieldTestService(upstream *httpUpstreamRecorder) *OpenAIGatewayService {
	return &OpenAIGatewayService{
		cfg: &config.Config{Security: config.SecurityConfig{
			URLAllowlist: config.URLAllowlistConfig{Enabled: false},
		}},
		httpUpstream: upstream,
	}
}

func newOpenAIRejectedFieldTestContext(body []byte) *gin.Context {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/responses", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Request.Header.Set("User-Agent", "curl/8.0")
	return c
}

func newOpenAIRejectedFieldTestAccount() *Account {
	return &Account{
		ID:          5107,
		Name:        "responses-compatible",
		Platform:    PlatformOpenAI,
		Type:        AccountTypeAPIKey,
		Concurrency: 1,
		Credentials: map[string]any{
			"api_key":  "sk-test",
			"base_url": "https://compat.example",
		},
		Extra: map[string]any{
			openai_compat.ExtraKeyResponsesMode:      string(openai_compat.ResponsesSupportModeAuto),
			openai_compat.ExtraKeyResponsesSupported: true,
		},
		Status:      StatusActive,
		Schedulable: true,
	}
}

func newOpenAIOAuthNamespaceTestAccount() *Account {
	return &Account{
		ID:          5108,
		Name:        "openai-oauth-namespace",
		Platform:    PlatformOpenAI,
		Type:        AccountTypeOAuth,
		Concurrency: 1,
		Credentials: map[string]any{
			"access_token":       "oauth-token",
			"chatgpt_account_id": "chatgpt-account",
		},
		Status:      StatusActive,
		Schedulable: true,
	}
}

func newOpenAIRejectedFieldTestResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func TestNormalizeOpenAIResponsesRejectedFieldRetryBodyRejectsAmbiguousPromptCacheBreakpointErrors(t *testing.T) {
	body := []byte(`{"prompt_cache_breakpoint":{"type":"message_start"},"input":[{"type":"message","prompt_cache_breakpoint":{"type":"message_end"},"content":[{"type":"input_text","text":"hi","prompt_cache_breakpoint":{"mode":"explicit"}}]}]}`)
	tests := []struct {
		name         string
		responseBody []byte
	}{
		{
			name:         "index out of bounds",
			responseBody: []byte(`{"error":{"code":"invalid_parameter","message":"input[4].prompt_cache_breakpoint is not supported on this model","param":"input[4].prompt_cache_breakpoint"}}`),
		},
		{
			name:         "content path disagrees with param",
			responseBody: []byte(`{"error":{"code":"invalid_parameter","message":"input[0].content[0].prompt_cache_breakpoint is not supported on this model","param":"prompt_cache_breakpoint"}}`),
		},
		{
			name:         "content path disagrees on unknown_parameter",
			responseBody: []byte(`{"error":{"code":"unknown_parameter","message":"input[0].content[0].prompt_cache_breakpoint is not supported on this model","param":"prompt_cache_breakpoint"}}`),
		},
		{
			name:         "content index out of bounds",
			responseBody: []byte(`{"error":{"code":"invalid_parameter","message":"input[0].content[5].prompt_cache_breakpoint is not supported on this model","param":"input[0].content[5].prompt_cache_breakpoint"}}`),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			retryBody, _, changed, err := normalizeOpenAIResponsesRejectedFieldRetryBody(http.StatusBadRequest, body, tt.responseBody)
			require.NoError(t, err)
			require.False(t, changed)
			require.Nil(t, retryBody)
		})
	}
}

func TestNormalizeOpenAIResponsesRejectedFieldRetryBodyRemovesNestedPromptCacheBreakpoints(t *testing.T) {
	body := []byte(`{"model":"gpt-6.3-astra","prompt_cache_key":"k1","input":[{"role":"system","content":[{"type":"input_text","text":"sys1","prompt_cache_breakpoint":{"mode":"explicit"}},{"type":"input_text","text":"sys2","prompt_cache_breakpoint":{"mode":"explicit"}}]},{"role":"user","prompt_cache_breakpoint":{"mode":"explicit"},"content":[{"type":"input_text","text":"hi","prompt_cache_breakpoint":{"mode":"explicit"}}]},{"type":"function_call","call_id":"fc_1","name":"echo","arguments":"{\"prompt_cache_breakpoint\":true}"}]}`)

	t.Run("unqualified rejection removes nested breakpoints", func(t *testing.T) {
		for _, resp := range [][]byte{
			[]byte(`{"error":{"code":"invalid_parameter","message":"prompt_cache_breakpoint is not supported on this model","param":"prompt_cache_breakpoint"}}`),
			[]byte(`{"detail":"prompt_cache_breakpoint is not supported on this model"}`),
		} {
			retryBody, reason, changed, err := normalizeOpenAIResponsesRejectedFieldRetryBody(http.StatusBadRequest, body, resp)
			require.NoError(t, err)
			require.True(t, changed)
			require.Equal(t, "prompt_cache_breakpoint parameter rejection", reason)
			require.False(t, gjson.GetBytes(retryBody, "input.0.content.0.prompt_cache_breakpoint").Exists())
			require.False(t, gjson.GetBytes(retryBody, "input.0.content.1.prompt_cache_breakpoint").Exists())
			require.False(t, gjson.GetBytes(retryBody, "input.1.prompt_cache_breakpoint").Exists())
			require.False(t, gjson.GetBytes(retryBody, "input.1.content.0.prompt_cache_breakpoint").Exists())
			require.Equal(t, "sys1", gjson.GetBytes(retryBody, "input.0.content.0.text").String())
			require.Equal(t, "sys2", gjson.GetBytes(retryBody, "input.0.content.1.text").String())
			require.Equal(t, "k1", gjson.GetBytes(retryBody, "prompt_cache_key").String())
			require.Equal(t, `{"prompt_cache_breakpoint":true}`, gjson.GetBytes(retryBody, "input.2.arguments").String())
		}
	})

	t.Run("indexed item rejection removes only indexed item breakpoint", func(t *testing.T) {
		resp := []byte(`{"error":{"code":"invalid_parameter","message":"input[1].prompt_cache_breakpoint is not supported on this model","param":"input[1].prompt_cache_breakpoint"}}`)
		retryBody, reason, changed, err := normalizeOpenAIResponsesRejectedFieldRetryBody(http.StatusBadRequest, body, resp)
		require.NoError(t, err)
		require.True(t, changed)
		require.Equal(t, "indexed prompt_cache_breakpoint parameter rejection", reason)
		require.False(t, gjson.GetBytes(retryBody, "input.1.prompt_cache_breakpoint").Exists())
		require.True(t, gjson.GetBytes(retryBody, "input.0.content.0.prompt_cache_breakpoint").Exists())
	})

	t.Run("indexed content rejection clears content breakpoints in one pass", func(t *testing.T) {
		for _, resp := range [][]byte{
			[]byte(`{"error":{"code":"invalid_parameter","message":"input[0].content[0].prompt_cache_breakpoint is not supported on this model","param":"input[0].content[0].prompt_cache_breakpoint"}}`),
			[]byte(`{"error":{"code":"invalid_request_error","message":"input[0].content[1].prompt_cache_breakpoint is not supported on this model"}}`),
			[]byte(`{"error":{"code":"unknown_parameter","message":"Unknown parameter: 'input[0].content[0].prompt_cache_breakpoint'.","param":"input[0].content[0].prompt_cache_breakpoint"}}`),
		} {
			retryBody, reason, changed, err := normalizeOpenAIResponsesRejectedFieldRetryBody(http.StatusBadRequest, body, resp)
			require.NoError(t, err)
			require.True(t, changed)
			require.Equal(t, "indexed content prompt_cache_breakpoint parameter rejection", reason)
			require.False(t, gjson.GetBytes(retryBody, "input.0.content.0.prompt_cache_breakpoint").Exists())
			require.False(t, gjson.GetBytes(retryBody, "input.0.content.1.prompt_cache_breakpoint").Exists())
			require.False(t, gjson.GetBytes(retryBody, "input.1.content.0.prompt_cache_breakpoint").Exists())
			require.True(t, gjson.GetBytes(retryBody, "input.1.prompt_cache_breakpoint").Exists())
			require.Equal(t, `{"prompt_cache_breakpoint":true}`, gjson.GetBytes(retryBody, "input.2.arguments").String())
		}
	})
}

func TestOAuthPromptCacheBreakpointNormalizationPaths(t *testing.T) {
	const body = `{"model":"gpt-6.3-astra","prompt_cache_key":"copilot-key","prompt_cache_breakpoint":{"mode":"explicit"},"tools":[{"type":"function","name":"echo","parameters":{"type":"object","properties":{"prompt_cache_breakpoint":{"type":"string"}}}}],"input":[{"role":"system","content":[{"type":"input_text","text":"sys-1","prompt_cache_breakpoint":{"mode":"explicit"}},{"type":"input_text","text":"sys-2","prompt_cache_breakpoint":{"mode":"explicit"}}]},{"role":"user","prompt_cache_breakpoint":{"mode":"explicit"},"content":[{"type":"input_text","text":"mention prompt_cache_breakpoint"}]},{"type":"function_call","call_id":"fc_1","name":"echo","arguments":"{\"prompt_cache_breakpoint\":true}"}]}`
	cases := []struct {
		name      string
		normalize func([]byte) ([]byte, bool, error)
		strip     bool
	}{
		{"passthrough OAuth", func(b []byte) ([]byte, bool, error) {
			return normalizeOpenAIPassthroughOAuthBody(b, false)
		}, true},
		{"compat OAuth WS", func(b []byte) ([]byte, bool, error) {
			return normalizeOpenAIResponsesWebSocketCompatibilityBody(b, &Account{Platform: PlatformOpenAI, Type: AccountTypeOAuth}, false)
		}, true},
		{"compat APIKey WS", func(b []byte) ([]byte, bool, error) {
			return normalizeOpenAIResponsesWebSocketCompatibilityBody(b, &Account{Platform: PlatformOpenAI, Type: AccountTypeAPIKey}, false)
		}, false},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			out, _, err := tt.normalize([]byte(body))
			require.NoError(t, err)
			require.True(t, gjson.ValidBytes(out))
			require.Equal(t, !tt.strip, gjson.GetBytes(out, "prompt_cache_breakpoint").Exists())
			require.Equal(t, !tt.strip, gjson.GetBytes(out, "input.0.content.0.prompt_cache_breakpoint").Exists())
			require.Equal(t, !tt.strip, gjson.GetBytes(out, "input.0.content.1.prompt_cache_breakpoint").Exists())
			require.Equal(t, !tt.strip, gjson.GetBytes(out, "input.1.prompt_cache_breakpoint").Exists())
			require.Equal(t, "sys-1", gjson.GetBytes(out, "input.0.content.0.text").String())
			require.Equal(t, "sys-2", gjson.GetBytes(out, "input.0.content.1.text").String())
			require.Equal(t, "mention prompt_cache_breakpoint", gjson.GetBytes(out, "input.1.content.0.text").String())
			require.Equal(t, `{"prompt_cache_breakpoint":true}`, gjson.GetBytes(out, "input.2.arguments").String())
			require.Equal(t, "string", gjson.GetBytes(out, "tools.0.parameters.properties.prompt_cache_breakpoint.type").String())
			require.Equal(t, "copilot-key", gjson.GetBytes(out, "prompt_cache_key").String())
		})
	}

	t.Run("mixed item and content with non-object elements", func(t *testing.T) {
		const raw = `{"input":[{"role":"system","prompt_cache_breakpoint":{"mode":"explicit"},"content":[null,"keep",{"type":"input_text","text":"a","prompt_cache_breakpoint":{"mode":"explicit"}},{"type":"input_text","text":"b","prompt_cache_breakpoint":{"mode":"explicit"}}]}]}`
		out, changed, err := stripOpenAIAllPromptCacheBreakpointsBody([]byte(raw))
		require.NoError(t, err)
		require.True(t, changed)
		require.True(t, gjson.ValidBytes(out))
		require.False(t, gjson.GetBytes(out, "input.0.prompt_cache_breakpoint").Exists())
		require.False(t, gjson.GetBytes(out, "input.0.content.2.prompt_cache_breakpoint").Exists())
		require.False(t, gjson.GetBytes(out, "input.0.content.3.prompt_cache_breakpoint").Exists())
		require.Equal(t, "a", gjson.GetBytes(out, "input.0.content.2.text").String())
		require.Equal(t, "b", gjson.GetBytes(out, "input.0.content.3.text").String())
		require.Equal(t, "keep", gjson.GetBytes(out, "input.0.content.1").String())
	})

	t.Run("non-array content object untouched", func(t *testing.T) {
		const raw = `{"input":[{"role":"user","content":{"prompt_cache_breakpoint":{"mode":"explicit"}}}]}`
		out, changed, err := stripOpenAIAllPromptCacheBreakpointsBody([]byte(raw))
		require.NoError(t, err)
		require.False(t, changed)
		require.Equal(t, raw, string(out))
	})
}

func TestOpenAIGatewayService_OAuthStripsNestedPromptCacheBreakpoints(t *testing.T) {
	body := []byte(`{"model":"gpt-6.3-astra","stream":false,"prompt_cache_key":"copilot-key","input":[{"role":"system","content":[{"type":"input_text","text":"sys1","prompt_cache_breakpoint":{"mode":"explicit"}},{"type":"input_text","text":"sys2","prompt_cache_breakpoint":{"mode":"explicit"}}]},{"role":"user","content":[{"type":"input_text","text":"hello"}]}]}`)
	upstream := &httpUpstreamRecorder{responses: []*http.Response{
		newOpenAIRejectedFieldTestResponse(http.StatusOK, `{"output":[],"usage":{"input_tokens":1,"output_tokens":1,"input_tokens_details":{"cached_tokens":0}}}`),
	}}

	result, err := newOpenAIRejectedFieldTestService(upstream).Forward(
		context.Background(),
		newOpenAIRejectedFieldTestContext(body),
		newOpenAIOAuthNamespaceTestAccount(),
		body,
	)

	require.NoError(t, err)
	require.NotNil(t, result)
	require.Len(t, upstream.bodies, 1)
	require.Equal(t, "developer", gjson.GetBytes(upstream.bodies[0], "input.0.role").String())
	require.False(t, gjson.GetBytes(upstream.bodies[0], "input.0.content.0.prompt_cache_breakpoint").Exists())
	require.False(t, gjson.GetBytes(upstream.bodies[0], "input.0.content.1.prompt_cache_breakpoint").Exists())
	require.Equal(t, "sys1", gjson.GetBytes(upstream.bodies[0], "input.0.content.0.text").String())
	require.Equal(t, "sys2", gjson.GetBytes(upstream.bodies[0], "input.0.content.1.text").String())
}

func TestOpenAIGatewayService_APIKeyRetriesRejectedNestedPromptCacheBreakpoints(t *testing.T) {
	body := []byte(`{"model":"gpt-6.3-astra","stream":false,"prompt_cache_key":"copilot-key","input":[{"role":"system","content":[{"type":"input_text","text":"sys1","prompt_cache_breakpoint":{"mode":"explicit"}},{"type":"input_text","text":"sys2","prompt_cache_breakpoint":{"mode":"explicit"}}]},{"role":"user","content":[{"type":"input_text","text":"hello"}]}]}`)
	upstream := &httpUpstreamRecorder{responses: []*http.Response{
		newOpenAIRejectedFieldTestResponse(http.StatusBadRequest, `{"error":{"code":"invalid_parameter","message":"prompt_cache_breakpoint is not supported on this model","param":"prompt_cache_breakpoint"}}`),
		newOpenAIRejectedFieldTestResponse(http.StatusOK, `{"output":[],"usage":{"input_tokens":1,"output_tokens":1,"input_tokens_details":{"cached_tokens":0}}}`),
	}}

	result, err := newOpenAIRejectedFieldTestService(upstream).Forward(
		context.Background(),
		newOpenAIRejectedFieldTestContext(body),
		newOpenAIRejectedFieldTestAccount(),
		body,
	)

	require.NoError(t, err)
	require.NotNil(t, result)
	require.Len(t, upstream.bodies, 2)
	require.True(t, gjson.GetBytes(upstream.bodies[0], "input.0.content.0.prompt_cache_breakpoint").Exists())
	require.True(t, gjson.GetBytes(upstream.bodies[0], "input.0.content.1.prompt_cache_breakpoint").Exists())
	require.False(t, gjson.GetBytes(upstream.bodies[1], "input.0.content.0.prompt_cache_breakpoint").Exists())
	require.False(t, gjson.GetBytes(upstream.bodies[1], "input.0.content.1.prompt_cache_breakpoint").Exists())
}

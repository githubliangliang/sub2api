//go:build unit

package service

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

// ---- F02 (#9224): reasoning-only responses.completed treated as empty ----

func TestIntake028F02_ReasoningOnlyCompletedTreatedAsEmpty(t *testing.T) {
	t.Run("reasoning_only_output_with_tokens", func(t *testing.T) {
		payload := []byte(`{"type":"response.completed","response":{"id":"resp_1","status":"completed","output":[{"id":"rs_1","type":"reasoning","summary":[{"type":"summary_text","text":"thinking..."}]}],"usage":{"input_tokens":100,"output_tokens":45,"output_tokens_details":{"reasoning_tokens":45}}}}`)
		usage := &OpenAIUsage{InputTokens: 100, OutputTokens: 45}
		require.True(t, openAIResponsesCompletedEventIsEmpty(payload, usage), "reasoning-only response.completed should be treated as empty silent refusal")
	})

	t.Run("explicit_null_error_not_blocking_empty_check", func(t *testing.T) {
		payload := []byte(`{"type":"response.completed","response":{"id":"resp_2","status":"completed","error":null,"output":[]}}`)
		require.True(t, openAIResponsesCompletedEventIsEmpty(payload, nil), "response.completed with error:null and empty output should be treated as empty")
	})
}

func TestIntake028F02_ControlVisibleTextCompletedNotEmpty(t *testing.T) {
	payload := []byte(`{"type":"response.completed","response":{"id":"resp_3","status":"completed","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"hello"}]}],"usage":{"input_tokens":10,"output_tokens":5}}}`)
	usage := &OpenAIUsage{InputTokens: 10, OutputTokens: 5}
	require.False(t, openAIResponsesCompletedEventIsEmpty(payload, usage))
}

// ---- F05 (#9255): Grok [input_too_large] -> context_length_exceeded + X-Grok-Context-Window ----

func TestIntake028F05_GrokInputTooLargeMappedToContextLengthExceeded(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/responses", nil)

	svc := &OpenAIGatewayService{cfg: &config.Config{}}
	body := `{"code":"invalid-argument","error":"This model's maximum prompt length is 131072 but the request contains 140000 tokens. [input_too_large] (140000 tokens > 131072 tokens)"}`
	resp := &http.Response{
		StatusCode: http.StatusBadRequest,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
	account := &Account{ID: 7, Platform: PlatformGrok, Type: AccountTypeAPIKey}

	_, _ = svc.handleErrorResponse(context.Background(), resp, c, account, []byte(`{"model":"grok-4"}`), "grok-4")
	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Equal(t, "context_length_exceeded", gjson.GetBytes(rec.Body.Bytes(), "error.code").String(), "Grok [input_too_large] should map to standard error.code=context_length_exceeded")
	require.Equal(t, "131072", rec.Header().Get("X-Grok-Context-Window"), "Grok [input_too_large] should emit X-Grok-Context-Window")
}

func TestIntake028F05_ControlNonGrokStandardClientErrorPreserved(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/responses", nil)

	body := []byte(`{"error":{"type":"invalid_request_error","code":"invalid_model","message":"bad model"}}`)
	writeOpenAIUpstreamClientError(c, http.StatusBadRequest, body, "bad model")
	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Equal(t, "invalid_model", gjson.GetBytes(rec.Body.Bytes(), "error.code").String())
}

// ---- F06 (#9158 selected 5-line subset): enforceCacheControlBlockLimit counts top-level cache_control ----

func TestIntake028F06_EnforceCacheControlLimitCountsTopLevel(t *testing.T) {
	body := []byte(`{
		"model":"claude-sonnet-5-5",
		"cache_control":{"type":"ephemeral"},
		"system":[{"type":"text","text":"sys","cache_control":{"type":"ephemeral"}}],
		"tools":[{"name":"t1","input_schema":{"type":"object"},"cache_control":{"type":"ephemeral"}}],
		"messages":[
			{"role":"user","content":[{"type":"text","text":"m1","cache_control":{"type":"ephemeral"}}]},
			{"role":"user","content":[{"type":"text","text":"m2","cache_control":{"type":"ephemeral"}}]}
		]
	}`)
	out := enforceCacheControlBlockLimit(body)
	// Top-level (1) + system (1) + tools (1) + 2 messages (2) = 5 > 4; tools cache_control should be evicted so total <= 4.
	total := 0
	if gjson.GetBytes(out, "cache_control").IsObject() {
		total++
	}
	if gjson.GetBytes(out, "system.0.cache_control").IsObject() {
		total++
	}
	if gjson.GetBytes(out, "tools.0.cache_control").IsObject() {
		total++
	}
	if gjson.GetBytes(out, "messages.0.content.0.cache_control").IsObject() {
		total++
	}
	if gjson.GetBytes(out, "messages.1.content.0.cache_control").IsObject() {
		total++
	}
	require.LessOrEqual(t, total, 4, "total cache_control blocks including top-level must not exceed 4")
}

func TestIntake028F06_ControlFourBlocksWithoutTopLevelUnchanged(t *testing.T) {
	body := []byte(`{"model":"claude-sonnet-5-5","system":[{"type":"text","text":"sys","cache_control":{"type":"ephemeral"}}],"messages":[{"role":"user","content":[{"type":"text","text":"m1","cache_control":{"type":"ephemeral"}}]}]}`)
	out := enforceCacheControlBlockLimit(body)
	require.Equal(t, string(body), string(out))
}

// ---- F07 (#9225): custom API key creation hides existence oracle ----

type intake028APIKeyRepo struct {
	apiKeyRepoStub
	exists bool
}

func (r *intake028APIKeyRepo) ExistsByKey(ctx context.Context, key string) (bool, error) {
	return r.exists, nil
}

func (r *intake028APIKeyRepo) Create(ctx context.Context, key *APIKey) error {
	key.ID = 99
	return nil
}

func TestIntake028F07_CustomAPIKeyCreateUnifiesUnavailableError(t *testing.T) {
	userRepo := &userRepoStub{user: &User{ID: 1, Email: "u@example.com", Status: StatusActive}}
	keyRepo := &intake028APIKeyRepo{exists: true}
	svc := NewAPIKeyService(keyRepo, userRepo, nil, nil, nil, &apiKeyCacheStub{}, &config.Config{})

	shortKey := "sk-short"
	_, errShort := svc.Create(context.Background(), 1, CreateAPIKeyRequest{Name: "k1", CustomKey: &shortKey})
	require.Error(t, errShort)

	existingKey := "sk-valid-length-custom-key-012345"
	_, errExists := svc.Create(context.Background(), 1, CreateAPIKeyRequest{Name: "k2", CustomKey: &existingKey})
	require.Error(t, errExists)

	// Desired behavior: both return unified API_KEY_UNAVAILABLE (400), not distinct ErrAPIKeyTooShort / ErrAPIKeyExists (409).
	require.False(t, errors.Is(errShort, ErrAPIKeyTooShort), "custom key format error should be unified into API_KEY_UNAVAILABLE")
	require.False(t, errors.Is(errExists, ErrAPIKeyExists), "custom key existence error should be unified into API_KEY_UNAVAILABLE")
}

func TestIntake028F07_ControlValidCustomKeyCreateSucceeds(t *testing.T) {
	userRepo := &userRepoStub{user: &User{ID: 1, Email: "u@example.com", Status: StatusActive}}
	keyRepo := &intake028APIKeyRepo{exists: false}
	svc := NewAPIKeyService(keyRepo, userRepo, nil, nil, nil, &apiKeyCacheStub{}, &config.Config{})

	validKey := "sk-valid-length-custom-key-987654"
	created, err := svc.Create(context.Background(), 1, CreateAPIKeyRequest{Name: "k3", CustomKey: &validKey})
	require.NoError(t, err)
	require.Equal(t, validKey, created.Key)
}

// ---- F10 (#9237): pool-mode account must not receive model_not_found cooldown ----

func TestIntake028F10_PoolModeSkipsModelNotFoundCooldown(t *testing.T) {
	repo := &modelNotFoundAccountRepoStub{}
	svc := &RateLimitService{accountRepo: repo}
	account := &Account{
		ID:       101,
		Platform: PlatformOpenAI,
		Type:     AccountTypeAPIKey,
		Extra:    map[string]any{"pool_mode": true},
	}
	body := []byte(`{"error":{"type":"invalid_request_error","code":"model_not_found","message":"The model foo does not exist"}}`)
	handled := svc.HandleUpstreamModelNotFound(context.Background(), account, "gpt-5.4", http.StatusNotFound, body)
	require.True(t, handled)
	require.Empty(t, repo.modelRateLimitCalls, "pool-mode account must not be put on local model cooldown on 404 model_not_found")
}

func TestIntake028F10_ControlNonPoolAccountGetsModelNotFoundCooldown(t *testing.T) {
	repo := &modelNotFoundAccountRepoStub{}
	svc := &RateLimitService{accountRepo: repo}
	account := &Account{
		ID:       102,
		Platform: PlatformOpenAI,
		Type:     AccountTypeAPIKey,
	}
	body := []byte(`{"error":{"type":"invalid_request_error","code":"model_not_found","message":"The model foo does not exist"}}`)
	handled := svc.HandleUpstreamModelNotFound(context.Background(), account, "gpt-5.4", http.StatusNotFound, body)
	require.True(t, handled)
	require.Len(t, repo.modelRateLimitCalls, 1)
}

// ---- F12 (#9264 partial): GLM-5.4 / GLM-5.3-Flash preserve explicit low reasoning_effort ----

func TestIntake028F12_GLM54And53FlashPreserveLowEffort(t *testing.T) {
	for _, model := range []string{"glm-5.3-flash", "glm-5.4"} {
		t.Run(model, func(t *testing.T) {
			in := []byte(`{"model":"` + model + `","reasoning_effort":"low","messages":[]}`)
			out, changed := NormalizeGLMOpenAIReasoningEffort(in, model)
			require.False(t, changed, "explicit low reasoning_effort on %s must not be rewritten to high", model)
			require.Equal(t, "low", gjson.GetBytes(out, "reasoning_effort").String())
		})
	}
}

func TestIntake028F12_ControlGLM52LowStillMapsToHigh(t *testing.T) {
	in := []byte(`{"model":"glm-5.2","reasoning_effort":"low","messages":[]}`)
	out, changed := NormalizeGLMOpenAIReasoningEffort(in, "glm-5.2")
	require.True(t, changed)
	require.Equal(t, "high", gjson.GetBytes(out, "reasoning_effort").String())
}

// ---- S02 (#9214): standalone named delegation must not trigger tool continuation ----

func TestIntake028S02_StandaloneNamedDelegationIgnoredInToolContinuation(t *testing.T) {
	reqBody := map[string]any{
		"model": "gpt-5.4",
		"input": []any{
			map[string]any{
				"type":   "function_call_output",
				"name":   "create_thread",
				"output": "thread created",
			},
		},
	}
	sig := AnalyzeToolContinuationSignals(reqBody)
	require.False(t, sig.HasFunctionCallOutput, "standalone named function_call_output without call_id must not trigger tool continuation")
}

func TestIntake028S02_ControlRealCallIDTriggersToolContinuation(t *testing.T) {
	reqBody := map[string]any{
		"model": "gpt-5.4",
		"input": []any{
			map[string]any{
				"type":    "function_call_output",
				"call_id": "call_123",
				"output":  "ok",
			},
		},
	}
	sig := AnalyzeToolContinuationSignals(reqBody)
	require.True(t, sig.HasFunctionCallOutput)
}

// ---- S03 (#9033): ExternalMessage id must not be promoted to call_id ----

func TestIntake028S03_ExternalMessageIDNotPromotedToCallID(t *testing.T) {
	input := []any{
		map[string]any{
			"type":      "function_call_output",
			"id":        "msg_ext_1",
			"name":      "external_message",
			"namespace": "external",
			"output":    "hello from external",
		},
	}
	out := filterCodexInput(input, false)
	require.Len(t, out, 1)
	item, ok := out[0].(map[string]any)
	require.True(t, ok)
	_, hasCallID := item["call_id"]
	require.False(t, hasCallID, "ExternalMessage function_call_output must not have id promoted to call_id")
}

// ---- S04 (#9252/#8560): capacity shed sanitizer strips upstream retry-after headers ----

func TestIntake028S04_CapacityShedSanitizerStripsRetryAfterHeaders(t *testing.T) {
	payload := []byte(`{"type":"response.failed","response":{"status":"failed","error":{"code":"server_is_overloaded","message":"overloaded","retry_after":315,"headers":{"retry-after":"315"}}}}`)
	out, changed := sanitizeOpenAICapacityShedErrorCodeForClient(payload)
	require.True(t, changed)
	require.Equal(t, openAICapacityShedRetryableClientCode, gjson.GetBytes(out, "response.error.code").String())
	require.False(t, gjson.GetBytes(out, "response.error.retry_after").Exists(), "capacity_shed retry_after should be stripped for client")
	require.False(t, gjson.GetBytes(out, "response.error.headers.retry-after").Exists(), "capacity_shed headers.retry-after should be stripped for client")
}

func TestIntake028S04_ControlRateLimitExceededNotStripped(t *testing.T) {
	payload := []byte(`{"type":"response.failed","response":{"status":"failed","error":{"code":"rate_limit_exceeded","message":"rate limited","retry_after":60}}}`)
	out, changed := sanitizeOpenAICapacityShedErrorCodeForClient(payload)
	require.False(t, changed)
	require.Equal(t, int64(60), gjson.GetBytes(out, "response.error.retry_after").Int())
}

// ---- S08 (#9217): proxy stream circuit quarantines healthy peer account sharing proxy ----

func TestIntake028S08_ProxyStreamCircuitIsolatesAccountsOnSameProxy(t *testing.T) {
	svc := &OpenAIGatewayService{
		cfg: &config.Config{
			Gateway: config.GatewayConfig{
				OpenAIProxyStreamCircuit: config.GatewayOpenAIProxyStreamCircuitConfig{
					FailureThreshold: 1,
					WindowSeconds:    60,
					TTLSeconds:       600,
				},
			},
		},
	}
	proxyID := int64(42)
	accA := &Account{ID: 1, Platform: PlatformOpenAI, ProxyID: &proxyID}
	accB := &Account{ID: 2, Platform: PlatformOpenAI, ProxyID: &proxyID}

	circuit := svc.getOpenAIProxyStreamCircuit()
	require.NotNil(t, circuit)
	circuit.recordFailure(proxyID, time.Now())
	require.True(t, svc.isOpenAIProxyStreamQuarantined(context.Background(), accA))
	require.False(t, svc.isOpenAIProxyStreamQuarantined(context.Background(), accB), "healthy peer account sharing proxyID must not be quarantined")
}

// ---- S10 (#9166 + #9278 Part A): Gemini tool_result is_error & PDF document handling ----

func TestIntake028S10_GeminiToolResultErrorAndDocumentPreserved(t *testing.T) {
	messages := []any{
		map[string]any{
			"role": "user",
			"content": []any{
				map[string]any{
					"type":        "tool_result",
					"tool_use_id": "tu_1",
					"is_error":    true,
					"content":     "permission denied",
				},
			},
		},
	}
	contents, err := convertClaudeMessagesToGeminiContents(messages, map[string]string{"tu_1": "read_file"}, true)
	require.NoError(t, err)
	raw, err := json.Marshal(contents)
	require.NoError(t, err)
	require.Equal(t, "permission denied", gjson.GetBytes(raw, "0.parts.0.functionResponse.response.error").String(), "tool_result with is_error:true should populate functionResponse.response.error")
}

// ---- S11 (#9233): Antigravity 401 access token expiry must not unconditionally set NeedsReauth ----

func TestIntake028S11_AntigravityDegraded401DoesNotForceNeedsReauth(t *testing.T) {
	info := buildAntigravityDegradedUsage(errors.New("status 401 UNAUTHENTICATED: access token expired"))
	require.NotNil(t, info)
	require.False(t, info.NeedsReauth, "transient 401 access token expiry on quota read must not unconditionally set NeedsReauth=true")
}

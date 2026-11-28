//go:build unit

package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/openai_compat"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestAnthropicURLImagesReachModerationAndModelViaHTTP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const currentImage = "https://example.test/current.png"
	const historyImage = "https://example.test/history.png"
	const toolImage = "https://example.test/tool.png"
	const body = `{"model":"gpt-5.4","max_tokens":32,"messages":[
		{"role":"user","content":[{"type":"image","source":{"type":"url","url":"` + historyImage + `"}}]},
		{"role":"assistant","content":[{"type":"tool_use","id":"call_a","name":"lookup","input":{}}]},
		{"role":"user","content":[
			{"type":"tool_result","tool_use_id":"call_a","content":[{"type":"text","text":"found"},{"type":"image","source":{"type":"url","url":"` + toolImage + `"}}]},
			{"type":"text","text":"current prompt"},
			{"type":"image","source":{"type":"url","url":"` + currentImage + `"}},
			{"type":"image","source":{"type":"url","url":"` + currentImage + `"}}
		]}
	]}`
	for _, mode := range []openai_compat.ResponsesSupportMode{openai_compat.ResponsesSupportModeForceResponses, openai_compat.ResponsesSupportModeForceChatCompletions} {
		t.Run(string(mode), func(t *testing.T) {
			type exchange struct {
				path string
				body []byte
			}
			modelRequests := make(chan exchange, 4)
			model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				raw, err := io.ReadAll(r.Body)
				if err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
				modelRequests <- exchange{path: r.URL.Path, body: raw}
				if mode == openai_compat.ResponsesSupportModeForceResponses {
					w.Header().Set("Content-Type", "text/event-stream")
					_, _ = io.WriteString(w, preContentHandlerSuccess)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, `{"id":"chatcmpl_image","object":"chat.completion","model":"gpt-5.4","choices":[{"index":0,"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}],"usage":{"prompt_tokens":3,"completion_tokens":2,"total_tokens":5}}`)
			}))
			t.Cleanup(model.Close)
			auditRequests := make(chan exchange, 4)
			audit := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				raw, err := io.ReadAll(r.Body)
				if err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
				auditRequests <- exchange{path: r.URL.Path, body: raw}
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, `{"results":[{"category_scores":{"sexual":0.02}}]}`)
			}))
			t.Cleanup(audit.Close)
			auditConfig, err := json.Marshal(&service.ContentModerationConfig{
				Enabled: true, Mode: service.ContentModerationModePreBlock, BaseURL: audit.URL,
				Model: "omni-moderation-latest", APIKeys: []string{"fixture"}, SampleRate: 100, AllGroups: true,
			})
			require.NoError(t, err)
			mod := service.NewContentModerationService(&contentModerationHandlerSettingRepo{values: map[string]string{
				service.SettingKeyRiskControlEnabled:      "true",
				service.SettingKeyContentModerationConfig: string(auditConfig),
			}}, &contentModerationHandlerTestRepo{}, nil, nil, nil, nil, nil, nil)

			cfg := &config.Config{RunMode: config.RunModeSimple, Default: config.DefaultConfig{RateMultiplier: 1}, Security: config.SecurityConfig{URLAllowlist: config.URLAllowlistConfig{AllowInsecureHTTP: true}}}
			repo := openAIImagesFailoverAccountRepo{accounts: []service.Account{{
				ID: 1, Name: "images-fixture", Platform: service.PlatformOpenAI, Type: service.AccountTypeAPIKey, Status: service.StatusActive, Schedulable: true,
				Credentials: map[string]any{"api_key": "fixture", "base_url": model.URL},
				Extra:       map[string]any{openai_compat.ExtraKeyResponsesMode: string(mode)},
			}}}
			billing := service.NewBillingCacheService(nil, nil, nil, nil, nil, nil, cfg, nil)
			t.Cleanup(billing.Stop)
			gateway := service.NewOpenAIGatewayService(repo, nil, nil, nil, nil, nil, nil, cfg, nil, nil, service.NewBillingService(cfg, nil), nil, billing, grokAuditHTTP{model.Client()}, &service.DeferredService{}, nil, nil, nil, nil, nil, nil, nil)
			h := NewOpenAIGatewayHandler(gateway, service.NewConcurrencyService(nil), billing, &service.APIKeyService{}, nil, nil, mod, nil, cfg)
			router := gin.New()
			router.Use(func(c *gin.Context) {
				groupID := int64(1)
				group := &service.Group{ID: groupID, Platform: service.PlatformOpenAI, Status: service.StatusActive, AllowMessagesDispatch: true}
				c.Set(string(middleware.ContextKeyAPIKey), &service.APIKey{ID: 1, GroupID: &groupID, Group: group, User: &service.User{ID: 1, Status: service.StatusActive}})
				c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 1})
			})
			router.POST("/v1/messages", h.Messages)
			server := httptest.NewServer(router)
			t.Cleanup(server.Close)

			resp, err := server.Client().Post(server.URL+"/v1/messages", "application/json", strings.NewReader(body))
			require.NoError(t, err)
			got, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			require.NoError(t, resp.Body.Close())
			require.Equal(t, http.StatusOK, resp.StatusCode, string(got))
			require.Len(t, auditRequests, 1)
			moderated := <-auditRequests
			require.Equal(t, "/v1/moderations", moderated.path)
			require.Equal(t, currentImage, gjson.GetBytes(moderated.body, "input.1.image_url.url").String(), string(moderated.body))
			require.Equal(t, 1, strings.Count(string(moderated.body), currentImage))
			require.NotContains(t, string(moderated.body), historyImage)
			require.NotContains(t, string(moderated.body), toolImage)
			require.Len(t, modelRequests, 1)
			forwarded := <-modelRequests
			wantPath := "/v1/responses"
			if mode == openai_compat.ResponsesSupportModeForceChatCompletions {
				wantPath = "/v1/chat/completions"
			}
			require.Equal(t, wantPath, forwarded.path)
			for _, url := range []string{currentImage, historyImage, toolImage} {
				require.Contains(t, string(forwarded.body), url)
			}
		})
	}
}

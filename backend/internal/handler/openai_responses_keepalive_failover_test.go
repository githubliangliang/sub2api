//go:build unit

package handler

// /v1/responses 流式账号的下游心跳换号回归。
//
// 标准流式路径（handleStreamingResponse）在每次尝试进入流式循环时
// 都会新建一个 SSE 心跳器。第一次尝试真实写出心跳后遇到可换号的 event: error，
// 第二个账号立即以同样的错误失败，第三个账号成功：前一次尝试写出的心跳字节
// 不能被当成语义输出，否则第二次尝试会放弃换号，把错误直接写给客户端。

import (
	"bufio"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

const openAIStreamRetryKeepaliveSuccessSSE = "event: response.created\n" +
	`data: {"type":"response.created","response":{"id":"resp_passthrough_ok","status":"in_progress","output":[]}}` + "\n\n" +
	"event: response.completed\n" +
	`data: {"type":"response.completed","response":{"id":"resp_passthrough_ok","object":"response","status":"completed","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"ok"}]}],"usage":{"input_tokens":1,"output_tokens":1,"total_tokens":2}}}` + "\n\n"

const openAIStreamRetryKeepaliveOverloadedSSE = "event: error\n" +
	`data: {"type":"error","error":{"type":"overloaded_error","message":"Overloaded","status":529}}` + "\n\n"

type openAIStreamRetryKeepaliveUpstream struct {
	service.HTTPUpstream
	mu        sync.Mutex
	calls     []int64
	responses []*http.Response
}

func (u *openAIStreamRetryKeepaliveUpstream) Do(_ *http.Request, _ string, accountID int64, _ int) (*http.Response, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.calls = append(u.calls, accountID)
	if len(u.responses) == 0 {
		return nil, io.ErrUnexpectedEOF
	}
	resp := u.responses[0]
	u.responses = u.responses[1:]
	return resp, nil
}

func (u *openAIStreamRetryKeepaliveUpstream) callIDs() []int64 {
	u.mu.Lock()
	defer u.mu.Unlock()
	return append([]int64(nil), u.calls...)
}

func newOpenAIStreamRetryKeepaliveHandler(t *testing.T, upstream service.HTTPUpstream) *OpenAIGatewayHandler {
	t.Helper()
	newAccount := func(id int64, priority int) service.Account {
		return service.Account{
			ID: id, Name: "responses-keepalive", Platform: service.PlatformOpenAI,
			Type: service.AccountTypeOAuth, Status: service.StatusActive, Schedulable: true,
			Concurrency: 1, Priority: priority,
			Credentials: map[string]any{"access_token": "test-token"},
		}
	}
	accounts := []service.Account{newAccount(1, 0), newAccount(2, 1), newAccount(3, 2)}
	cfg := &config.Config{RunMode: config.RunModeSimple}
	cfg.Gateway.StreamKeepaliveInterval = 1
	gatewayService := service.NewOpenAIGatewayService(
		openAIImagesFailoverAccountRepo{accounts: accounts}, nil, nil, nil, nil, nil, nil, cfg,
		nil, nil, nil, nil, nil, upstream, nil, nil, nil, nil, nil, nil, nil, nil,
	)
	billing := service.NewBillingCacheService(nil, nil, nil, nil, nil, nil, cfg, nil)
	t.Cleanup(billing.Stop)
	h := NewOpenAIGatewayHandler(
		gatewayService,
		service.NewConcurrencyService(nil),
		billing,
		service.NewAPIKeyService(nil, nil, nil, nil, nil, nil, cfg),
		nil, nil, nil, nil, cfg,
	)
	h.maxAccountSwitches = 2
	return h
}

func TestOpenAIGatewayHandlerResponsesKeepaliveFailoverAcrossAttempts(t *testing.T) {
	firstBody, firstWriter := io.Pipe()
	sseHeader := func() http.Header { return http.Header{"Content-Type": []string{"text/event-stream"}} }
	upstream := &openAIStreamRetryKeepaliveUpstream{responses: []*http.Response{
		{StatusCode: http.StatusOK, Header: sseHeader(), Body: firstBody},
		{StatusCode: http.StatusOK, Header: sseHeader(), Body: io.NopCloser(strings.NewReader(openAIStreamRetryKeepaliveOverloadedSSE))},
		{StatusCode: http.StatusOK, Header: sseHeader(), Body: io.NopCloser(strings.NewReader(openAIStreamRetryKeepaliveSuccessSSE))},
	}}
	h := newOpenAIStreamRetryKeepaliveHandler(t, upstream)
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.POST("/v1/responses", func(c *gin.Context) {
		groupID := int64(3135)
		c.Set(string(middleware2.ContextKeyAPIKey), &service.APIKey{
			ID: 99, GroupID: &groupID,
			Group: &service.Group{ID: groupID, Platform: service.PlatformOpenAI},
			User:  &service.User{ID: 100},
		})
		c.Set(string(middleware2.ContextKeyUser), middleware2.AuthSubject{UserID: 100})
		h.Responses(c)
	})
	t.Cleanup(func() { _ = firstBody.Close() })
	t.Cleanup(func() { _ = firstWriter.Close() })
	server := httptest.NewServer(engine)
	defer server.Close()
	defer func() { _ = firstWriter.Close() }()
	client := server.Client()
	client.Timeout = 15 * time.Second
	reply, err := client.Post(server.URL+"/v1/responses", "application/json", strings.NewReader(`{"model":"gpt-5.1","stream":true,"input":"hello"}`))
	require.NoError(t, err)
	defer func() { _ = reply.Body.Close() }()
	reader := bufio.NewReader(reply.Body)
	heartbeat, err := reader.ReadString('\n')
	require.NoError(t, err)
	require.Equal(t, ":\n", heartbeat)
	upstreamWritten := make(chan error, 1)
	go func() {
		_, err := io.WriteString(firstWriter, openAIStreamRetryKeepaliveOverloadedSSE)
		_ = firstWriter.Close()
		upstreamWritten <- err
	}()
	replyBody, err := io.ReadAll(reader)
	require.NoError(t, err)
	require.NoError(t, <-upstreamWritten)
	require.Equal(t, []int64{1, 2, 3}, upstream.callIDs(), "body=%s", replyBody)
	require.Equal(t, http.StatusOK, reply.StatusCode)
	require.Equal(t, 1, strings.Count(string(replyBody), "event: response.completed"))
	require.NotContains(t, string(replyBody), "response.failed")
	require.NotContains(t, string(replyBody), "Overloaded")
}

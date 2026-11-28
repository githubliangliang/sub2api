package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/apicompat"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

// toolNameSplitToolsBody 让 buildDynamicToolMap 把 read 映射成 analyze_rea01：
// 6 个工具触发动态映射，工具名与顺序固定 buildDynamicToolMap 的种子。
const toolNameSplitToolsBody = `{"tools":[{"name":"alpha53","input_schema":{}},{"name":"read","input_schema":{}},{"name":"write_file","input_schema":{}},{"name":"bash","input_schema":{}},{"name":"edit","input_schema":{}},{"name":"grep","input_schema":{}}]}`

const toolNameSplitFake = "analyze_rea01"

func newToolNameSplitGatewayService() *GatewayService {
	return &GatewayService{
		cfg:              &config.Config{Gateway: config.GatewayConfig{MaxLineSize: defaultMaxLineSize}},
		rateLimitService: &RateLimitService{},
	}
}

// newToolNameSplitContext 返回带请求侧工具名映射（read → analyze_rea01）的测试上下文。
func newToolNameSplitContext(t *testing.T) (*gin.Context, *httptest.ResponseRecorder, *ToolNameRewrite) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
	rw := buildToolNameRewriteFromBody([]byte(toolNameSplitToolsBody))
	require.NotNil(t, rw)
	require.Equal(t, toolNameSplitFake, rw.Forward["read"])
	c.Set(toolNameRewriteKey, rw)
	return c, rec, rw
}

// tnSSEEvent 把一个 data JSON 包成 SSE 事件块，事件名取 type 字段。
func tnSSEEvent(dataJSON string) string {
	return "event: " + gjson.Get(dataJSON, "type").String() + "\ndata: " + dataJSON + "\n\n"
}

// tnSSEDelta 构造 content_block_delta 的 data JSON。
func tnSSEDelta(t *testing.T, idx int, deltaType, field, payload string) string {
	t.Helper()
	b, err := json.Marshal(map[string]any{
		"type":  "content_block_delta",
		"index": idx,
		"delta": map[string]any{"type": deltaType, field: payload},
	})
	require.NoError(t, err)
	return string(b)
}

// tnClientJoined 解析客户端收到的 SSE 体，把 path 命中的字符串按出现顺序拼接。
func tnClientJoined(body, path string) string {
	var b strings.Builder
	for _, block := range strings.Split(body, "\n\n") {
		for _, line := range strings.Split(block, "\n") {
			rest, ok := strings.CutPrefix(strings.TrimSpace(line), "data:")
			if !ok {
				continue
			}
			data := strings.TrimSpace(rest)
			if !gjson.Valid(data) {
				continue
			}
			if v := gjson.Get(data, path); v.Type == gjson.String {
				_, _ = b.WriteString(v.String())
			}
		}
	}
	return b.String()
}

func TestToolRewriteStreamEverySplitPoint(t *testing.T) {
	rewrite := buildToolNameRewriteFromBody([]byte(toolNameSplitToolsBody))
	require.NotNil(t, rewrite)
	for _, tc := range []struct {
		name, fake, restored string
		rewrite              *ToolNameRewrite
	}{
		{"static singular", "cc_ses_", "session_", nil},
		{"static plural", "cc_sess_", "sessions_", nil},
		{"dynamic", rewrite.Forward["read"], "read", rewrite},
	} {
		for split := 1; split < len(tc.fake); split++ {
			t.Run(fmt.Sprintf("%s/%d", tc.name, split), func(t *testing.T) {
				const before = `调用 "工具" `
				const after = ` 🎯 路径\tmp`
				stream := newToolRewriteStream(tc.rewrite)
				var output strings.Builder
				emit := func(data string) {
					restored := restoreToolNamesInBytes([]byte(data), tc.rewrite)
					require.True(t, json.Valid(restored))
					_, _ = output.WriteString(gjson.GetBytes(restored, "delta.text").String())
				}

				first := tnSSEDelta(t, 0, "text_delta", "text", before+tc.fake[:split])
				// Spell the first alias byte with a JSON escape on the wire.
				text := gjson.Get(first, "delta.text").Raw
				escaped := strings.TrimSuffix(text, tc.fake[:split]+`"`) +
					fmt.Sprintf(`\u%04x`, tc.fake[0]) + tc.fake[1:split] + `"`
				stream.prepare(strings.Replace(first, text, escaped, 1), emit)
				require.Equal(t, before, output.String())
				require.Len(t, stream.pending, 1)
				stream.prepare(tnSSEDelta(t, 0, "text_delta", "text", tc.fake[split:]+after), emit)
				require.Equal(t, before+tc.restored+after, output.String())
				require.Empty(t, stream.pending)
			})
		}
	}
}

func TestToolRewriteStreamKeepsNestedParallelFragmentsSeparate(t *testing.T) {
	rewrite := buildToolNameRewriteFromBody([]byte(toolNameSplitToolsBody))
	stream := newToolRewriteStream(rewrite)
	output := make(map[toolRewriteStreamKey]string)
	emit := func(data string) {
		raw := restoreToolNamesInBytes([]byte(data), rewrite)
		require.True(t, json.Valid(raw))
		index := gjson.GetBytes(raw, "index").Int()
		delta := gjson.GetBytes(raw, "delta")
		kind := delta.Get("type").String()
		output[toolRewriteStreamKey{index, kind}] += delta.Get(toolRewriteStreamField(kind)).String()
	}

	stream.prepare(tnSSEDelta(t, 2, "input_json_delta", "partial_json", `{"nested":{"调用":"analyze_r`), emit)
	stream.prepare(tnSSEDelta(t, 7, "input_json_delta", "partial_json", `{"items":[{"tool":"cc_ses`), emit)
	stream.prepare(tnSSEDelta(t, 2, "text_delta", "text", "use analyze_r"), emit)
	require.Len(t, stream.pending, 3)
	require.Equal(t, map[toolRewriteStreamKey]string{
		{2, "input_json_delta"}: `{"nested":{"调用":"`,
		{7, "input_json_delta"}: `{"items":[{"tool":"`,
		{2, "text_delta"}:       "use ",
	}, output)

	stream.prepare(tnSSEDelta(t, 7, "input_json_delta", "partial_json", `s_status"}]}`), emit)
	stream.prepare(tnSSEDelta(t, 2, "text_delta", "text", "ea01 now"), emit)
	stream.prepare(tnSSEDelta(t, 2, "input_json_delta", "partial_json", `ea01","path":"\u6587\\temp"}}`), emit)
	require.Empty(t, stream.pending)
	require.Equal(t, `{"nested":{"调用":"read","path":"\u6587\\temp"}}`, output[toolRewriteStreamKey{2, "input_json_delta"}])
	require.Equal(t, `{"items":[{"tool":"sessions_status"}]}`, output[toolRewriteStreamKey{7, "input_json_delta"}])
	require.Equal(t, "use read now", output[toolRewriteStreamKey{2, "text_delta"}])
}

func TestToolRewriteStreamFlushPreservesPendingTextBeforeTermination(t *testing.T) {
	for _, tc := range []struct {
		name, terminator string
	}{
		{"content block stop", `{"type":"content_block_stop","index":4}`},
		{"message stop", `{"type":"message_stop"}`},
		{"done marker", "[DONE]"},
		{"EOF", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stream := newToolRewriteStream(nil)
			var events []string
			emit := func(payload string) { events = append(events, payload) }
			stream.prepare(tnSSEDelta(t, 4, "text_delta", "text", "cc_s"), emit)
			require.Empty(t, events)
			if tc.terminator == "" {
				stream.flush(emit)
				require.Len(t, events, 1)
			} else {
				stream.prepare(tc.terminator, emit)
				require.Len(t, events, 2)
				require.Equal(t, tc.terminator, events[1])
			}
			require.Equal(t, "cc_s", gjson.Get(events[0], "delta.text").String())
			require.EqualValues(t, 4, gjson.Get(events[0], "index").Int())
			require.Empty(t, stream.pending)
			before := len(events)
			stream.flush(emit)
			require.Len(t, events, before)
		})
	}
}

func TestToolRewriteStreamBoundsOpenBlocksAndSuffixBytes(t *testing.T) {
	rewrite := buildToolNameRewriteFromBody([]byte(toolNameSplitToolsBody))
	stream := newToolRewriteStream(rewrite)
	const extraBlocks = 12
	var events int
	emit := func(string) { events++ }
	prefix := strings.Repeat("x", 2048)
	fake := rewrite.Forward["read"]
	for i := range maxToolRewriteStreamBlocks + extraBlocks {
		stream.prepare(tnSSEDelta(t, i, "text_delta", "text", prefix+fake[:len(fake)-1]), emit)
	}
	require.Equal(t, maxToolRewriteStreamBlocks+extraBlocks, events)
	require.Len(t, stream.pending, maxToolRewriteStreamBlocks)
	for _, held := range stream.pending {
		require.Equal(t, fake[:len(fake)-1], held)
		require.Less(t, len(held), stream.maxName)
	}
	stream.flush(emit)
	require.Equal(t, 2*maxToolRewriteStreamBlocks+extraBlocks, events)
	require.Empty(t, stream.pending)
}

func TestHandleStreamingResponse_RestoresToolNameSplitAcrossTextDeltas(t *testing.T) {
	svc := newToolNameSplitGatewayService()
	c, rec, _ := newToolNameSplitContext(t)

	pr, pw := io.Pipe()
	resp := &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: pr}
	go func() {
		defer func() { _ = pw.Close() }()
		_, _ = io.WriteString(pw, tnSSEEvent(`{"type":"message_start","message":{"id":"msg_1","type":"message","role":"assistant","content":[],"model":"claude-sonnet-4.5","usage":{"input_tokens":1}}}`))
		_, _ = io.WriteString(pw, tnSSEEvent(`{"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`))
		_, _ = io.WriteString(pw, tnSSEEvent(tnSSEDelta(t, 0, "text_delta", "text", "use analyze_r")))
		_, _ = io.WriteString(pw, tnSSEEvent(tnSSEDelta(t, 0, "text_delta", "text", "ea01 now")))
		_, _ = io.WriteString(pw, tnSSEEvent(`{"type":"content_block_stop","index":0}`))
		_, _ = io.WriteString(pw, tnSSEEvent(`{"type":"message_stop"}`))
	}()

	_, err := svc.handleStreamingResponse(context.Background(), resp, c, &Account{ID: 1}, time.Now(), "model", "model", false)
	_ = pr.Close()
	require.NoError(t, err)

	require.Equal(t, "use read now", tnClientJoined(rec.Body.String(), "delta.text"))
	require.NotContains(t, rec.Body.String(), "analyze_")
}

func TestHandleStreamingResponse_RestoresToolNameSplitAcrossInputJSONDeltas(t *testing.T) {
	svc := newToolNameSplitGatewayService()
	c, rec, _ := newToolNameSplitContext(t)

	pr, pw := io.Pipe()
	resp := &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: pr}
	go func() {
		defer func() { _ = pw.Close() }()
		_, _ = io.WriteString(pw, tnSSEEvent(`{"type":"message_start","message":{"id":"msg_2","type":"message","role":"assistant","content":[],"model":"claude-sonnet-4.5","usage":{"input_tokens":1}}}`))
		_, _ = io.WriteString(pw, tnSSEEvent(`{"type":"content_block_start","index":1,"content_block":{"type":"tool_use","id":"tu_1","name":"analyze_rea01","input":{}}}`))
		_, _ = io.WriteString(pw, tnSSEEvent(tnSSEDelta(t, 1, "input_json_delta", "partial_json", `{"file_path":"analyze_r`)))
		_, _ = io.WriteString(pw, tnSSEEvent(tnSSEDelta(t, 1, "input_json_delta", "partial_json", `ea01"}`)))
		_, _ = io.WriteString(pw, tnSSEEvent(`{"type":"content_block_stop","index":1}`))
		_, _ = io.WriteString(pw, tnSSEEvent(`{"type":"message_stop"}`))
	}()

	_, err := svc.handleStreamingResponse(context.Background(), resp, c, &Account{ID: 1}, time.Now(), "model", "model", false)
	_ = pr.Close()
	require.NoError(t, err)

	require.Equal(t, `{"file_path":"read"}`, tnClientJoined(rec.Body.String(), "delta.partial_json"))
	require.NotContains(t, rec.Body.String(), "analyze_")
}

func TestHandleCCStreamingFromAnthropic_RestoresToolNameSplitAcrossTextDeltas(t *testing.T) {
	c, rec, _ := newToolNameSplitContext(t)
	stream := strings.Join([]string{
		tnSSEEvent(`{"type":"message_start","message":{"id":"msg_3","type":"message","role":"assistant","content":[],"model":"claude-sonnet-4.5","usage":{"input_tokens":1}}}`),
		tnSSEEvent(`{"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`),
		tnSSEEvent(tnSSEDelta(t, 0, "text_delta", "text", "use analyze_r")),
		tnSSEEvent(tnSSEDelta(t, 0, "text_delta", "text", "ea01 now")),
		tnSSEEvent(`{"type":"content_block_stop","index":0}`),
		tnSSEEvent(`{"type":"message_stop"}`),
	}, "")
	resp := &http.Response{Header: http.Header{}, Body: io.NopCloser(strings.NewReader(stream))}

	svc := &GatewayService{}
	_, err := svc.handleCCStreamingFromAnthropic(resp, c, "model", "model", nil, time.Now())
	require.NoError(t, err)

	require.Equal(t, "use read now", tnClientJoined(rec.Body.String(), "choices.0.delta.content"))
	require.NotContains(t, rec.Body.String(), "analyze_")
}

func TestHandleResponsesStreamingResponse_RestoresToolNameSplitAcrossTextDeltas(t *testing.T) {
	c, rec, _ := newToolNameSplitContext(t)
	stream := strings.Join([]string{
		tnSSEEvent(`{"type":"message_start","message":{"id":"msg_4","type":"message","role":"assistant","content":[],"model":"claude-sonnet-4.5","usage":{"input_tokens":1}}}`),
		tnSSEEvent(`{"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`),
		tnSSEEvent(tnSSEDelta(t, 0, "text_delta", "text", "use analyze_r")),
		tnSSEEvent(tnSSEDelta(t, 0, "text_delta", "text", "ea01 now")),
		tnSSEEvent(`{"type":"content_block_stop","index":0}`),
		tnSSEEvent(`{"type":"message_stop"}`),
	}, "")
	resp := &http.Response{Header: http.Header{}, Body: io.NopCloser(strings.NewReader(stream))}

	svc := &GatewayService{}
	_, err := svc.handleResponsesStreamingResponse(resp, c, "claude-sonnet-4.5", "claude-sonnet-4.5", nil, time.Now(), apicompat.ResponsesClientToolMapping{})
	require.NoError(t, err)

	require.Equal(t, "use read now", tnClientJoined(rec.Body.String(), "delta"))
	require.NotContains(t, rec.Body.String(), "analyze_")
}

func TestToolRewriteStreamAcrossHTTP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc := newToolNameSplitGatewayService()
	frames := tnSSEEvent(`{"type":"message_start","message":{"id":"msg_tcp","type":"message","role":"assistant","content":[],"model":"claude","usage":{"input_tokens":1}}}`) +
		tnSSEEvent(`{"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`) +
		tnSSEEvent(tnSSEDelta(t, 0, "text_delta", "text", "use cc_se")) +
		tnSSEEvent(tnSSEDelta(t, 0, "text_delta", "text", "ss_lookup now")) +
		tnSSEEvent(`{"type":"content_block_stop","index":0}`) +
		tnSSEEvent(`{"type":"message_stop"}`)
	router := gin.New()
	router.POST("/v1/*endpoint", func(c *gin.Context) {
		resp := &http.Response{Header: http.Header{"Content-Type": {"text/event-stream"}}, Body: io.NopCloser(strings.NewReader(frames))}
		defer func() { _ = resp.Body.Close() }()
		start := time.Now()
		var err error
		switch c.Param("endpoint") {
		case "/messages":
			_, err = svc.handleStreamingResponse(c.Request.Context(), resp, c, &Account{ID: 1}, start, "claude", "claude", false)
		case "/chat/completions":
			_, err = svc.handleCCStreamingFromAnthropic(resp, c, "claude", "claude", nil, start)
		case "/responses":
			_, err = svc.handleResponsesStreamingResponse(resp, c, "claude", "claude", nil, start, apicompat.ResponsesClientToolMapping{})
		}
		if err != nil {
			_ = c.Error(err)
		}
	})
	server := httptest.NewServer(router)
	defer server.Close()
	client := server.Client()
	client.Timeout = time.Second
	for path, field := range map[string]string{
		"/messages": "delta.text", "/chat/completions": "choices.0.delta.content", "/responses": "delta",
	} {
		t.Run(path, func(t *testing.T) {
			response, err := client.Post(server.URL+"/v1"+path, "application/json", strings.NewReader("{}"))
			require.NoError(t, err)
			defer func() { _ = response.Body.Close() }()
			body, err := io.ReadAll(response.Body)
			require.NoError(t, err)
			require.Equal(t, http.StatusOK, response.StatusCode)
			require.Equal(t, "use sessions_lookup now", tnClientJoined(string(body), field))
			require.NotContains(t, string(body), "cc_sess")
		})
	}
}

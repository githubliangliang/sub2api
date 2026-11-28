package service

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/apicompat"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestAnthropicBridgesReasoningUsageAcrossStreamingModes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	stream := strings.Join([]string{
		`event: message_start`,
		`data: {"type":"message_start","message":{"id":"msg_reasoning","model":"claude-sonnet-4-6","usage":{"input_tokens":2,"cache_read_input_tokens":3,"output_tokens":5,"output_tokens_details":{"thinking_tokens":3}}}}`,
		"",
		`event: content_block_start`,
		`data: {"type":"content_block_start","index":0,"content_block":{"type":"text","text":"answer"}}`,
		"",
		`event: content_block_stop`,
		`data: {"type":"content_block_stop","index":0}`,
		"",
		`event: message_delta`,
		`data: {"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":7,"output_tokens_details":{"thinking_tokens":0}}}`,
		"",
		`event: message_stop`,
		`data: {"type":"message_stop"}`,
		"",
		"",
	}, "\n")

	for _, protocol := range []string{"responses", "chat"} {
		for _, streaming := range []bool{false, true} {
			for _, tc := range []struct {
				name, replace, want string
			}{
				{"latest zero overrides start", "", "0"},
				{"missing delta detail retains start", `"output_tokens_details":{}`, "3"},
				{"latest positive clamped", `"output_tokens_details":{"thinking_tokens":20}`, "7"},
				{"invalid negative omitted", `"output_tokens_details":{"thinking_tokens":-1}`, ""},
			} {
				mode := "buffered"
				if streaming {
					mode = "streaming"
				}
				t.Run(protocol+"/"+mode+"/"+tc.name, func(t *testing.T) {
					upstream := stream
					if tc.replace != "" {
						upstream = strings.Replace(stream, `"output_tokens_details":{"thinking_tokens":0}`, tc.replace, 1)
					}
					resp := &http.Response{Header: make(http.Header), Body: io.NopCloser(strings.NewReader(upstream))}
					rec := httptest.NewRecorder()
					c, _ := gin.CreateTestContext(rec)
					c.Request = httptest.NewRequest(http.MethodPost, "/", nil)
					svc := &GatewayService{}
					start := time.Now()
					model := "claude-sonnet-4-6"
					var got *ForwardResult
					var err error
					switch {
					case protocol == "responses" && streaming:
						got, err = svc.handleResponsesStreamingResponse(resp, c, model, model, nil, start, apicompat.ResponsesClientToolMapping{})
					case protocol == "responses":
						got, err = svc.handleResponsesBufferedStreamingResponse(resp, c, model, model, nil, start, apicompat.ResponsesClientToolMapping{})
					case streaming:
						got, err = svc.handleCCStreamingFromAnthropic(resp, c, model, model, nil, start)
					default:
						got, err = svc.handleCCBufferedFromAnthropic(resp, c, model, model, nil, start)
					}
					require.NoError(t, err)
					require.Equal(t, 2, got.Usage.InputTokens)
					require.Equal(t, 3, got.Usage.CacheReadInputTokens)
					require.Equal(t, 7, got.Usage.OutputTokens)
					body := rec.Body.String()
					if streaming {
						prefix := "data: "
						for _, line := range strings.Split(body, "\n") {
							payload, ok := strings.CutPrefix(line, prefix)
							if ok && (gjson.Get(payload, "response.usage").Exists() || gjson.Get(payload, "usage").IsObject()) {
								body = payload
							}
						}
					}
					path := "usage.output_tokens_details.reasoning_tokens"
					if protocol == "responses" && streaming {
						path = "response." + path
					}
					if protocol == "chat" {
						path = "usage.completion_tokens_details.reasoning_tokens"
					}
					require.Equal(t, tc.want, gjson.Get(body, path).Raw, rec.Body.String())
				})
			}
		}
	}
}

package service

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestGeminiClientRejectsSSEComments(t *testing.T) {
	cases := []struct {
		name string
		hint string
		want bool
	}{
		{"go-genai (Antigravity CLI)", "google-genai-sdk/1.71.0 gl-go/go1.28-20260721-RC03 cl/951519500 +3ebc191975 X:fieldtrack,boringcrypto", true},
		{"python-genai", "google-genai-sdk/1.20.0 gl-python/3.12.4", true},
		{"old js-genai", "google-genai-sdk/1.30.0 gl-node/22.3.0", true},
		{"last incompatible js-genai", "google-genai-sdk/1.31.9 gl-node/22.3.0", true},
		{"first compatible js-genai", "google-genai-sdk/1.32.0 gl-node/22.3.0", false},
		{"js-genai v2", "google-genai-sdk/2.0.0 gl-node/22.3.0", false},
		{"invalid version", "google-genai-sdk/1.30.no gl-node/22.3.0", false},
		{"gemini-cli", "GeminiCLI/0.60.0 (darwin; arm64)", false},
		{"curl", "curl/8.7.1", false},
		{"empty", "", false},
		{"case-insensitive", "Google-GenAI-SDK/1.0.0 GL-Go/go1.27", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, geminiClientRejectsSSEComments(tc.hint))
		})
	}
}

func TestDownstreamRejectsSSECommentsReadsBothHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := newAntigravityCompatContext(http.MethodPost, "/v1beta/models/gemini-3.8-flash:streamGenerateContent", nil)
	require.False(t, downstreamRejectsSSEComments(c))

	c.Request.Header.Set("X-Goog-Api-Client", "google-genai-sdk/1.71.0 gl-go/go1.28")
	require.True(t, downstreamRejectsSSEComments(c))

	c.Request.Header.Del("X-Goog-Api-Client")
	c.Request.Header.Set("User-Agent", "google-genai-sdk/1.71.0 gl-go/go1.28")
	require.True(t, downstreamRejectsSSEComments(c))

	c.Request.Header.Set("User-Agent", "GeminiCLI/0.70.0")
	c.Request.Header.Set("X-Goog-Api-Client", "google-genai-sdk/1.30.0 gl-node/v24.22.3")
	require.True(t, downstreamRejectsSSEComments(c))
	c.Request.Header.Set("X-Goog-Api-Client", "google-genai-sdk/1.32.0 gl-node/v24.22.3")
	require.False(t, downstreamRejectsSSEComments(c))

	require.False(t, downstreamRejectsSSEComments(nil))
}

type geminiKeepaliveSignalWriter struct {
	gin.ResponseWriter
	keepalive chan struct{}
	once      sync.Once
}

func (w *geminiKeepaliveSignalWriter) Write(data []byte) (int, error) {
	n, err := w.ResponseWriter.Write(data)
	if strings.Contains(string(data[:n]), ":\n\n") {
		w.once.Do(func() { close(w.keepalive) })
	}
	return n, err
}

func (w *geminiKeepaliveSignalWriter) WriteString(data string) (int, error) {
	return w.Write([]byte(data))
}

// Keep the upstream open until the ordinary client actually receives a
// keepalive. The first ticker may precede lastDataAt+interval and be skipped;
// a fixed 1.2s sleep could close the stream before its next eligible tick.
func runAntigravityGeminiStreamWithIdle(t *testing.T, userAgent string, wantKeepalive bool) string {
	t.Helper()
	gin.SetMode(gin.TestMode)
	svc := newAntigravityCompatService(
		config.GatewayConfig{MaxLineSize: defaultMaxLineSize, StreamKeepaliveInterval: 1},
		nil,
	)
	c, recorder := newAntigravityCompatContext(http.MethodPost, "/v1beta/models/gemini-3.8-flash:streamGenerateContent", nil)
	keepalive := make(chan struct{})
	c.Writer = &geminiKeepaliveSignalWriter{ResponseWriter: c.Writer, keepalive: keepalive}
	if userAgent != "" {
		c.Request.Header.Set("User-Agent", userAgent)
	}
	reader, writer := io.Pipe()
	t.Cleanup(func() { _ = reader.Close(); _ = writer.Close() })
	resp := &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: reader}
	done := make(chan error, 1)
	go func() {
		_, err := svc.handleGeminiStreamingResponse(c, resp, time.Now())
		done <- err
	}()
	_, err := io.WriteString(
		writer,
		`data: {"response":{"responseId":"resp_1","candidates":[{"content":{"parts":[{"text":"partial"}]}}],"usageMetadata":{"promptTokenCount":8,"candidatesTokenCount":1}}}`+"\n\n",
	)
	require.NoError(t, err)
	sawKeepalive := false
	if wantKeepalive {
		select {
		case <-keepalive:
			sawKeepalive = true
		case <-time.After(5 * time.Second):
		}
	} else {
		time.Sleep(2200 * time.Millisecond)
	}
	require.NoError(t, writer.Close())
	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("stream did not stop after the upstream closed")
	}
	require.NoError(t, reader.Close())
	if wantKeepalive {
		require.True(t, sawKeepalive, "ordinary client never received an idle keepalive")
	}
	return recorder.Body.String()
}

func TestAntigravityGeminiStreamKeepsCommentKeepaliveForOrdinaryClients(t *testing.T) {
	out := runAntigravityGeminiStreamWithIdle(t, "curl/8.7.1", true)
	require.Contains(t, out, ":\n\n", "ordinary clients should still get the idle keepalive")
	require.Contains(t, out, `"text":"partial"`)
}

func TestAntigravityGeminiStreamSkipsCommentKeepaliveForGoGenai(t *testing.T) {
	out := runAntigravityGeminiStreamWithIdle(t, "google-genai-sdk/1.71.0 gl-go/go1.28-20260721-RC03", false)
	require.Contains(t, out, `"text":"partial"`)
	for _, event := range strings.Split(out, "\n\n") {
		require.False(t, strings.HasPrefix(event, ":"), "go-genai must never receive an SSE comment event, got %q", event)
	}
}

func TestAntigravityGeminiStreamSkipsCommentKeepaliveForOldJsGenai(t *testing.T) {
	out := runAntigravityGeminiStreamWithIdle(t, "google-genai-sdk/1.30.0 gl-node/v24.22.3", false)
	require.Contains(t, out, `"text":"partial"`)
	require.NotContains(t, out, ":\n\n")
}

func TestAntigravityGeminiSSEKeepaliveOverTCP(t *testing.T) {
	const path = "/v1beta/models/gemini-3.8-flash:streamGenerateContent"
	const first = `data: {"response":{"responseId":"resp_tcp","candidates":[{"content":{"parts":[{"text":"partial"}]}}],"usageMetadata":{"promptTokenCount":8,"candidatesTokenCount":1}}}` + "\n\n"
	const last = `data: {"response":{"responseId":"resp_tcp","candidates":[{"finishReason":"STOP"}],"usageMetadata":{"promptTokenCount":8,"candidatesTokenCount":3}}}` + "\n\ndata: [DONE]\n\n"
	for _, tc := range []struct {
		name, header, hint string
		wantComments       bool
	}{
		{"js-130-user-agent", "User-Agent", "google-genai-sdk/1.30.0 gl-node/v24.22.3", false},
		{"js-131-api-client", "X-Goog-Api-Client", "google-genai-sdk/1.31.9 gl-node/v24.22.3", false},
		{"js-132-user-agent", "User-Agent", "google-genai-sdk/1.32.0 gl-node/v24.22.3", true},
		{"js-2-api-client", "X-Goog-Api-Client", "google-genai-sdk/2.0.0 gl-node/v24.22.3", true},
		{"invalid-js-version", "User-Agent", "google-genai-sdk/1.30.no gl-node/v24.22.3", true},
		{"go", "User-Agent", "google-genai-sdk/1.71.0 gl-go/go1.28", false},
		{"python", "X-Goog-Api-Client", "google-genai-sdk/1.20.0 gl-python/3.12.4", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			svc := newAntigravityCompatService(config.GatewayConfig{StreamKeepaliveInterval: 1}, nil)
			upstream, upstreamWriter := io.Pipe()
			type streamOutcome struct {
				result *antigravityStreamResult
				err    error
			}
			handled := make(chan streamOutcome, 1)
			router := gin.New()
			router.POST(path, func(c *gin.Context) {
				resp := &http.Response{StatusCode: http.StatusOK, Body: upstream}
				result, err := svc.handleGeminiStreamingResponse(c, resp, time.Now())
				handled <- streamOutcome{result, err}
			})
			server := httptest.NewServer(router)
			t.Cleanup(server.Close)
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			t.Cleanup(cancel)
			t.Cleanup(func() { _ = upstreamWriter.Close(); _ = upstream.Close() })
			sendTerminal := make(chan struct{})
			producer := make(chan error, 1)
			go func() {
				defer func() { _ = upstreamWriter.Close() }()
				if _, err := io.WriteString(upstreamWriter, first+": upstream fixture\n\n"); err != nil {
					producer <- err
					return
				}
				select {
				case <-sendTerminal:
					_, err := io.WriteString(upstreamWriter, last)
					producer <- err
				case <-ctx.Done():
					producer <- ctx.Err()
				}
			}()

			req, err := http.NewRequestWithContext(ctx, http.MethodPost, server.URL+path, nil)
			require.NoError(t, err)
			req.Header.Set(tc.header, tc.hint)
			resp, err := server.Client().Do(req)
			require.NoError(t, err)
			defer func() { _ = resp.Body.Close() }()
			require.Equal(t, http.StatusOK, resp.StatusCode)
			require.Contains(t, resp.Header.Get("Content-Type"), "text/event-stream")

			type wireOutcome struct {
				body string
				err  error
			}
			firstRead := make(chan struct{}, 1)
			keepalive := make(chan struct{}, 1)
			wire := make(chan wireOutcome, 1)
			go func() {
				scanner := bufio.NewScanner(resp.Body)
				var body strings.Builder
				for scanner.Scan() {
					line := scanner.Text()
					_, _ = body.WriteString(line)
					_ = body.WriteByte('\n')
					if strings.Contains(line, `"text":"partial"`) {
						firstRead <- struct{}{}
					}
					if line == ":" {
						select {
						case keepalive <- struct{}{}:
						default:
						}
					}
				}
				wire <- wireOutcome{body.String(), scanner.Err()}
			}()
			select {
			case <-firstRead:
			case <-ctx.Done():
				t.Fatal("downstream did not receive the first SSE frame")
			}
			if tc.wantComments {
				select {
				case <-keepalive:
				case <-ctx.Done():
					t.Fatal("downstream did not receive a live idle keepalive")
				}
			} else {
				// Hold the upstream beyond two 1s ticks because the first tick
				// can be earlier than lastDataAt plus the configured interval.
				timer := time.NewTimer(2200 * time.Millisecond)
				defer timer.Stop()
				select {
				case <-timer.C:
				case <-ctx.Done():
					t.Fatal("upstream idle window did not complete")
				}
			}
			close(sendTerminal)
			require.NoError(t, <-producer)
			outcome := <-wire
			require.NoError(t, outcome.err)
			if tc.wantComments {
				require.Contains(t, outcome.body, ": upstream fixture\n\n")
				require.Contains(t, outcome.body, "\n:\n\n")
			} else {
				for _, line := range strings.Split(outcome.body, "\n") {
					require.False(t, strings.HasPrefix(line, ":"), "unexpected SSE comment %q", line)
				}
			}
			require.Contains(t, outcome.body, `"finishReason":"STOP"`)
			require.Equal(t, 1, strings.Count(outcome.body, "data: [DONE]\n\n"))
			stream := <-handled
			require.NoError(t, stream.err)
			require.NotNil(t, stream.result)
			require.False(t, stream.result.clientDisconnect)
			require.Equal(t, 8, stream.result.usage.InputTokens)
			require.Equal(t, 3, stream.result.usage.OutputTokens)
		})
	}
}

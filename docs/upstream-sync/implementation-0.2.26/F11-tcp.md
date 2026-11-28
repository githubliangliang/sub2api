# F11 Gemini SSE compatibility over a downstream TCP connection

The test drives the production Antigravity Gemini streaming handler from an HTTP client and a real local Gin HTTP server. The upstream is an in-memory pipe, with a provider comment, a partial data frame, and a terminal usage frame followed by one `[DONE]`. The controls that expect a local keepalive wait to observe it on the TCP connection before allowing the upstream to finish.

- The immutable entry replay used `TZ=UTC go test -overlay /tmp/sub2api-impl026/F11-baseline-overlay.json -tags unit ./internal/service -run '^TestAntigravityGeminiSSEKeepaliveOverTCP$' -count=1 -json`. JS 1.30.0 via User-Agent and 1.31.9 via X-Goog-Api-Client failed on an unexpected provider comment. The other five subtests passed. See `F11-tcp-baseline.jsonl`.
- The final tree passed the same command without the overlay, with 1 top-level test and 7 subtests in 2.283 seconds. Old JS, Go and Python receive no SSE comments. JS 1.32.0, JS 2.0.0 and malformed JS versions receive both the provider comment and live local keepalive. All cases preserve the STOP frame, one `[DONE]`, and 8 input / 3 output tokens. See `F11-tcp-final.jsonl`.
- The corresponding `go test -race` rerun passed all seven subtests in 3.278 seconds. See `F11-tcp-race.jsonl`.
- This fixture exercises the downstream compatibility and idle behavior with synthetic client headers and upstream payloads. It does not run provider SDKs or exercise downstream cancellation.
- After the final lint-only adjustment and replay, the test file `backend/internal/service/gemini_sse_comment_compat_test.go` hashes to `16473ce2e0546680d2ebe019293eb4a95142ce6692c5aaeb1fe395bd01f61195`.

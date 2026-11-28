# S02 terminal sticky CAS through Messages HTTP

A local HTTP client runs the real Messages handler and forwarding path, with production HTTP transport to a second local upstream server and the production gateway cache Lua script in miniredis. The scheduler uses fixture account snapshots so a rate change can make a previously admitted account too expensive. A second independent Redis client writes the competing binding while the serving account is blocked before returning its body.

- Immutable-entry replay with `TZ=UTC go test -overlay /tmp/sub2api-impl026/S02-http-baseline-overlay.json -tags unit ./internal/handler -run '^TestGatewayMessagesStickyProfitTerminalRedis$' -count=1 -json` had two expected failures on competing bindings clobbered by the pre-existing unconditional terminal write. The two owned-binding controls passed.
- Current `TZ=UTC go test -tags unit ./internal/handler -run '^TestGatewayMessagesStickyProfitTerminalRedis$' -count=1 -json` passed the test and all four subtests in 2.052 seconds. The two profit-gate cases replace the binding to failed account A with successful B. The retry case logs exclusions 0 → 1 → 2 → 0 across real 503 failover and the two-second retry, with A now too costly and B succeeding on its second attempt.
- The two concurrent controls preserve account C under the profit gate and account A in ordinary failover. Both preserve the concurrent binding's two-minute TTL. A second group using the same session retains its own account A and three-minute TTL in all cases.
- `go test -race` with the same test selection passed the test and all four subtests in 3.145 seconds. Logs are `S02-http-baseline.jsonl`, `S02-http-initial.jsonl` for the current implementation, and `S02-http-race.jsonl`.
- The fixture uses a second Redis client for the competing write and covers successful buffered Messages forwarding. Existing handler cancellation and streaming tests and repository TTL tests cover the complementary paths.

`backend/internal/handler/gateway_sticky_profit_redis_test.go` SHA-256 is `504ebd62438c75cc7a62cf748916aa8c8de71d2096182770a2cfc3af42e45197`.

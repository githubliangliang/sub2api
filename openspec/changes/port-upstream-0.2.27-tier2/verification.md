# Verification（产品已实施）

通过 32/32 项。详细命令、原始日志、过程修复与边界见[实施记录](../../../docs/upstream-sync/implementation-0.2.27/README.md)。

| 字段 | 实际证据 |
|---|---|
| 实际实施起点 HEAD 与工作区 | `2957b1d670c0d8fbe323fd90e6b685d5b685449f`（VERSION `1.1.29`），由两个隔离 worktree Codex agent 并行开发并零冲突 3-way 合并。[状态](../../../docs/upstream-sync/implementation-0.2.27/initial-status.txt) · [起点事实](../../../docs/upstream-sync/implementation-0.2.27/initial-facts.json) |
| 最终源与测试哈希 | 组合验收 100 份源与测试文件快照（51 源 + 49 测试）。[文件 SHA-256](../../../docs/upstream-sync/implementation-0.2.27/implementation-files.sha256) |
| 后端 unit/build/lint/race | 全量 55 个测试包 **10,982 顶层 / 22,989 含子例通过**（16 既有跳过、0 失败）；8 包定向 `-race` **1,323 顶层 / 2,411 含子例通过**；`golangci-lint` **0 issues**；`embed` 单二进制构建通过（121,946,272 B，输出 `Sub2API 1.1.29`）。[全量日志](../../../docs/upstream-sync/implementation-0.2.27/backend-full-unit.json) · [竞态汇总](../../../docs/upstream-sync/implementation-0.2.27/race-final-summary.json) · [lint 日志](../../../docs/upstream-sync/implementation-0.2.27/golangci-lint-final.log) |
| 实际 HTTP/SSE/WS/SQLite/miniredis | 真实回环 TLS HTTP/2 连接重置、本地 HTTP/SSE/WS、SQLite 与 miniredis 全部通过。[实施记录](../../../docs/upstream-sync/implementation-0.2.27/README.md) |
| 固定 quota、dedup、独立用户费和账号成本 | 真实 SQLite `UsageBillingDedup`/`FixedWindow`/`QuotaWindow` 与独立账号成本控制在全量 unit 与 `-race` 下均通过。[竞态汇总](../../../docs/upstream-sync/implementation-0.2.27/race-final-summary.json) |
| 前端与浏览器 | `typecheck` / `lint:check` / `build` 0 错；全量 Vitest **302 文件 2,360 通过 / 2 既有跳过**；critical **179 通过 / 2 既有跳过**；桌面（1440×900）与移动（390×700）真实 Chrome 验证实际 `dist` 产物 S08 通过，0 `pageerror`。[前端门禁](../../../docs/upstream-sync/implementation-0.2.27/frontend-checks.json) · [浏览器验收](../../../docs/upstream-sync/implementation-0.2.27/browser-acceptance.json) |
| 依赖与 1C1G 资源核验 | S09 MVS **仅变更 `golang.org/x/image v0.41.0 → v0.45.0`**，`go mod verify` 与 `golang.org/x/image/draw` 通过；S03 适配 1C1G 预算为 **32 MiB/连接、128 MiB/进程**，`GOMAXPROCS=1` 并发与 1013 溢出校验通过；64MiB/40MiB/8MiB/120s 既有默认保持。[依赖核验](../../../docs/upstream-sync/implementation-0.2.27/deps-and-lint.json) · [1C1G 夹具](../../../docs/upstream-sync/implementation-0.2.27/s03-1c1g-fixture.log) |
| 版本、schema、生成代码与旧 OpenSpec 保护 | VERSION `1.1.29`、Go `1.27.4`、SQLite `230`、auth `21`、Ent/Wire、冻结 `source-baseline.md`/`source-feature-map.md`/`evidence-0.2.27/` 及旧 21 活动变更 / 579 完成任务全部保持。[范围校验](../../../docs/upstream-sync/implementation-0.2.27/validation.json) |
| 原始失败、过程失败和最终通过 | 保留 S07 `triggerRuntimeSnapshotRefresh` 多余 `s.stopped()` 缺陷修复、Go 1.27 `x/net/http2` lint 改写真实 TLS HTTP/2 测试、413 旧测断言调整及首轮 `-race` 范围记录。[实施记录 §2](../../../docs/upstream-sync/implementation-0.2.27/README.md#2-独立验收发现与修复过程保留原始失败) |
| 严格 OpenSpec 与最终提交/范围复验 | `openspec validate port-upstream-0.2.27-tier2 --strict` 退出 0；经用户授权随本次本地提交保存，未执行 push/release/archive。[范围校验](../../../docs/upstream-sync/implementation-0.2.27/validation.json) |

| 簇 | 实际验收与证据 |
|---|---|
| S01 OpenAI 上游出字前 HTTP/2 连接重置同账号重试一次 | `openai_upstream_connection_reset_retry_test.go`（含真实回环 TLS HTTP/2 `r.ProtoMajor == 2` 重置重放）覆盖建连/流首输出前单次重试、二次终止、纯心跳允许、已输出/已提交/无 GetBody/dial/timeout/cancel 禁重试，unit + `-race` 通过。 |
| S02 Codex /models ETag 与 WS codex.response.metadata 对齐 | `openai_codex_models_etag_test.go`、`openai_codex_models_etag_ws_test.go`、`gateway_models_test.go`、`openai_codex_models_service_test.go` 覆盖弱 ETag、OAuth/API Key 记录、WS 改写/清除与容量淘汰，unit + `-race` 通过。 |
| S03 WS HTTP 桥接回放历史内存上限与 1013 保护 | `openai_ws_http_bridge_history_test.go`、`openai_ws_http_bridge_test.go`、`openai_ws_http_bridge_resume_test.go` 与 `GOMAXPROCS=1` 夹具验证 32MiB/连接、128MiB/进程预算、1013 优雅关闭、不罚账号健康与并发 `-race` 通过。 |
| S04 429/503 限流与号池冷却响应返回有上限 Retry-After | `retry_after_test.go`、`gateway_model_availability_test.go`、`no_account_error_test.go`、`openai_gateway_credential_failover_test.go`、`openai_body_limit_passthrough_rule_test.go` 验证默认 300s 封顶、ms/s/HTTP-date/body 解析、capacity_shed/5xx/413/404 抑制与全池冷却计算，unit + `-race` 通过。 |
| S05 Antigravity 会话中途 system 通知保留原位以提升前缀缓存命中 | `system_notice_test.go` 验证前置 system 入 `systemInstruction`、模型回复后 system 包裹 `<system-reminder>` 留原位、维持 `functionCall→functionResponse` 相邻及文本块/字符串一致性，unit + `-race` 通过。 |
| S06 OpenAI 手动重置额度优先消耗最早到期重置卡 | `openai_quota_manual_reset_test.go` 与 `openai_quota_spark_window_test.go` 验证 24 行内部 ID 解析、选最早到期 `credit_id`、缺失/不完整/失败安全降级无 `credit_id`、shadow 409 拒绝及 DTO 零泄露，unit + `-race` 通过。 |
| S07 内容审核后台 Worker 优雅退出 Stop() | 6 份审核测试在修复 `triggerRuntimeSnapshotRefresh` 合同后全部通过，验证幂等/nil/重复 `Stop()`、在途任务与运行时刷新同步等待及零竞态，unit + `-race` 通过。 |
| S08 用户端 Keys/Usage 页面用量与错误列表竞态及不可用态修复 | `KeysView.spec.ts`（18/18）、`UsageView.spec.ts`（16/16）及桌面/移动真实 Chrome 验证 `—`/`statsUnavailable` 展示、刷新恢复与 `errorReqSeq` 乱序/切 tab/卸载隔离。 |
| S09 golang.org/x/image CVE 安全维护升级至 v0.45.0 | `go list -m all` MVS 仅变更 `golang.org/x/image v0.41.0 → v0.45.0`，`go mod verify`、`golang.org/x/image/draw` 与 `UserService` 头像测试全量 unit + `-race` 通过。 |

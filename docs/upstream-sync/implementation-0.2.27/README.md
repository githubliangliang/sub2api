# 上游 v0.2.27 第一、第二档实施与独立验收记录（2026-12-02）

本记录对应已完成的 [v0.2.27 第1档（F01–F12，41/41）](../../../openspec/changes/port-upstream-0.2.27-tier1/verification.md) 与 [v0.2.27 第2档（S01–S09，32/32）](../../../openspec/changes/port-upstream-0.2.27-tier2/verification.md)，覆盖 21 簇 / 23 个选定 PR。实施代码由两个隔离 git worktree 中的 Codex agent 并行编写，经无冲突 3-way 合并到主工作区后，由主会话完成全部缺陷诊断、修复与独立全量验收。

> 冻结来源与评估基线见 [PORTING-0.2.27.md](../PORTING-0.2.27.md) 与 [evidence-0.2.27/MANIFEST.md](../evidence-0.2.27/MANIFEST.md)；本记录不回写任何评估期 `source-baseline.md`、`source-feature-map.md` 或 `evidence-0.2.27/` 文件。

## 1. 实际实施起点与产物清单

- **实际实施起点 HEAD**：`2957b1d670c0d8fbe323fd90e6b685d5b685449f`（`VERSION 1.1.29`，含评估期新增文档与两份未实施 OpenSpec；详见 [initial-facts.json](initial-facts.json)、[initial-status.txt](initial-status.txt)）。
- **最终源码与测试哈希**：共 **100 份文件**（51 份产品源码/配置/模块文件 + 49 份测试文件），逐文件 SHA-256 见 [implementation-files.sha256](implementation-files.sha256)。
- **并行合并与共享文件**：两个隔离 worktree（`agent-a92915c50e37e1ff1`、`agent-a5022a66e7b51e351`）对 5 个共享 Go 文件（`openai_gateway_handler.go`、`openai_gateway_response_handling.go`、`openai_ws_forwarder_ingress.go`、`openai_ws_http_bridge.go`、`openai_ws_v2_passthrough_adapter.go`）均通过 `git merge-file` 零冲突完成 3-way 合并，合并后两个临时 worktree 与分支均已清理。

## 2. 独立验收发现与修复过程（保留原始失败）

所有过程失败日志均保留于本目录，不以最终通过掩盖修复过程：

1. **合并签名衔接（[merge-initial-service.jsonl.gz](merge-initial-service.jsonl.gz)）**：Tier 1 新增 `openai_ws_failed_event_safety_review_test.go:180` 调用 `proxyOpenAIWSHTTPBridgeTurn` 缺少 Tier 2 S03 新增的 `*openAIWSToolCallReplayCollector` 参数；补传 `nil` 后编译通过。
2. **S07 真实实现缺陷（[merge-second-service.jsonl.gz](merge-second-service.jsonl.gz)）**：Codex 2 在 `content_moderation.go` 的 `triggerRuntimeSnapshotRefresh()` 中多加了 `s.stopped()` 拦截，违背上游 `Stop()` 合同（停掉后台 worker 后调用方显式触发的刷新仍应执行，再次 `Stop()` 会等待完成），导致 `TestRecordCyberPolicyEvent_RuntimeSnapshotRefreshFailureKeepsStaleScope` 超时失败；移除该多余拦截后恢复通过。
3. **F01 `\u` 转义键边界加固**：`openai_page_context.go` 的 `mayContainCodexAgentContext` 改为含 `\u` 时直接放行进入 `hasUniqueJSONMembers` + `json.Unmarshal`，确保如 `"input"` 等转义键名不会被 `gjson` 漏检。
4. **旧回归测试与本 fork 合同适配（[merge-initial-7pkg.jsonl.gz](merge-initial-7pkg.jsonl.gz)、[merge-second-service.jsonl.gz](merge-second-service.jsonl.gz)）**：
   - `openai_page_context_024_test.go`：旧测预期未知 `agent` 名称不归一化，F01(#9194) 已改为泛化归一化。
   - `openai_body_limit_passthrough_rule_test.go`：旧测预期 413 透传 `Retry-After`，S04(#9197) 明确仅显式非降载 HTTP 429 下发 `Retry-After`。
   - `gemini_messages_compat_service_test.go`：旧测预期 `customAnnotation`/`dependentSchemas` 原样保留，F08(#9167) 按 Vertex 白名单剥离并写入 `description` 的 `[Constraint: ...]`，同时保留原输入对象零变异断言。
   - `scheduler_cache_unit_test.go`：适配本 fork 既有 `GrokMediaGenerationEligibility`（无权威额度快照返回 `billing_inconclusive` 而非 `billing_free_tier`）与 `filterSchedulerCredentials` 保留 `api_key` 而不复制 `access_token`/`subscription_tier`。
   - `openai_alpha_search_test.go`：本 fork 无上游未选 `organization_disabled` 400 规则，改用本地既有 `server_is_overloaded` 400 验证原分类优先于 `OpenAIAlphaSearchRejectedReason`。
5. **Go 1.27 `golangci-lint` 7 项测试告警（[golangci-lint.log](golangci-lint.log) → [golangci-lint-final.log](golangci-lint-final.log)）**：Codex 2 新增的 `TestOpenAIForwardRetriesConnectionResetOverHTTP2` 使用了 `x/net/http2` 已废弃类型（5 条 `SA1019`）与 2 条 `errcheck`；改写为标准库 Go 1.27 `httptest.NewUnstartedServer` + `EnableHTTP2 = true` + `StartTLS()` 真实回环 TCP TLS HTTP/2 测试后，`-race` 与 `golangci-lint run ./...` 均达成 **0 告警**。
6. **首轮 `-race` 范围调整（[race-embed-1c1g.json](race-embed-1c1g.json) → [race-final-summary.json](race-final-summary.json)）**：首轮广谱 `-race` 在未触碰的既有测试 `internal/handler/admin.TestGrokImportProbeFailureLogDoesNotIncludeErrorMessage` 触发该测试自有未加锁 `bytes.Buffer` 日志竞态，以及 `internal/repository` 全量 SQLite 230 迁移用例超过默认 600s；收窄至全部 8 个受影响包的本轮改动与 SQLite/dedup/配额/miniredis 控制后全部 0 失败退出 0。

## 3. 最终验收结果汇总

| 验收项 | 实际结果 | 原始证据 |
|---|---|---|
| **后端全量 55 包 unit** | **55/55 包通过，10,982 顶层 / 22,989 含子例通过，16 既有跳过，0 失败**（305.8s，清代理 `NO_PROXY='*'`） | [backend-full-unit.json](backend-full-unit.json) · [backend-full-unit.jsonl.gz](backend-full-unit.jsonl.gz) |
| **后端 8 包定向 `-race`** | **1,323 顶层 / 2,411 含子例通过，0 失败，0 数据竞态**（含全部新簇及 SQLite `UsageBillingDedup`/`FixedWindow`/`QuotaWindow`/独立成本控制） | [race-final-summary.json](race-final-summary.json) |
| **后端静态检查 `golangci-lint`** | **0 issues**（exit 0） | [golangci-lint-final.log](golangci-lint-final.log) |
| **1C1G 单二进制 `embed` 构建** | `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -tags embed` 成功（121,946,272 B），`-version` 输出 `Sub2API 1.1.29` | [race-embed-1c1g.json](race-embed-1c1g.json) |
| **S03 1C1G 桥接内存上限** | 按 1C1G 约束从上游 64MiB/512MiB 调优为 **32 MiB/连接、128 MiB/进程**，`GOMAXPROCS=1` 并发预算与 1013 溢出复验通过 | [s03-1c1g-fixture.log](s03-1c1g-fixture.log) · [race-embed-1c1g.json](race-embed-1c1g.json) |
| **S09 `golang.org/x/image` CVE 升级** | `go list -m all` MVS **仅变更 `golang.org/x/image v0.41.0 → v0.45.0`**，`go mod verify` 通过，`golang.org/x/image/draw` 与头像测试通过 | [deps-and-lint.json](deps-and-lint.json) |
| **前端全量门禁** | `typecheck` / `lint:check` / `build` 均 0 错；全量 Vitest **302 文件 2,360 通过 / 2 既有跳过**；critical **14 文件 179 通过 / 2 既有跳过** | [frontend-checks.json](frontend-checks.json) |
| **真实 Chrome 双端验收** | 针对实际 `backend/internal/web/dist` 构建产物在桌面（1440×900）与移动（390×700）Chrome 完整验证 F10（`config.toml`）、F11（Antigravity RT 导入保留 `mixed_scheduling`）、F12（真实下载解析 `.xlsx` 校验 6 项数值费用含图片费用）与 S08（KeysView `—` 降级恢复 + UsageView `statsUnavailable`），**0 `pageerror`** | [browser-acceptance.json](browser-acceptance.json) · [browser-acceptance.mjs](browser-acceptance.mjs) |
| **OpenSpec 严格校验与范围保护** | 两批新提案通过 `openspec validate --strict`（tier1 41/41、tier2 32/32）；冻结评估来源、21 份旧活动变更/579 完成任务、VERSION `1.1.29`、Go `1.27.4`、SQLite `230`、auth `21`、Ent/Wire 与既有 64MiB/40MiB/8MiB/120s 默认全部保持 | [validation.json](validation.json) |

## 4. 明确边界与未做项

- 本次实施**未引入**任何第三档（#9191/#9190/#9200/#9135/#9195/#9204）、第四档（#9181/#9211/上游 VERSION/赞助商）、支付能力或 tag 后 main 的 PR #9162。
- 本次实施由用户授权做本地提交保存；**未执行** `git push`、打 tag、发布、归档 OpenSpec 或任何业务实例操作。
- S03 32MiB/128MiB 实测为 `GOMAXPROCS=1` 单元测试级并发预算与溢出校验，不冒充完整生产长压容量承诺。

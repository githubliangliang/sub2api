# v0.2.30–v0.2.31 评估证据

这是评估基线与失败探针，**不是实施验收**。起点 `83ff62dff251ee1938bf4cf1ee43a1470cbe4fbf`（`v1.1.32`）/ VERSION `1.1.32` / Go `1.27.5` / SQLite `230` / auth `21`，2026-12-21。产品实现未改。

| 范围 | 结果 | 原始记录 |
|---|---|---|
| 官方 / Git | v0.2.30（`2026-12-17 09:22:25Z`）与 v0.2.31（`2026-12-21 10:41:43Z`）；`v0.2.31^{commit}` 与 `upstream/main` 一致，无 tag 后提交 | [latest API](latest-release.json)、[releases API](releases.json)、[main API](main.json)、[refs 核验](git-checks.json)、[初始基线](baseline.json) |
| 完整来源 | 117 非 merge / 86 候选（82 整 PR + 4 直接提交；v0.2.30 41 个、v0.2.31 45 个） | [提交](commits.tsv)、[候选与补丁 SHA256](candidates.tsv)、[86 候选完整决策](decisions.md)、[冻结补丁](patches/) |
| 文件态 | 638 条 **A0 / C300 / X262 / N76**，私有 index 先反后正 | [文件态](files.tsv)、[计数](candidate-stats.tsv)、[hunks](hunks.tsv) |
| 基座与测试盘点 | 8,489 条词法调用扫描；214 份来源测试文件；本地 76 个 integration 测试中 53 个带 `postgres` tag | [声明](local-base-symbols.txt)、[调用](added-call-inventory.tsv)、[来源测试](source-test-inventory.tsv)、[integration tags](integration-build-tags.json)、[依赖与迁移 diff](dependency-and-migration-diff.txt) |
| 当前 Go 基线 | 6 包构建通过，**784 顶层 / 1,556 含子例通过，0 失败，0 跳过** | [JSONL](baseline-tests.jsonl)、[名称列表](baseline-test-list.log)、[汇总](test-summary.json) |
| 隔离失败探针 | 3 包 12 用例：**9 项预期目标失败 / 3 项对照通过**，不计实施验收 | [最终结果](behaviour-probes.jsonl)、[首轮未收紧 S04 记录](behaviour-probes-initial.jsonl)、[探针源码](probes/)、[overlay](probes-overlay.json) |
| 当前前端基线 | 6 文件 **121 通过 / 2 既有跳过（`SettingsView.spec.ts`），0 失败**；生产审计 `0 high / 0 critical` | [前端日志](baseline-frontend.log)、[生产审计](frontend-audit-prod.json) |
| 历史保护 | v0.2.29 实施文件 **63/63** 哈希一致；27 个旧活动 OpenSpec 变更 / 703 已完成任务 / 0 未完成 | [实现核对](previous-implementation-hash-check.json)、[旧活动任务](older-active-changes.json)、[原始 hashes](protected-initial-hashes.json.gz) |
| 提案严格校验 | 两份提案均通过 `openspec validate --strict`（各 37 项未勾任务，验收槽留空） | [第一档](openspec-tier1.log)、[第二档](openspec-tier2.log) |

## 命令与边界

库存采集：`python3 docs/upstream-sync/evidence-0.2.31/collect-intake.py`（仅在评估起点运行一次，实施后不得覆盖冻结来源）。

Go 基线与探针（在仓库根目录执行，通过 `-C backend` 与 `NO_PROXY='*'` 隔离本机代理）：

```sh
NO_PROXY='*' go test -C backend -tags=unit ./internal/pkg/apicompat ./internal/pkg/antigravity ./internal/pkg/websearch ./internal/service ./internal/handler ./internal/repository -list 'Test(CleanSchema|AnthropicToolsToChat|ConvertAnthropicToResponses|ConvertResponsesToAnthropic|ChatCompletionsToResponses|CodexVersion|OpenAISSE|OpenAIInputTokens|GrokMedia|GrokResponses|Failover|BalanceNotify|ContentModeration|GeminiBilling|Antigravity|ImageTask|SubscriptionProgress|AccountMapping|IdentityService|OpenAIGateway|AccountTestService)'
NO_PROXY='*' go test -C backend -tags=unit -json ./internal/pkg/apicompat ./internal/pkg/antigravity ./internal/pkg/websearch ./internal/service ./internal/handler ./internal/repository -run 'Test(CleanSchema|AnthropicToolsToChat|ConvertAnthropicToResponses|ConvertResponsesToAnthropic|ChatCompletionsToResponses|CodexVersion|OpenAISSE|OpenAIInputTokens|GrokMedia|GrokResponses|Failover|BalanceNotify|ContentModeration|GeminiBilling|Antigravity|ImageTask|SubscriptionProgress|AccountMapping|IdentityService|OpenAIGateway|AccountTestService|Manager)' -count=1
NO_PROXY='*' go test -C backend -tags=unit -overlay=../docs/upstream-sync/evidence-0.2.31/probes-overlay.json -json ./internal/pkg/apicompat ./internal/service ./internal/repository -run TestIntake031 -count=1
```

前端基线与 OpenSpec 校验：

```sh
pnpm --dir frontend --config.verify-deps-before-run=false exec vitest run src/components/admin/usage/__tests__/UsageTable.spec.ts src/components/admin/usage/__tests__/UsageCleanupDialog.spec.ts src/views/__tests__/KeyUsageView.spec.ts src/views/admin/__tests__/SettingsView.spec.ts src/api/__tests__/client.spec.ts src/utils/__tests__/ccswitchImport.spec.ts
pnpm --dir frontend --config.verify-deps-before-run=false dlx @fission-ai/openspec@2.3.0 validate port-upstream-0.2.31-tier1 --strict
pnpm --dir frontend --config.verify-deps-before-run=false dlx @fission-ai/openspec@2.3.0 validate port-upstream-0.2.31-tier2 --strict
```

最终保护范围、未改动产品文件与相对链接核验见 [review-checks.json](review-checks.json) 与 [evidence-files.sha256.json](evidence-files.sha256.json)。本次未执行 commit/push/tag/release/archive/部署或业务实例操作。

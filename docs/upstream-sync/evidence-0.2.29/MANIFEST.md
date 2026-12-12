# v0.2.29 评估证据

这是评估基线与失败探针，不是实施验收。起点 `e9c3fd9e8f615c4cf3859eaef9378524619fb839` / VERSION1.1.31，2026-12-12。产品实现未改。

| 范围 | 结果 | 原始记录 |
|---|---|---|
| 官方/Git | v0.2.29 发布 09:39:35Z；tag commit 与 main 一致 | [API](latest-release.json)、[refs](git-checks.json)、[初始基线](baseline.json) |
| 完整来源 | 17 非 merge / 5 整 PR +3 direct | [提交](commits.tsv)、[候选和补丁 SHA256](candidates.tsv)、[完整决策](decisions.md)、[冻结 patch](patches/) |
| 文件态 | 97 条 A1/C30/X58/N8，先反后正 | [文件态](files.tsv)、[计数](candidate-stats.tsv)、[hunks](hunks.tsv) |
| 基座 | 657 个词法调用扫描；24 个来源测试文件 | [声明](local-base-symbols.txt)、[调用](added-call-inventory.tsv)、[来源测试](source-test-inventory.tsv)、[integration tags](integration-build-tags.json) |
| 当前 Go 基线 | 4 包构建，16 顶层 /209 含子例通过；apicompat 正则未命中测试 | [JSONL](baseline-tests.jsonl)、[名称列表](baseline-test-list.log)、[汇总](test-summary.json) |
| 失败探针 | 7 项目标失败 /1 项控制通过，不计验收 | [最终](behaviour-probes.jsonl)、[test-only 源码](probes/intake029_test.go)、[overlay](probes-overlay.json) |
| 初始探针编译失败 | 引用了不存在的 helper/method；改用当前 API 后完整重跑 | [原文](behaviour-probes-initial-build.jsonl) |
| 当前前端基线 | 2 文件44项通过；没有实施/浏览器验收 | [最终](baseline-frontend-final.log)、[pnpm 初始无 TTY 失败](baseline-frontend.log) |
| 官方型号证据 | 模型页、Codex descriptor 和漏洞 JSON 已冻结；Astra metadata 与 source 完全相等 | [来源 URL/HTTP 状态](external-sources.json)、[模型](official-model.md)、[Codex](official-codex-models.json)、[逐字段比较](codex-metadata-comparison.json)、[漏洞](GO-2026-7052.json) |
| 依赖可行性 | 临时 modfile go get 成功；初次 list 工具链不匹配；显式 Go1.27.5 后 mod download/list 成功 | [首轮](dependency-feasibility.json)、[复验](dependency-feasibility-final.json)、[必要闭包差异](dependency-feasibility.diff)、[候选 modfile](candidate-go.mod) |
| 历史保护 | 145/145 实施哈希一致、25旧活动变更681完成任务 | [实现核对](previous-implementation-hash-check.json)、[任务](older-active-changes.json)、[原始 hashes](protected-initial-hashes.json.gz) |
| 提案严格校验 | 两份通过 | [第一档](openspec-tier1.log)、[第二档](openspec-tier2.log) |

## 命令与边界

库存采集 `rtk proxy python3 docs/upstream-sync/evidence-0.2.29/collect-intake.py`。collector 仅在评估起点运行一次，不能在实施后重跑覆盖冻结来源。初次 API main JSON 结构不兼容在任何文件态检查前失败，改为 object.sha 后重跑；不影响最终来源统计。

Go 基线在 backend 执行：

```sh
rtk proxy go test -tags=unit -json ./internal/service ./internal/pkg/openai ./internal/pkg/apicompat ./internal/handler -run 'Test(GPT62|NormalizeOpenAIReasoningEffortForMaxCapableModels|DefaultModels|GPT61SolIdentityAndEffort|GatewayCompatibilityHandlersReasoningEffortPolicy|OpenAIReasoningEffortPolicyForCompositeTarget)' -count=1
rtk proxy go test -tags=unit ./internal/service ./internal/pkg/openai ./internal/pkg/apicompat ./internal/handler -list 'Test(GPT62|NormalizeOpenAIReasoningEffortForMaxCapableModels|DefaultModels|GPT61SolIdentityAndEffort|GatewayCompatibilityHandlersReasoningEffortPolicy|OpenAIReasoningEffortPolicyForCompositeTarget)'
rtk proxy go test -tags=unit -overlay=../docs/upstream-sync/evidence-0.2.29/probes-overlay.json -json ./internal/service -run TestIntake029 -count=1
```

探针分别检查目录、非法 effort、采样清理、公开 persistent 上限、configuration_update、未知 max、前缀 alias 冷却。对照含普通映射冷却和其他模型隔离。没有把现有函数的缺失误判为运行失败。overlay 的绝对路径对应本工作区，搬迁后须重建路径，不改变冻结探针源。

前端在 frontend 执行 `rtk proxy pnpm --config.verify-deps-before-run=false exec vitest run src/composables/__tests__/useModelWhitelist.spec.ts src/components/keys/__tests__/UseKeyModal.spec.ts`，使用现有安装，未修改依赖/锁文件。OpenSpec 用 `rtk proxy pnpm --config.verify-deps-before-run=false dlx @fission-ai/openspec@2.3.0 validate <change-id> --strict`。

临时 modfile 仅请求 go@1.27.5 和 x/net@v0.64.0，Go1.27.5 后续命令显式用 GOTOOLCHAIN。MVS 带动8个 x/* 模块，与上游升级范围一致；未做新工具链完整编译/生成/竞态，不声称安全维护实施通过。

最终范围与链接复核见 [review-checks.json](review-checks.json)。未 commit/push/tag/release/archive/部署或操作业务实例。

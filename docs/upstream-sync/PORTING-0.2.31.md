# 上游 v0.2.30–v0.2.31 合并评审

**后续实施状态（2026-12-22）：** 第一档（F01–F17，37/37）与第二档（S01–S17，37/37）全部 34 簇 / 55 PR 来源（202 文件）已由 5 个隔离 worktree Agent 并行实现、零冲突 3-way 合并并通过全量独立验收，详见[组合实施记录](implementation-0.2.31/README.md)。变动保留在工作区，尚未提交/推送/发布；VERSION `1.1.32`、Go `1.27.5`、SQLite `230` / auth `21` 与冻结证据均保持不变。下文保留评审时的冻结基线和未实施状态。

**当前状态（2026-12-21）：** 本次仅完成上游 `v0.2.29 → v0.2.31`（含 `v0.2.30`）双版本评审、冻结证据采集与未实施 OpenSpec 提案；**尚未实施任何产品改动**，未修改 `VERSION`、数据库迁移、Ent/Wire 生成代码或依赖锁文件，未提交/推送/发布/归档或操作业务实例。

## 1. 版本、范围与结论

默认优先级仍以 **Claude Code、Codex 与 Grok 既有路径缺陷** 以及共享网关安全/数据完整性/SQLite 正确性为先；个人自用范围严格排除支付功能（含支付页修复），大型新能力与纯性能优化保持第三档按需。

| 项目 | 冻结值 |
|---|---|
| 本地 HEAD | `83ff62dff251ee1938bf4cf1ee43a1470cbe4fbf`（tag `v1.1.32`），起始工作区干净 |
| Fork 基线 | VERSION `1.1.32` / Go `1.27.5` / SQLite 最大迁移 `230` / auth snapshot `21` |
| 上游起点 | `v0.2.29`（tag `741b54158` → commit `b0d97176144fddc6e860a011bb43e10397650165`） |
| 上游中间版 | `v0.2.30`（tag `6d6e2ec9b` → commit `bbdd6de93857a7c3c1a678488f9a963ba4406896`，发布 `2026-12-17 09:22:25Z`） |
| 上游终点 | `v0.2.31`（tag `c9181a2d3` → commit `eb78a3370021d777dba47b3c5774e8165c49eea3`，发布 `2026-12-21 10:41:43Z`） |
| `upstream/main` | 复核时等于 `v0.2.31^{commit}`（`eb78a3370021d777dba47b3c5774e8165c49eea3`），无 tag 后新增提交 |
| 完整窗口 | 117 个非 merge 提交 / 86 候选（82 个整 PR + 4 个直接提交；v0.2.30 41 个、v0.2.31 45 个）/ 净 477 文件 `+49965/-2942` |
| 文件态检查 | 638 条候选文件态：**A0 / C300 / X262 / N76**（全部经私有 index 先反后正） |
| 四档分布 | 第一档 **17 簇**（25 PR + #9562 的 1 行 SQLite 缺陷切片）；第二档 **17 簇**（29 PR）；第三档 **15 PR**（含 #9562 主体）；第四档 **17 候选**（13 PR + 4 直接提交） |
| 依赖与迁移 | 上游无 Go/前端依赖变动；仅 #9590（第三档）新增 `ent/schema/group.go` 与 `253_group_image_price_8k.sql` |
| 既有保护 | v0.2.29 实施文件 **63/63** 哈希匹配；27 个旧活动 OpenSpec 变更 / 703 项已完成任务 / 0 未完成 |

参考：[v0.2.30 Release](https://github.com/Wei-Shaw/sub2api/releases/tag/v0.2.30)、[v0.2.31 Release](https://github.com/Wei-Shaw/sub2api/releases/tag/v0.2.31)、[86 候选完整决策](evidence-0.2.31/decisions.md)、[冻结证据索引](evidence-0.2.31/MANIFEST.md)。

## 2. 方法与适用范围

- **三方冻结与整 PR 采集：** 通过 Git SSH 远端 `upstream` 拉取并执行 `ls-remote`，与 GitHub Releases API（`releases.json`、`latest-release.json`、`main.json`）三方交叉验证。按第一父历史将 117 个非 merge 提交无遗漏切分为 82 个整 PR 差异与 4 个直接提交（`candidates.tsv` + `patches/`）。因 fork 无公共祖先，不执行 `git merge upstream/main`。
- **先反后正四态扫描：** 从冻结 `HEAD` 构建私有临时 `GIT_INDEX_FILE`，对 638 条文件级补丁先 `git apply --cached --check --reverse`、再正向检查，产出 `files.tsv`（A0/C300/X262/N76）、`candidate-stats.tsv`、`hunks.tsv`、`local-base-symbols.txt`、`added-call-inventory.tsv`（8,489 条词法调用扫描）与 `source-test-inventory.tsv`（214 份来源测试文件）。
- **逐 PR 源码与消费者核实：** 不以 `CONFLICT`/`NOBASE` 或 PR 标题直接下结论。逐一核对本地是否存在对应消费者、函数是否改名或迁移文件（例如 `#9523` 本地位于 `openai_gateway_grok.go`、`#9503` 本地位于 `openai_oauth_web_search_history.go`、`#9419` 本地为 `SelectAccountForAIStudioEndpoints`），以及表面 `CLEAN` 但平台缺失的误判（例如 `#9474` 的 `upstream_models.go` 为 CLEAN 但本地无 Cline 平台）。
- **依赖、迁移与测试标签：** 上游两版均无 `go.mod`/`go.sum`/`package.json`/`pnpm-lock.yaml` 依赖升级（前端当前生产审计仍为 `0 high / 0 critical / 12 moderate / 2 low`）。`integration-build-tags.json` 盘点本地 76 个 `_integration_test.go`，其中 53 个带 `//go:build integration && postgres` 不适用于 SQLite-only fork，23 个为通用 `//go:build integration`（含 `#9442` 涉及的 `rate_limiter_integration_test.go`）。

## 3. 第一档（建议优先落地，17 簇 / 25 PR + #9562 1 行切片）

所有条目均为**已证实本地存在的真实缺陷**、改动边界清晰且风险低；按 **Codex / Grok / Claude Code → 共享网关 → Gemini/Antigravity → 管理/前端/测试夹具** 排序。

| 簇 | 来源 | 受益路径 | 行为与本地核实要点 |
|---|---|---|---|
| **F01** | `#9469` | Codex | 默认回退版本 `codexCLIVersion = "0.146.0"` 低于 Astra 最低要求 `0.177.0`，且自动同步版本无下限；升级基线至 `0.177.3` 并忽略低于基线的同步值（保留人工覆写）。探针已复现。 |
| **F02** | `#9601` | Codex / OpenAI | `openAISSEJSONDocumentScanner` 转发空 `data:` / `event: keepalive` 心跳帧导致解码异常；解码前过滤空事件。2/2 CLEAN，探针已复现。 |
| **F03** | `#9580` | Codex / OpenAI（1C1G） | `openai_gateway_count_tokens.go` 两处 `io.ReadAll(resp.Body)` 无上限；接入已有 `ReadUpstreamResponseBody` 防 1C1G OOM。 |
| **F04** | `#9477` | OpenAI Platform | 官方 `api.openai.com` API Key 连通性测试仍发送 Codex `instructions` 与探针头；改走标准 Responses 请求。2/2 CLEAN。 |
| **F05** | `#9600` | Grok 视频 | `grok_media.go` 的 `ReleaseGrokVideoBilling` 复用已过期 `ctx` 且入队走普通任务，超时/满队会永久泄漏已认领计费；改用 `context.WithoutCancel(ctx)` 2s 超时 + `submitMandatoryUsageRecordTask`（测试适配 Grok，不含本地缺失的 Seedance）。 |
| **F06** | `#9493`, `#9574`（切片） | Claude Code 兼容 | Anthropic→Chat 与 Anthropic→Responses 仅过滤 `web_search*`，泄露 `code_execution`/`web_fetch`/`advisor`/`tool_search` 服务端工具及失效 `tool_choice`；统一过滤并舍弃本地缺失的 `anthropic_tool_search.go` hunks。探针已复现。 |
| **F07** | `#9336` | Claude Code 兼容 | Responses→Anthropic 将对话中途 `system`/`developer` 提升至顶层 `system` 破坏提示词缓存；改为原位 `<system-reminder>`。2/2 CLEAN，探针已复现。 |
| **F08** | `#9504` | Claude Vertex | Vertex 服务账号请求 `/v1/messages/count_tokens` 误发 Google 令牌至 `api.anthropic.com` 导致 401 永久停号；前置返回 404（本地用 `account.Type == AccountTypeServiceAccount`，舍弃缺失的 `composite_generic_pool_messages_test.go`）。 |
| **F09** | `#9440` | OpenAI 兼容 Messages | `/v1/messages` 流式出字后读错或缺失终态未向客户端发送 SSE `event: error`；补发错误帧并记 Ops（舍弃缺失的 composite 测试）。 |
| **F10** | `#9411` | 协议兼容 | Chat Completions→Responses 丢失流式/非流式 `refusal` 与 `content_filter`，且 reasoning 回退误产出正文；复用已有 `Refusal` 字段并微调变参签名。 |
| **F11** | `#9473` | 共享粘性会话 | 粘性会话触发 failover 后若最终回到原绑定账号，仍被 `ForceCacheBilling` 强制按缓存计费；基于已有 `sessionBoundAccountID` 仅对非原绑定账号生效。 |
| **F12** | `#9468` | 共享计费通知 | 低余额通知在 `float64` 重算余额导致临界扣费漏发或误发；改用已有 `shopspring/decimal` 与 8 位 `QuantizeUsageBillingAmount` 判定跨阈值。 |
| **F13** | `#9581`, `#9562`（仅 1 行） | 1C1G 连接 / SQLite 风控 | WebSearch 缓存淘汰调用 `CloseIdleConnections()`（#9581，2/2 CLEAN）；`content_moderation_repo.go:264` `error` 过滤补 `AND l.action <> 'cyber_policy'` 避免误将既有 `cyber_policy` 归为审查失败（探针已复现；**不含** #9562 其余 57 文件新功能）。 |
| **F14** | `#9439`, `#9435`, `#9583`, `#9586` | Gemini / Antigravity | 直连 Gemini 剥离 `x-anthropic-billing-header`（#9439）；`allOf` `required` 确定性排序（#9435）；OAuth 重试等待响应 `ctx` 取消（#9583）；Antigravity 识别 `g1-plus-tier` 为付费套餐（#9586）。 |
| **F15** | `#9554`, `#9602` | 异步生图 / 订阅 | 异步生图 Redis Lua CAS 终态幂等与防重复上传（#9554，6/6 CLEAN）；订阅进度基于归一化过期窗口计算并消除 N+1 查询（#9602，5/5 CLEAN，需核对 TS 类型调用方）。 |
| **F16** | `#9556`, `#9513`, `#9491`, `#9430` | 管理后台 / 前端 | 旧设置页不提交未改安全开关并修省略 `totp_enabled` 的审计（#9556）；渠道/透传规则/TLS 配置允许清空描述（#9513）；Key 用量页卸载停止环形动画（#9491）；iOS PWA `manifest.webmanifest`（#9430）。 |
| **F17** | `#9442` | 集成测试夹具 | `rate_limiter_integration_test.go`（`//go:build integration`，非 PG-only）补 Redis 显式就绪等待；仅将已有 `testcontainers-go v0.40.0` 从 `// indirect` 转为直接依赖，无版本升级。 |

**第一档关键补丁入口与本地基座符号核对：**
- F01: `backend/internal/service/openai_gateway_service.go:64`、`setting_gateway_runtime.go:351`（已有 `CompareVersions` 与全 5 份 Codex descriptor）。
- F02/F03/F04: `openai_sse_json_documents.go:54`、`openai_gateway_count_tokens.go:92,302`（已有 `ReadUpstreamResponseBody`/`ErrUpstreamResponseBodyTooLarge`）、`account_test_service.go:706`（已有 `isOfficialOpenAIModelsBaseURL`）。
- F05: `backend/internal/handler/grok_media.go:720-754`（已有 `submitMandatoryUsageRecordTask` 与 `ReleaseGrokVideoBilling`）。
- F06/F07/F10: `backend/internal/pkg/apicompat/{chatcompletions_anthropic_bridge,anthropic_to_responses,responses_to_anthropic_request,chatcompletions_responses_bridge,responses_stream_event_wire,types}.go`。
- F08/F09/F11/F12: `gateway_count_tokens.go:47`、`openai_gateway_messages.go:1217`、`handler/{failover_loop,gateway_handler,gemini_v1beta_handler}.go`、`service/{balance_notify_service,gateway_usage_billing}.go`。
- F13/F14/F15/F16/F17: `pkg/websearch/manager.go:399`、`repository/content_moderation_repo.go:264`、`pkg/antigravity/{schema_cleaner,client}.go`、`service/{gemini_messages_compat_service,antigravity_gateway_compat,antigravity_oauth_service,gemini_oauth_service,antigravity_quota_fetcher,image_task,subscription_service}.go`、`repository/image_task_store.go`、`handler/subscription_handler.go`、`handler/admin/setting_handler_update.go`、`frontend/src/{views/admin/SettingsView.vue,views/admin/ChannelsView.vue,views/KeyUsageView.vue,components/admin/ErrorPassthroughRulesModal.vue,components/admin/TLSFingerprintProfilesModal.vue,api/subscriptions.ts,types/index.ts}`、`frontend/{index.html,public/manifest.webmanifest}`、`internal/middleware/rate_limiter_integration_test.go`。

## 4. 第二档（真实缺陷/关键加固，需手工适配，17 簇 / 29 PR）

按 **Claude Code → Codex / OpenAI → Grok → 共享调度/安全/SQLite → Gemini/Antigravity → 计费与管理 UI** 排序。带 **【破坏性变更】** 的条目在实施与发布说明中须重点提示。

| 簇 | 来源 | 受益路径 | 行为与手工适配重点 |
|---|---|---|---|
| **S01** | `#9573` | Claude Code OAuth | 禁止持久化与透传 `claude-desktop-3p` 标识并归正 `cc_entrypoint` 为 `cli`（反封号卫生）；需手工适配本地 `claude.DefaultHeaders` map、3 参 `effectiveBillingUserAgent`、2 参 `applyClaudeCodeMimicHeaders` 及 `sjson`（无 `jsonSpanEdit`）。 |
| **S02** | `#9522` | Claude 透传 | Anthropic 透传流式改出字前缓冲，HTTP 200 带内 SSE 错误/空流触发错误策略、首字前切号与 Ops 记错；适配本地 `s.parseSSEUsagePassthrough` 方法签名。 |
| **S03** | `#8527`, `#9596` | Claude API Key | 官方 `api.anthropic.com` API Key 连通性测试改走标准 Messages 探测（#8527），并统一经 `evaluateBetaPolicy` 过滤/拦截 Beta 头（#9596）；适配本地 3 参 auth 与 1 参 `ApplyHeaderOverrides`。 |
| **S04** | `#9465` | Codex GPT-6.2/6.3 | GPT-6.2/6.3 Codex OAuth 将 `input` 中 `system` 原地转 `developer`、缺失 `instructions` 时注入可缓存 `developer` 前缀（保留靠前 `additional_tools` 与 `configuration_update`），不镜像进不缓存的顶层 `instructions`。探针已复现；适配本地 `gjson` 路径。 |
| **S05** | `#9604` | Codex OAuth | 不再预剥离 `max_output_tokens`，并给 Chat/Messages 兼容路径补齐 400 剥离重试；探针已复现；NOBASE `gateway_inflight_reservation.go` 仅为 1 行注释直接舍弃，适配本地 `newOpenAIResponsesRejectedFieldRetryState`。 |
| **S06** | `#9572` | Codex OAuth | 顶层、`input[N]` 与 `input[N].content[M]` 剥离 `prompt_cache_breakpoint` 并接入 400 重试；**本地独立实现，不绑入整份 #9558**。 |
| **S07** | `#9503` | Codex WS | OpenAI WS 帧保留 `additional_tools` / `item_reference` 原生 UUID（防预热首轮 1011 断连），HTTP 与 HTTP 桥接继续压缩；本地代码位于 `openai_oauth_web_search_history.go` 与 `openai_ws_http_bridge.go`。 |
| **S08** | `#9541` | Codex OAuth 缓存 | OpenAI OAuth `/v1/responses` 缺失 `prompt_cache_key` 时按显式会话头派生稳定缓存键；适配本地 `stageCodexFingerprintIDs`。 |
| **S09** | `#9445` | Codex 用量准确度 | 分组推理策略生效后 Responses（含 WS 与 Chat 回退）用量准确反映 `input[].configuration_update` 与序列化后实际转发 effort；适配本地无 `openAIRequestView` 路径。 |
| **S10** | `#9499`, `#9537` | 共享粘性会话 | OpenAI 旧调度 WS 候选拒绝/快照变更不再覆写 HTTP 粘性绑定（#9499）；网关转发未送达失败时回滚试探性粘性绑定、仅成功后续期 TTL（#9537，手工对接本地 `CompleteStickySession`/`BindAdmittedStickySession`）。 |
| **S11** | `#9471`, `#9384` | OpenAI / Codex 错误策略 | **【破坏性变更】** OpenAI 非流式/流式 HTTP 200 确定性客户端错误由 `502` 改为 `400 invalid_request_error` 且不计账号错误率（#9384，12 生产文件签名适配）；其余流内失败事件触发账号自定义 `temp_unschedulable_rules`（#9471）。 |
| **S12** | `#9470` | OpenAI 流式（1C1G） | Chat Completions 原始透传与 CC 回退流式接入 `stream_data_interval_timeout`，防挂死占槽；扩展本地 `scanCCStream` 传入 `account`/`upstreamModel`。 |
| **S13** | `#9523` | Grok Responses | Grok Responses `reasoning` 补 `summary: []`，重试去 `encrypted_content` 后丢弃空推理壳；探针已复现；手工合入本地 `openai_gateway_grok.go`（上游已拆独立文件）。 |
| **S14** | `#9553`, `#9371` | 共享并发 / Anthropic Codex | 分片锁修复共享 `*Account` 上 `GetModelMapping`/`GetHeaderOverrides` 懒加载真实数据竞态（#9553，无 `PrepareSharedSnapshot`）；Anthropic 分组 Codex 目录对 Claude（含 Bedrock 跨区 ID）声明图片输入（#9371，舍弃缺失的 `ImageInputModelsExtraKey`）。 |
| **S15** | `#9557` | OpenAI 额度 / SQLite | 额度刷新遇已吊销 OAuth 令牌标记账号异常停调、前端 `client.ts` 不再因 401 误刷管理员 JWT、状态徽标不再被冷却遮挡。**SQLite 强制适配：** 不可照搬上游 PG `::jsonb`/`IS NOT DISTINCT FROM`，须复用本地 `account_repo.go:1510` 的 `json(a.credentials) = json($7)` 与 `IS` 语法，舍弃 `adminaccess.RestrictedFromContext`。 |
| **S16** | `#9419`, `#9420`, `#9437`, `#9594` | Gemini / Antigravity | 模型发现跳过带 `model_mapping` 账号（#9419，适配 `SelectAccountForAIStudioEndpoints`）；Gemini 思考后缀识别与审计误判修复（#9420）；AI Studio 亚秒级 429 重试提示并修复本地 `0s` 遮蔽（#9437）；流式累计帧 usage、snake_case `usage_metadata` 与生图缺 token 提示（#9594，本地 `ForwardResult` 无 `ImageEndpoint`）。 |
| **S17** | `#9597`, `#9322`, `#9406`, `#9432`, `#9598`, `#9595` | 计费 / 管理 UI | **【破坏性变更】** 独立生图倍率按 token 计费时仅作用于图片 token（#9597）；**【破坏性变更】** 补齐 `glm-5.4`（$1.40/$4.40/$0.26）与 `glm-5.3-flashx`（$0.37/$1.25/$0.075）兜底价（#9322，对应 v0.2.28 F12 已有 `glm-5.4` 映射）；用量清理筛选收窄与预览（#9406+#9432，适配本地 `UsageFilters.vue`）；简易模式侧边栏渠道可见性（#9598，**仅开放本地已有的 `/available-channels` 与 `/admin/channels/monitor`，绝不引入本地路由不存在的 `/monitor` 死链，保留 `/dashboard` 与 `/admin/menu`**）；重启健康检查改用网关基址并卸载清理（#9595，不依赖 #9589 `boot_id`）。 |

完整候选文件入口与行级 hunk 见 [files.tsv](evidence-0.2.31/files.tsv) 与 [hunks.tsv](evidence-0.2.31/hunks.tsv)。

## 5. 按需项（第三档）与历史待办重述

### 5.1 本轮第三档（15 PR，须用户明确选定，不自动启动）

| 候选 | 能力说明 | 定级与风险依据 |
|---|---|---|
| `#9496`, `#9516`, `#9529`, `#9564` | OpenAI `/v1/files` 内存 MP4 暂存与 `video_read` 抽帧桥接 / UI / API Key 中继 / 动态预检 | 4 PR 合计 ~17,000 行；内存 MP4 暂存与抽帧对 **1C1G 内存极敏感**；已逐行确认 `#9516` 的 `scheduler_cache.go` 改动 100% 为 `video_read` 专属（含 PG `jsonb` SQL），无独立通用修复。 |
| `#9589` | 进程级零依赖蓝绿热升级与无损重载（Supervisor + Worker FD 继承） | 53 文件 ~7,000 行；Unix 默认模式破坏性变更，需单独评估 1C1G 双进程内存峰值、SQLite WAL 切换与本 fork `deploy/sub2api-sqlite.service` 兼容。 |
| `#9590` | Gemini Nano Banana 3、`/v1beta/interactions` API 与 8K 图片定价 | 63 文件 ~3,300 行；新增模型/API，且需改动 `backend/ent/schema/group.go`、重新生成 `ent/` 并新增 SQLite 迁移（上游 `253_group_image_price_8k.sql`）。 |
| `#9562`（主体） | 上游安全风控审计（OpenAI safety + Claude/Bedrock Safeguard 同口径治理） | 58 文件 ~3,700 行且含 PG SQL 需重写；仅将其中的 1 行已有 `cyber_policy` 过滤缺陷切片入 F13，其余按需。 |
| `#9385` | Anthropic 非流式客户端断连后台等待计费（`non_stream_client_disconnect_timeout`） | 上游默认 `1800` 秒持续占并发槽与连接/缓冲，在 1C1G 个人小并发池风险高；商业中转计费防漏需求强，个人若选用应默认 `0` 或短上限（如 `60–120s`）。 |
| `#9561` | `/v1/models` 遵守渠道定价限制与分组白名单 | 本地缺 `openai_models_list.go`、`Group.ModelAllowlist` 与 `CompositeAccountClaimStrength` 体系；仅在启用 `Channel.RestrictModels` 时有收益。 |
| `#9543` | Web 搜索模拟新增 SearchApi 提供商 | 可选新搜索源；补丁假设存在本地未合的 `exa`，需剔除。 |
| `#9547` | 新增 `image_task_result_ttl_seconds` 配置项 | 默认 24h 与当前硬编码一致，改动需重新生成 `wire_gen.go`。 |
| `#9462` | Anthropic API Key Chat Completions 按会话头派生 `metadata.user_id` | 可选优化增强，改动轻量（~30 行）。 |
| `#9476` | 组合分组 API Key 导入 CC Switch 选择客户端 | 延续 v0.2.28 §5 对 CC Switch 导入增强的按需定级（且本地未合 v0.2.28 的 Codex 传输方式选择器）。 |
| `#9558`, `#9555` | 网关热路径 JSON 区间改写（#9558）与 OpenAI WS 大请求减拷贝（#9555） | 纯性能优化，无正确性缺陷；`#9558` 涉及 18 个核心请求改写文件（9 冲突/2 NOBASE）回归面大；`#9555` 较窄但均应在 1C1G 下实测基准后再决定。 |

### 5.2 早期轮次未合/未决待办重述（逐项复核）

本轮核对后未发现新的消费者依据能静默升级历史按需项；仅 `#9322` 因 v0.2.28 F12 已在本地引入 `glm-5.4` 推理映射而确认为第二档缺陷修复。其余历史待办维持原判断：

| 历史范围 | 仍未选的能力与保留理由 |
|---|---|
| v0.2.29 | `#7924` 分窗口自动用卡（无本地自动消费 worker/config/状态机，故本轮 `#9605` 属第四档不适用）；`#9367` 自定义中转忽略 default 降级（默认关闭计费策略）。GPT-6.3 Astra 与 P1 全部 22 任务已落地。 |
| v0.2.28 | Simple 组隔离、请求压缩、CC-Switch 导入增强（含本轮 `#9476`）、MiniMax M4、复合池周边、Gemini Responses/Grounding、大 WS 减拷贝（需 1C1G 实测）仍取决于使用方式。两档 27 簇已落地。 |
| v0.2.27 | `#9191` 审查账户豁免/同步快速路径（改变拦截时机且需 SQLite 适配）、`#9190` 自建路由 `X-Session-ID`、`#9200` 隐藏自动模型开关、`#9135` 创建弹窗便利、`#9195` 多实例 Redis MGET、`#9204` Compose 选项仍按需。 |
| v0.2.26 | `#9099` 渠道实际响应模型、`#9094` 人工图片、`#9093` raw reasoning、`#8355` K3.1 Pro、`#9076` 摘要、`#9064` 错误趋势（需 SQLite）、`#8245` 本地统计、代理出口 IP/用户名列等仍按需；原生智谱/CommandCode/MCP 授权页缺平台不导入。 |
| v0.2.25 及更早 | 身份变量 `#9052`、名称备注同步 `#9008`、compaction 5m 缓存 TTL（故本轮 `#9485` 属第四档不适用）、Exa、来源块、完整 ToolSearch（故本轮 `#9574` 舍弃 `anthropic_tool_search.go`）、费用估算、Grok 3→5 图、Pro 放行、强制/渠道 Ultrafast、Fable/Mythos/Gemini4/Qwen 目录、30m/12h 独立统计桶（需 schema）、批量结算/PG rollup、MCP、受限 admin Key（故本轮 `#9557` 舍弃 `adminaccess.RestrictedFromContext`）、原生 Kimi/OpenCode/CommandCode/插件/跨节点租约均按需或架构不需。 |

## 6. 第四档（不适用/支付排除）与既有保护

- **支付边界排除（1 PR）：** `#9429`（`/payment/result` 浏览器标签标题）属纯支付 UI 且本地路由已移除；经逐 PR 核查，其余 81 个 PR 均未新增支付功能。
- **缺失平台/基座，本地不适用（12 PR）：**
  - `#9466`（无 `UsageLog.NativeCompactionV2` schema/列及 `cyberTurnBodies`）
  - `#9139`（已实测 `OpenAICompactModel` 在本地零生产消费者，且无 `openai_compact_fallback.go` / DeepSeek / Kimi）
  - `#9485`（本地未移植 compaction 5m 缓存 TTL 基座）
  - `#9448`（本地无 `openai_models_list.go` / `FetchPinnedOpenAIModelsList`）
  - `#9605`（本地未移植 `#7924` 自动重置卡，`QueryQuota` 原本即只读）
  - `#9472`、`#9475`、`#9331`（本地无 `ratelimit_cn_providers.go`、`cn_provider_quota_service.go` 及原生智谱/Kimi 平台）
  - `#9474`（虽 `upstream_models.go` 为 CLEAN，但 `cline.go` / `PlatformCline` 完全缺失）
  - `#9539`（本地无 `PlatformDeepseek` 及百炼 DeepSeek 管线）
  - `#9575`（本地仅有 `OllamaCloudUsageService`，无 `PlatformTypeSafe` / `PlatformOllamaCloud` / `pkg/typesafe`）
  - `#9593`（3 个测试文件及对应子系统全部本地缺失 NOBASE）
- **上游版本与赞助商提交（4 直接提交）：** `bbdd6de93`（v0.2.30 VERSION）、`eb78a3370`（v0.2.31 VERSION）、`4728c4f8a`、`e1f344e18`（sponsors），保留本 fork 独立 `1.1.x` 与 README。
- **保护核验：** 全量文件态 `A0`（无已合或反向假阳性）。v0.2.29 实施文件 **63/63** 哈希匹配；27 个旧活动 OpenSpec 变更（703 已完成任务 / 0 未完成）、历史证据、`VERSION 1.1.32`、Go `1.27.5`、SQLite `230` / auth `21`、Ent/Wire、依赖锁文件与 64MiB/40MiB/8MiB/120s/32MiB/128MiB 资源默认全部保持未改。

## 7. 建议落地顺序

1. **先落第一档（F01–F17）：** 优先合入 Codex/Grok/Claude 协议与防 OOM 修复（F01–F10），再落共享粘性/计费/连接/SQLite 过滤（F11–F13），最后收尾 Gemini/生图/订阅/前端/测试夹具（F14–F17）。
2. **再落第二档（S01–S17）：**
   - 第一波（高收益 Claude/Codex/Grok）：S01（`claude-desktop-3p`）→ S02（Anthropic 透传 SSE 切号）→ S03（Anthropic 探测+BetaPolicy）→ S04/S05/S06/S07/S08/S09（Codex OAuth/WS 协议与缓存/effort 一致性）→ S13（Grok reasoning）。
   - 第二波（共享调度/错误语义/竞态/SQLite）：S10（粘性回滚，注意与 S02/S11 交互）→ S11（流内临时不可调度 + **502→400 破坏性变更**）→ S12（Chat 流式空闲超时）→ S14（账号缓存竞态 + Codex 图片能力）→ S15（OpenAI 吊销令牌 SQLite 适配 + 前端 401）。
   - 第三波（Gemini/计费/UI）：S16（Gemini 发现/思考后缀/亚秒重试/累计 usage）→ S17（独立生图倍率 + `glm-5.4` 兜底价 + 用量清理/简易模式侧边栏/重启轮询）。
3. **联合验收要求：** 每簇先补回归测试再手工移植；合入后须独立运行全量 Go unit、串行 integration、定向 `-race`（重点 S14/S10/S15/F15）、真实本地 HTTP/SSE/WS/SQLite/miniredis（含去重、固定配额、独立成本、吊销 SQLite CAS）、`golangci-lint`、`CGO_ENABLED=0 -tags embed` 构建、前端全量 vitest/typecheck/lint/build 及桌面/移动真实浏览器核验。

## 8. 评估自测与限制

- **后端 6 包定向基线（`NO_PROXY='*'`，Go 1.27.5）：** `apicompat`、`antigravity`、`websearch`、`service`、`handler`、`repository` 全部构建并通过，**784 顶层 / 1,556 含子例通过，0 失败，0 跳过**；测试名已用 `go test -list` 确认存在（[名称列表](evidence-0.2.31/baseline-test-list.log)、[原始 JSONL](evidence-0.2.31/baseline-tests.jsonl)）。
- **前端 6 文件定向基线：** `UsageTable.spec.ts`、`UsageCleanupDialog.spec.ts`、`KeyUsageView.spec.ts`、`SettingsView.spec.ts`、`client.spec.ts`、`ccswitchImport.spec.ts` 全部通过，**121 通过 / 2 既有跳过（`SettingsView.spec.ts`），0 失败**（[日志](evidence-0.2.31/baseline-frontend.log)）。前端生产审计快照确认 **0 high / 0 critical**（12 moderate / 2 low，[audit](evidence-0.2.31/frontend-audit-prod.json)）。
- **隔离 Go `-overlay` 行为探针（不改任何产品文件）：** 覆盖 `apicompat`、`service`、`repository` 三包共 12 项用例，**9 项预期目标失败**（复现 F01/F02/F06×2/F07/F13/S04/S05/S13 真实缺陷）、**3 项负对照通过**（[最终日志](evidence-0.2.31/behaviour-probes.jsonl)、[探针源码](evidence-0.2.31/probes/)）。首轮探针中 `S04` 仅校验 `input` 存在 `developer` 未校验顶层 `instructions` 为空而误通过，修正断言后完整重跑，首轮记录原样保留于 [behaviour-probes-initial.jsonl](evidence-0.2.31/behaviour-probes-initial.jsonl)。
- **局限：** 以上均为评估期基线与缺陷复现，**不构成任何实施验收**。尚未执行产品代码修改、全量 55 包 unit/integration、`-race` 或真实浏览器端到端验收；53 个 `postgres` integration 测试不计入本地可用测试。

两份未实施提案：[第一档 F01–F17](../../openspec/changes/port-upstream-0.2.31-tier1/README.md) 与 [第二档 S01–S17](../../openspec/changes/port-upstream-0.2.31-tier2/README.md) 全部任务未勾选、实施验收槽为空，已通过 `openspec validate --strict`。

## 9. 本轮通用教训

- **探针断言必须命中真正的故障不变量：** `extractSystemMessagesFromInput` 已将 `system` 改写为 `developer`，真正的缺陷在于它同时将正文镜像进了不缓存的顶层 `instructions`；只检查 `developer` 存在会产生假通过。
- **单文件 `CLEAN` 不代表目标平台存在：** `#9474` 对 `upstream_models.go` 给出 CLEAN，但 `cline.go` 与 `PlatformCline` 本地缺失；相反 `#9523`/`#9503`/`#9419` 出现 `NOBASE`/`CONFLICT`，实为文件拆分或函数改名，缺陷在本地真实存在。
- **大型新能力 PR 里可能藏有 1 行既有缺陷：** `#9562`（58 文件）整体属第三档，但其中 `content_moderation_repo.go:264` 修复的是本地已有 `cyber_policy` 记录被 `error` 过滤误归类的问题，应切片进第一档而不整包升级。
- **路由表必须与侧边栏补丁交叉核对：** `#9598` 在上游简易模式加入 `/monitor`，但本 fork 路由表只有 `/available-channels` 与 `/admin/channels/monitor`；直接移植会在简易模式制造死链。
- **PG 语法与商业默认不可直搬入 SQLite 1C1G fork：** `#9557` 的 `::jsonb` / `IS NOT DISTINCT FROM` 必须改用本地 SQLite `json()` / `IS`；`#9385` 的 `1800s` 非流式断连占槽默认与 `#9496`/`#9589` 的内存模型均须按 1C1G 重新定界。

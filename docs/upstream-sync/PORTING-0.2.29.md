# 上游 v0.2.29 合并评审

**后续实施状态（2026-12-12）：** 用户已选择并完成本报告全部P0/P1，F01与S01–S03共22任务已验收。详见[实施记录](implementation-0.2.29/README.md)。Go升级为1.27.5，VERSION仍1.1.31，实现随本次用户授权的本地提交保存，未推送/发布；下文保留评审时的冻结基线和未实施状态。

## 1. 版本、范围与结论

**GPT-6.3 Astra 必须 P0，已按用户明确要求纳入建议移植范围。** 本次是评审与提案，尚未实施。P0/P1 是落地优先级；第一档/第二档是仓库规定的工作性质，因此需全链路手工适配的 Astra 属第二档 S01，仍先于所有 P1 落地。

| 项目 | 冻结值 |
|---|---|
| 本地 HEAD | `e9c3fd9e8f615c4cf3859eaef9378524619fb839`，起始工作区干净 |
| Fork | VERSION 1.1.31 / Go 1.27.4 / SQLite 230 / auth 21 |
| 上游起点 | v0.2.28 `aa5d53fe81509314f371d53e3b3aa6495ac88b00` |
| 上游终点 | v0.2.29 `b0d97176144fddc6e860a011bb43e10397650165` |
| 官方发布时间 | 2026-12-12 09:39:35 UTC（上海 17:39:35） |
| main | 复核时等于 tag，无 tag 后产品增量 |
| 完整窗口 | 17 个非 merge 提交 / 5 个整 PR + 3 个直接提交 / 净 88 文件 |
| 决策 | 3 个选定 PR、4 簇：第一档 F01；第二档 S01–S03。另 2 PR 第三档、3 直接提交第四档 |
| 文件检查 | 97 条候选文件态：A1/C30/X58/N8，全部先反后正 |
| 既有保护 | v0.2.28 的 145/145 实施文件哈希匹配；25 个旧活动变更 / 681 已完成任务 / 0 未完成 |

[官方 Release](https://github.com/Wei-Shaw/sub2api/releases/tag/v0.2.29)、[完整候选决策](evidence-0.2.29/decisions.md)、[冻结证据](evidence-0.2.29/MANIFEST.md)。

## 2. 方法与适用范围

通过 HTTPS 获取上游 tag/main，官方 Release API、Git annotated tag object/peeled commit 与 main 三方交叉核验。无公共祖先的 fork 不直接 merge upstream/main。每个 PR 冻结第一父完整差异，17 个非 merge 提交被 8 个候选严格覆盖，避免漏掉 Astra 的后续修正。私有 index 从冻结 HEAD 创建，未对真实 index/worktree 应用产品补丁。

逐文件先反向再正向 `git apply --cached --check`。A 态唯一来源是删除本地不存在的 modelflare logo，为反向检查假阳性，不代表产品已合。[文件态](evidence-0.2.29/files.tsv)、[hunk](evidence-0.2.29/hunks.tsv)、[新增调用与本地声明](evidence-0.2.29/added-call-inventory.tsv)、[基座声明](evidence-0.2.29/local-base-symbols.txt)均已保存。657 个调用扫描仅是词法辅助，空本地声明可能是标准库/字段/新函数，不能当编译结论。

本轮上游无 migration/schema/frontend dependency 变更。Go 依赖维护单独评审，不继承上游 PostgreSQL/商业平台或资源默认。当前测试的 build tags 已盘点；source 中存在的测试不等于本地已有测试。

## 3. P0：S01 GPT-6.3 Astra 全链路

来源 [#9376](https://github.com/Wei-Shaw/sub2api/pull/9376)，整 PR `1fbcfbedb2318a3aa16905e007e6820ac9cf5868`，39 个候选文件。包含首版模型和后续持久推理、原生/透传/WS 校验、日期快照、Chat 采样、旧模板修正。不可只取首个 feat 提交。

本地 `DefaultModels` 无 Astra，探针证实目录缺失、none 未拒绝、temperature 未清理、公开 persistent 未受上限控制。用户选定后作为 P0 新能力，不以缺陷四态自动升档。复用既有 GPT-6.2 模型目录、兼容转换、分组 effort 策略、Fast/长上下文、独立账号成本与 SQLite 记录基座。

官方 [模型说明](https://developers.openai.com/api/docs/models/gpt-6.3-astra)与 [Codex rust-v0.177.3 元数据](https://raw.githubusercontent.com/openai/codex/rust-v0.177.3/codex-rs/models-manager/models.json)已直接取得并冻结，Astra descriptor 与上游 bundled JSON 逐字段完全一致。API 总窗口 1,050,000、输入 922,000、输出 128,000；Codex 默认 272,000、最大 872,000，不能用同一数字覆盖二者。

短上下文每百万 token 输入 $8、输出 $40、30m 缓存写 $10、读 $0.4，12h 写 $20。Fast 2×，Astra 不支持 Ultrafast。严格大于 272,000 全输入时输入/缓存 2×、输出 1.5×，作用于整请求；订阅豁免沿用本地明确账号策略，需覆盖资源卡、PricingService fallback 与 BillingService fallback 三条路径。官方 API 的音频与自定义中转能力声明分开。视频工具、新支付/平台、完整 ToolSearch 不因官方支持表而自动纳入。

补丁入口：`backend/internal/pkg/openai/constants.go` 与新增 descriptor、`pkg/apicompat/anthropic_to_responses.go`；`service/openai_{model_alias,compat_model,codex_transform,codex_model_metadata,codex_models_service,gateway_request_body,reasoning_effort_policy,gateway_forward,gateway_passthrough,ws_forwarder_ingress,ws_v2_passthrough_adapter}.go` 及 Chat/Responses fallback；`handler/composite_platform.go`、`openai_gateway_handler.go`；`billing_service.go`、`pricing_service.go`、`gateway_usage.go` 和 `backend/resources/model-pricing/model_prices_and_context_window.json`；前端 `useModelWhitelist.ts`、`UseKeyModal.vue`。

本地可复用声明已核对：`NormalizeOpenAICompatRequestedModel`、`normalizeGPT6ResponsesSampling`、`validateGPT61RawEffort`、`ApplyOpenAIReasoningEffortPolicy`、`newConfiguredCodexModelDescriptor`、`applyModelSpecificPricingPolicyEx`。缺少的 `GPT63ModelID`、descriptor、persistent 最终模型检查与模板修正是本簇新增，不能只拷贝调用。

必须联验三项容易遗漏的边界：映射后重新识别实际 Astra；WS 会话继承/组合组与最新有效 `configuration_update` 同样受上限控制；策略拒绝只能写一次合法 JSON 或已提交 SSE 失败，不能引发重放/多次结算。详见 [S01 设计与任务](../../openspec/changes/port-upstream-0.2.29-tier2/design.md)。

## 4. P1：既有缺陷与安全维护

| 簇 | 档位 / 来源 | 本地依据与适配 |
|---|---|---|
| F01 通用 max 保留 | 第一档 / #9376 | 未知型号 max 被降为 xhigh，探针失败。`normalizeOpenAIReasoningEffortForModel`、Anthropic 转换与记录现存，仅限定已知旧 GPT-5～5.5 型号归一化。避免让新模型和自定义型号误降档。 |
| S02 最终转发模型冷却 | 第二档 / #9330 | 前缀 alias→openai/gpt-6.2-astra 读不到按 gpt-6.2-astra 写入的冷却，普通映射对照通过；需连现有 Forward 模型解析一起适配。 |
| S03 Go/HTTP2 安全维护 | 第二档 / #9361 | Go 1.27.4/x/net 受公告版本覆盖，实际使用 HTTP2；需本地 MVS、工具链与构建/生成/CI 联验。 |

F01 的文件入口为 `openai_gateway_request_body.go`、`openai_compat_model.go`、`openai_gateway_messages_chat_fallback.go` 与 `pkg/apicompat/anthropic_to_responses.go`。当前 `normalizeReasoningEffortMappingSource` 已支持 max，新增 legacy allowlist 必须匹配完整型号/日期/后缀，避免前缀误伤。

S02 入口为 `model_rate_limit.go`、`openai_gateway_passthrough.go` 和必要的 `openai_account_runtime_block_fastpath.go` / `openai_gateway_scheduling.go`。上游 #9330 本身只有 8 行冷却键增补和 2 处 actualModel 传参，但它假定 canonical helper 已委托完整转发解析。本地 helper 只有 GetMappedModel，当前 resolver 约 10 行也不处理透传/raw Chat 优先及归一化；上游 resolver 约 49 行。`resolveOpenAIAccountUpstreamModelForRequest`、`normalizeOpenAIModelForUpstream` 和 `resolveOpenAIForwardModel` 均存在，因此无需新平台/schema，但不能只取那 8 行。明确从“便宜小补丁”改按第二档安排，验收要求真正失败→持久化冷却→下一次选号，而非只检查 map。

S03 入口为 `backend/go.mod/go.sum`、fork 工作流与各容器 Go 构建基座/文档断言。[GO-2026-7052](https://pkg.go.dev/vuln/GO-2026-7052)描述大量 trailers 导致 CPU 消耗；Go 1.27.5 与 x/net v0.64.0 是候选修复基线。生产 `internal/server/http.go` 使用 `x/net/http2`，网关大量使用 net/http；ReverseProxy 的搜索命中主要是测试，不能声称已复现业务实例利用。安全维护仍有独立价值。

临时 `-modfile` 已解析 Go 1.27.5 与 x/net v0.64.0，并引起 8 个 x/* 模块升级（crypto/mod/net/sync/sys/term/text/tools），与上游同范围。初次后续 go list 因 toolchain 仍固定 1.27.4 失败，原始记录保留；显式 GOTOOLCHAIN 的复查单列。此为解析可行性，未执行升级后全量编译/生成/lint，不作为实施通过。不要复制上游整份 go.mod 覆盖 fork。

## 5. 按需项与历史待办

#9367 自定义中转“忽略 default 档位降级”是新增、默认关闭政策，仍第三档。它改变费用口径，Astra 常规接入不依赖此选项。若以后选择，必须保留 flex 显式降档、限定自定义地址、地址改变自动清理，并覆盖创建/编辑/批量/CRS 和账号成本。

#7924 分窗口自动用卡仍第三档。当前有 `openai_quota_reset_credits.go` 的手动能力，但没有自动 worker/config/state machine；本轮没有继承“只有 UI 开关”的假设，也不引入自动消费体系。它属于上游账号 quota 运维，按需原因是能力未选，并非支付禁令。

历史项按当前基座重新核对后保留：

| 历史范围 | 仍未选的能力与原因 |
|---|---|
| v0.2.28 | Simple 组隔离、请求压缩、CC-Switch 导入、MiniMax M4、复合池周边、Gemini Responses/Grounding 仍取决于使用方式；大 WS 减拷贝必须先测 1C1G，不能搬入大内存预算。两档 27 簇已落地，不重开。 |
| v0.2.27 | #9191 审查账户豁免/同步快速路径会改变拦截时机并需 SQLite 适配；#9190 自建路由 X-Session-ID；#9200 隐藏自动模型开关；#9135 创建弹窗便利；#9195 多实例 Redis MGET；#9204 Compose 选项均按实际用法。本轮没有新消费者依据。 |
| v0.2.26 | #9099 渠道实际响应模型、#9094 人工图片、#9093 raw reasoning、#8355 K3.1 Pro、#9076 摘要、#9064 错误趋势（需 SQLite）、#8245 本地统计、代理账号数/出口 IP/用户名列/图片留证/夹具维护仍按需。原生智谱/CommandCode/MCP 授权页等缺平台不导入。 |
| v0.2.25 / 历史复评 | 身份变量 #9052、名称备注同步 #9008 仍按需；Token 全模型统计、Gemini Ops、生成身份/S3/属性和异步会话归属已完成。 |
| v0.2.24 | compaction 5m、Exa、来源块、完整 ToolSearch、费用估算、刷新提示/复制模型 ID、Grok 3→5 图仍为可选能力。 |
| v0.2.22–23 | GPT-6.2 与 #8748/#6188 已落地；Pro 放行、强制/渠道 Ultrafast、Fable/Mythos/Gemini4/Qwen 目录和 Vertex 区域取决于使用。30m/12h 独立统计桶需 schema，不混入 Astra 现有 TTL 价格支持；批量结算/PG rollup 需 SQLite 重新设计。 |
| v0.2.21 及更早 | MCP、受限 admin Key、邮箱黑名单、尺寸路由、Image2.6、quota-summary、完整 ojson/COW、原生 Kimi/OpenCode/CommandCode、插件/视频/多节点备份/跨节点租约、动态档位/独立 effort 倍率按需或架构不需。既有 Fast/TPS/Terra/Grok 诊断及 SQLite 后台工作已完成。 |

支付功能始终第四档。本轮只有用户明确选择的 Astra 从新增按需能力进入 P0；没有将其它旧第三/第四档静默升级。

## 6. 不适用、已合与保护

两笔赞助商修改和上游 VERSION 提交第四档，保留 fork 独立 README 与 1.1.x。A1 logo 删除不是功能已合。所有旧冻结评审/来源/实施记录、25 份旧活动 OpenSpec、145 实施哈希保持；无归档。SQLite230/auth21、Ent/Wire、依赖与 VERSION 本轮不变。

## 7. 建议落地顺序

先完成 P0 S01，F01 的通用 max 修复可作为同一来源的必要衔接一起联验。其次 S02 冷却与 S03 安全维护。每簇先补行为回归，再手工移植。所有选定改动合并后独立验证实际 HTTP/SSE/WS、SQLite/miniredis/去重/固定配额/独立成本、竞态、Go unit/integration/lint/embed、前端 typecheck/lint/build 与桌面/移动浏览器。不得直接 merge 上游整分支。

## 8. 评估自测与限制

当前 Go1.27.4 定向 4 包构建通过，其中 apicompat 本轮正则没有命中测试，不能计为行为覆盖。16 个顶层/209 个含子例通过，测试名已用 go test -list 验证。前端白名单/配置模板 2 文件44项通过。隔离 Go overlay 7 项预期失败、1 项普通映射及其他模型对照通过，首版探针引用了本地缺失 API 而编译失败，修正后重新运行并保留原始记录。尚未进行 Astra 产品实施或真实上游付费请求。

pnpm11 自动依赖检查初次企图安装但因无 TTY 退出；重跑关闭 verify-deps-before-run 使用现存安装，44项通过。未删除 node_modules 或修改锁文件。后续完整 frozen install 仍属实施验收。所有现有 integration test build tags 已列出，未将 PG-only 测试声称为 SQLite 验收。

[第一档提案](../../openspec/changes/port-upstream-0.2.29-tier1/README.md)与[第二档提案](../../openspec/changes/port-upstream-0.2.29-tier2/README.md)全部任务未勾、实施证据为空。详细命令、失败原因与结果见 [MANIFEST](evidence-0.2.29/MANIFEST.md)。

## 9. 本轮通用教训

- 优先级与移植档位分开：用户指定 Astra P0 不意味着复杂改动属于低风险第一档。
- 整 PR 最终态可能比 feat 提交多出关键安全约束，必须覆盖所有后续修正。
- 相同函数名不保证相同模型解析。读写冷却必须跟随最终实际 Forward，不能只新增 map 键。
- 官方 API 与 Codex 的窗口/能力可以不同，目录权威字段和管理员自定义模板不能被新默认覆盖。
- 工具链自动切换只影响当前 go get 子进程，后续 modfile 命令需明确选用对应版本。

# 上游 v0.2.27 移植评估（2026-12-02）

**建议选择第一档 12 簇、第二档 9 簇，合计 23 个 PR 的选定内容；目前全部未实施。** 优先处理已有 Claude Code / Codex / Grok 的协议、安全脱敏、连接重置恢复、Codex 清单 ETag 与 WS 桥接内存上限，以及既有联网搜索模拟、Gemini/Antigravity 工具 Schema 与用户端竞态修复。两个批次分别为[第一档 41 项未勾任务](../../openspec/changes/port-upstream-0.2.27-tier1/README.md)、[第二档 32 项未勾任务](../../openspec/changes/port-upstream-0.2.27-tier2/README.md)，实施验收槽为空。

官方最新正式 Release 为 **v0.2.27，2026-12-02 08:35:24 UTC / 16:35:24 上海时间发布**。完整原文、HTTP 头、整 PR 来源、失败探针、依赖可行性、局限与范围验证见[证据目录](./evidence-0.2.27/MANIFEST.md)。本轮为评估：仅新增评估文档、未实施规格与隔离测试证据，保留全部产品源码、版本、schema、依赖与历史内容；没有产品实施、提交、推送、发布、归档或业务实例操作。

## 1. 基线与完整增量

| 项目 | 冻结值 |
|---|---|
| 当前 fork HEAD / 已发布版本 | `2957b1d670c0d8fbe323fd90e6b685d5b685449f` / `1.1.29` |
| HEAD tree / real index tree | `d5130d9635f3cd9b64c7a68115d1d7e48c54122e` / `d5130d9635f3cd9b64c7a68115d1d7e48c54122e`（干净工作区） |
| Go / SQLite 最大迁移 / auth 快照 | `1.27.4 / 230 / 21` |
| 上次评估 tag / 本次 tag commit | v0.2.26 `9494105c7e350937a61bd78b3f913a5a10867f58` → v0.2.27 `4f41f253f4422753ce7ba16f7ad7ab5d0bdf05e5` |
| v0.2.27 annotated tag object | `bf6ede462a9d8c4a499a45df7340625b80571756` |
| 上次已观察 main / 本次 main | `f53641e53c8da5efd959595c1eac696bdc0a3a57` → `667902572f6d8a064dd29cbdd05609acc549f7d6` |
| 完整窗口 | **46 个非 merge，31 个整 PR + 3 个直接提交**，无遗漏/重复覆盖 |
| 全部候选×文件状态 | **204 条，A1/C111/X67/N25**；净变化 179 files changed, 9946 insertions(+), 716 deletions(-) |
| 四档候选 | 第一档 14 PR / 第二档 9 PR / 第三档 6 PR / 第四档 2 PR + 3 直接提交 |
| 新批次 | 第一档 12 簇 41 任务；第二档 9 簇 32 任务，**73 项全未勾选** |
| 既有活动 OpenSpec | 21 份、579 项完成、0 项未完成；v0.2.26 实施 109/109 哈希全匹配 |
| 启动保护范围 | 干净工作区 10028 份 tracked 文件、0 份初始未跟踪 |
| tag 后 main | `667902572`（PR #9162 `fix(scheduler): support opt-in group isolation in simple mode`，晚于 v0.2.27 发布），单列观察，不混入本轮批次 |

当前 HEAD `2957b1d67`（已发布 v1.1.29）包含 v0.2.26 两档全部实现（109/109 实施文件哈希匹配）及模型广场人工参考价计费（`133adc011`），工作区初始完全干净。私有 index 由该干净 tree 生成，真实 index 不动。

第一档：

| 簇 | 选定行为 | 来源整 PR | A/C/X/N |
|---|---|---|---|
| F01 | Codex 任意 agent 命名空间独立上下文归一化 | #9152、#9194 | 0/0/4/2 |
| F02 | Codex WS 入站字符串 input 归一化为列表 | #9173 | 0/2/1/0 |
| F03 | Responses 转 Anthropic 时确保 max_tokens 大于 thinking 预算 | #9140 | 0/2/0/0 |
| F04 | 客户端可见 failed/error 事件剥离 misalignment 安全审查详情 | #9147 | 0/5/2/0 |
| F05 | Grok OAuth 调度元数据投影保留 subscription_tier | #9073 | 0/1/1/0 |
| F06 | Codex 独立搜索 alpha/search 的 API Key 400 换号 | #9149 | 0/2/3/0 |
| F07 | 联网搜索模拟 Tavily Bearer 鉴权与管理端测试错误透传 | #9137、#9138 | 0/6/0/0 |
| F08 | Gemini Vertex 工具参数 Schema 白名单与约束降级 | #9167 | 0/3/0/0 |
| F09 | Antigravity 渠道定价同步补齐映射 Gemini 模型 | #9160 | 0/1/2/1 |
| F10 | 生成的 Codex config.toml 移除上游已废弃配置项 | #9171 | 0/0/2/0 |
| F11 | Antigravity Refresh Token 批量导入保留已有额外选项 | #9150 | 0/0/2/0 |
| F12 | 管理端用量 Excel 导出补齐图片费用明细并保持数值类型 | #9176 | 0/1/1/0 |

第二档：

| 簇 | 选定行为 | 来源整 PR | A/C/X/N |
|---|---|---|---|
| S01 | OpenAI 上游出字前 HTTP/2 连接重置同账号重试一次 | #9198 | 0/3/2/0 |
| S02 | Codex /models ETag 与 WS codex.response.metadata 对齐 | #9199 | 0/5/4/1 |
| S03 | WS HTTP 桥接回放历史内存上限与 1013 保护 | #9203 | 0/7/4/0 |
| S04 | 429/503 限流与号池冷却响应返回有上限 Retry-After | #9197 | 0/9/5/1 |
| S05 | Antigravity 会话中途 system 通知保留原位以提升前缀缓存命中 | #9179 | 0/2/0/0 |
| S06 | OpenAI 手动重置额度优先消耗最早到期重置卡 | #9205 | 0/3/1/0 |
| S07 | 内容审核后台 Worker 优雅退出 Stop() | #9187 | 0/6/1/2 |
| S08 | 用户端 Keys/Usage 页面用量与错误列表竞态及不可用态修复 | #9154 | 0/4/2/0 |
| S09 | golang.org/x/image CVE 安全维护升级至 v0.45.0 | #9201 | 0/2/0/0 |

以上 A/C/X/N 按整 PR 候选×文件计数，混合 PR 只建议选定行为。完整 34 项决策和 patch 哈希见[decisions.md](./evidence-0.2.27/decisions.md)、[candidates.tsv](./evidence-0.2.27/candidates.tsv)。

## 2. 方法、最小前置与迁移编号

1. 本机直连 GitHub SSH 22 端口超时，通过临时只读参数 `git -c url."https://github.com/".insteadOf="git@github.com:" fetch upstream --tags --prune`（未修改 `.git/config`）同步上游 refs，并用官方 GitHub API `releases/latest`、`releases?per_page=10`、`branches/main` 与 `git ls-remote` 交叉冻结 tag 对象、peeled commit、发布时间与 main SHA。
2. 从 v0.2.26 到 v0.2.27 枚举全部 46 个非 merge 与 34 个 first-parent，PR 严格取 `merge^1..merge` 完整 diff（使用锚定正则 `^Merge pull request #(\d+)`），3 个直接提交独立保存；覆盖集合与 46 个非 merge 严格相等。
3. 先对全部 204 条候选×文件做 `--reverse`，再做正向检查，均针对同一冻结私有 index 执行 `--cached --check`，不向任何工作树或真实 index 应用补丁。唯一的 `A1` 来自 `ce7940a90` 删除 `assets/partners/logos/NiuProxy.jpg`：该文件在本 fork 原本不存在，reverse 检查对缺失文件的删除返回退出 0，**不代表赞助商改动已合入**。
4. [1749 条新增调用扫描](./evidence-0.2.27/added-call-inventory.tsv)、[70 份 source 测试清单](./evidence-0.2.27/source-test-inventory.tsv)、[本地声明](./evidence-0.2.27/local-base-symbols.txt) 仅作索引，不冒称编译证明。所有缺基座/按需判断与实测最小前置（如 S06 仅缺 24 行解析、F01 仅需 ~25 行本地门禁）详见[applicability-controls.json](./evidence-0.2.27/applicability-controls.json)。
5. 当前后端定向测试先真实 `go test -list` 再执行（清除本机代理环境变量并设 `NO_PROXY='*'`）；全仓 76 份 `_integration_test.go` 首行单列于[integration-build-tags.json](./evidence-0.2.27/integration-build-tags.json)，其中 53 份含 `postgres` 构建约束，不能当 SQLite 覆盖。
6. 后端行为探针仅通过 `go test -overlay` 挂载虚拟 `*_test.go` 文件；前端探针通过 `run-frontend-probes.py` 短暂写入独立临时 spec 并在 `finally` 删除；`golang.org/x/image v0.45.0` 可行性仅在临时目录 `-modfile` 运行，产品磁盘文件与 `go.mod`/`go.sum` 未改动。
7. tag 窗口内无任何 SQL 迁移、Ent schema 或前端 lockfile 净变化，仅 PR #9201 更新 `backend/go.mod`/`go.sum` 中的 `golang.org/x/image`。当前保留 VERSION `1.1.29`、Go `1.27.4`、SQLite `230` / auth `21`、Ent/Wire、固定配额窗口、独立账号成本、Fast 与 64MiB/40MiB/8MiB/120s 资源默认。

## 3. 第一档：已确认且可小范围修复

### F01 Codex 任意 agent 命名空间独立上下文归一化（#9152、#9194）

- **依据**：TestIntake027F01_CodexBrowserTabsContext 与 CodexUnknownAgentContext 均失败；known_terminal_info 与带真实 call_id 的对照通过。
- **最小前置与实际消费者**：openai_page_context.go 与 HTTP/WS 预处理入口均存在；来源新增的 openai_call_output_probe.go 在本地 NOBASE，仅需在 handler 本地实现 ~25 行轻量门禁（检测 \u 转义及无 call_id 的 agent function_call_output），无需引入整套零拷贝框架。
- **Patch sites**：backend/internal/handler/openai_page_context.go（normalizeCodexPageContext/normalizeCodexTerminalContext、codexUntrustedContextText、安全标签正则 ^[A-Za-z0-9_]{1,128}$ 及本地轻量门禁）；backend/internal/handler/openai_gateway_handler.go（WS 入站上下文归一化入口）。
- **行为**：任意无 call_id 的 agent 命名空间独立 function_call_output 上下文 SHALL 转为保留原文的非可信 user 上下文消息，已知名称保留原有格式校验，未知名称仅在匹配安全标签正则时嵌入标签名否则回落 agent_context。
- **验收**：browser_tabs、任意未知合法/非法标签名、转义键/值、已知 9 类名称格式校验、HTTP 与 WS 入站首轮及历史回放；真实 call_id、非 agent 命名空间、重复 JSON 字段与大整数保持现有边界。
- **边界**：不引入来源 openai_call_output_probe.go 整套零拷贝基础；不放宽普通未知 function_call_output 校验，不改变 developer/system 权限边界。

### F02 Codex WS 入站字符串 input 归一化为列表（#9173）

- **依据**：静态源码确认：HTTP 路径 applyCodexOAuthTransform 已把字符串 input 转为单条 user message 或 []，而 WS 入站 sendAndRelay 直接将原始字符串 input 发往 Codex 上游，触发上游 Input must be a list 拒绝。
- **最小前置与实际消费者**：account.UsesOpenAICodexProtocol()（account.go:1393）及 ProxyResponsesWebSocketFromClient 的 sendAndRelay 均在本地存在；新增小 helper 独立无外部依赖。
- **Patch sites**：backend/internal/service/openai_ws_forwarder_ingress.go（sendAndRelay 中 stripMappedGPT55LiteMetadata 后、WriteJSONWithContextTimeout 前）；新增 backend/internal/service/openai_ws_string_input.go。
- **行为**：发往 Codex 原生上游 WS 的 response.create 载荷若 input 为字符串 SHALL 仅对上游副本转为与 HTTP 路径一致的列表形式（非空字符串转单条 user message，空白转 []），会话内保留的原始客户端载荷不变。
- **验收**：非空字符串、空白字符串、数组/缺失/null input、Codex OAuth vs OpenAI API Key 账号、跨轮前缀比对与 HTTP bridge 路径原载荷保真、真实 WS 本地联调。
- **边界**：仅改发往 Codex 上游的载荷副本，不得破坏客户端历史前缀匹配、stripMappedGPT55LiteMetadata 或重复字段校验。

### F03 Responses 转 Anthropic 时确保 max_tokens 大于 thinking 预算（#9140）

- **依据**：TestIntake027F03_ResponsesToAnthropicHighEffortRaisesMaxTokens 的 high/max 两个子例失败（MaxTokens=8192 <= BudgetTokens 10240/32768）；medium 与 adaptive 模型对照通过。
- **最小前置与实际消费者**：ResponsesToAnthropicRequest 与 defaultThinkingBudget 均存在，文件 CLEAN 可直接对应；不新增配置或平台。
- **Patch sites**：backend/internal/pkg/apicompat/responses_to_anthropic_request.go（ResponsesToAnthropicRequest 末尾调用 ensureMaxTokensAboveThinkingBudget）。
- **行为**：Responses 转 Anthropic 在 thinking.type 为 enabled 且 max_tokens 不大于 positive budget_tokens 时 SHALL 自动抬高 max_tokens 至 budget_tokens + 1000。
- **验收**：缺省 max_output_tokens 的 low/medium/high/max/xhigh、显式较小与足够大的 max_output_tokens、adaptive 思考模型（如 claude-opus-5-5）、无 thinking 请求、以及客户端原始请求不越界。
- **边界**：可见行为变更：未指定 max_output_tokens 且启用高预算 thinking 时 max_tokens 自动抬高；不改变 adaptive 思考模型或已有 min_output_tokens 策略。

### F04 客户端可见 failed/error 事件剥离 misalignment 安全审查详情（#9147）

- **依据**：TestIntake027F04_StripSafetyReviewMisalignment 失败，sanitizeOpenAIResponseFailedEventForClient 原样透传 response.error.misalignment；capacity_shed 脱敏对照通过。
- **最小前置与实际消费者**：sanitizeOpenAIResponseFailedEventForClient、sanitizeOpenAICapacityShedErrorCodeForClient 及全部 5 条 HTTP/SSE/WS 出口均在本地存在。
- **Patch sites**：backend/internal/service/openai_gateway_response_handling.go（stripOpenAISafetyReviewDetailsForClient 系列及 sanitizeOpenAIResponseFailedEventForClient）；openai_ws_forwarder_ingress.go；openai_ws_forwarder_v2.go（SSE 与非流式 JSON）；openai_ws_http_bridge.go；openai_ws_v2_passthrough_adapter.go（WriteFrame）。
- **行为**：面向客户端的 response.failed、error 事件及非流式 failed Responses JSON SHALL 剥离 error.misalignment 与 response.error.misalignment，保留稳定的 status/code/message；不含关键字时零分配原样返回。
- **验收**：SSE（含 data 无 type 仅由 event 行指定）、非流式 JSON、WS ingress、WS v2、WS HTTP bridge、WS v2 passthrough 全 6 条出口；双路径嵌套、保留其它字段、非 failed 事件原样透传、容量降载脱敏与现有错误规则回归。
- **边界**：仅剥离 misalignment 安全审查详情，不改变上游审计/风控内部日志、现有凭据/host 脱敏或管理员错误透传规则边界。

### F05 Grok OAuth 调度元数据投影保留 subscription_tier（#9073）

- **依据**：TestIntake027F05_GrokSchedulerTierProjection 失败，buildSchedulerMetadataAccount 丢失 subscription_tier；access_token 不泄露对照通过。
- **最小前置与实际消费者**：account.IsGrokOAuth()、xai.SubscriptionTierFromJWT() 与 buildSchedulerMetadataAccount 均在本地存在。
- **Patch sites**：backend/internal/repository/scheduler_cache.go（buildSchedulerMetadataAccount 为 Grok OAuth 投影 JWT 优先的 subscription_tier）。
- **行为**：Grok OAuth 账号写入调度元数据投影时 SHALL 保留按 live JWT 优先、credentials.subscription_tier 兜底解析出的 subscription_tier，同时绝不复制 access_token 等敏感凭据。
- **验收**：JWT 数值/字符串 tier 优先于存储 tier、无 JWT 回退存储 tier、空值不污染 Credentials、非 Grok/API Key 不受影响、access_token 绝不进入元数据、Grok 媒体准入与 free 软门控端到端验证。
- **边界**：保留 v0.2.24 S13 的调度投影边界（省略 Group 关联对象与敏感凭据），不改变 Grok 定价或计费口径。

### F06 Codex 独立搜索 alpha/search 的 API Key 400 换号（#9149）

- **依据**：TestIntake027F06_AlphaSearchAPIKey400Failover 失败，API Key 非请求级 400 直接透传而非返回 UpstreamFailoverError；cyber_policy 400 直接透传对照通过。
- **最小前置与实际消费者**：AlphaSearch、ForwardAlphaSearch、detectOpenAICyberPolicy、isOpenAIContextWindowError 与 handleFailoverExhausted 均在本地存在。
- **Patch sites**：backend/internal/service/openai_alpha_search.go（OpenAIAlphaSearchRejectedReason、WriteAlphaSearchResponse、isOpenAIAlphaSearchRequestScoped400 及 400 换号返回）；backend/internal/handler/openai_alpha_search.go（不计入账号健康失败）；backend/internal/handler/openai_gateway_handler.go（handleFailoverExhausted 耗尽透传）。
- **行为**：API Key 账号访问独立 alpha/search 返回非请求级（非 cyber_policy 且非上下文超限）HTTP 400 时 SHALL 触发换号且不惩罚账号健康，全部耗尽时透传最后一次上游响应且不计费。
- **验收**：API Key 一般 400 换号成功、多号全 400 透传最后响应体/头、cyber_policy 与 context_length 400 不换号直接透传、OAuth 账号原行为不变、不写账号失败调度结果、真实 HTTP 与 SQLite 零计费验证。
- **边界**：不扩大到普通 Responses/Chat 400 全局换号，不改变 gateway.failover_on_400 默认值，不引入新搜索能力。

### F07 联网搜索模拟 Tavily Bearer 鉴权与管理端测试错误透传（#9137、#9138）

- **依据**：TestIntake027F07_TavilyUsesBearerHeaderNotBodyAPIKey 与 ManagerTestSearchSurfacesProviderError 均失败；空查询校验对照通过。
- **最小前置与实际消费者**：本 fork 在 v0.2.18-personal-features 已启用 OpenAI API Key 联网搜索模拟，TavilyProvider、Manager.TestSearch 与 SettingHandler.TestWebSearchEmulation 均存在且 4 个源码文件全 CLEAN。
- **Patch sites**：backend/internal/pkg/websearch/tavily.go（改用 Authorization: Bearer 头并移除请求体 api_key）；backend/internal/pkg/websearch/manager.go（TestSearch 聚合各提供商错误）；backend/internal/handler/admin/setting_handler_runtime.go（TestWebSearchEmulation 400 返回具体原因）。
- **行为**：Tavily 联网搜索 SHALL 使用 Authorization: Bearer 鉴权头且不在 JSON body 中发送 api_key；管理端 TestSearch 与测试端点在提供商失败时 SHALL 返回具体失败原因而非吞错。
- **验收**：Tavily 请求头与请求体字段断言、多提供商依次失败聚合错误、前失败后成功降级通过、空查询/无可用提供商边界、管理端 HTTP 400 响应不泄露敏感密钥、现有 websearch 取消回归。
- **边界**：仅修复已启用的联网搜索模拟鉴权与测试诊断，不新增 Exa/其它搜索提供商配置或计费项。

### F08 Gemini Vertex 工具参数 Schema 白名单与约束降级（#9167）

- **依据**：TestIntake027F08_VertexToolSchemaAllowlist 失败，cleanToolSchema 保留了 Vertex 拒绝的 propertyNames 与 format: uri；合法 format: date-time 对照通过。
- **最小前置与实际消费者**：cleanToolSchema / cleanToolSchemaNode 在 gemini_messages_compat_service.go 存在且补丁 CLEAN，无外部依赖。
- **Patch sites**：backend/internal/service/gemini_messages_compat_service.go（vertexSchemaFields、vertexSchemaFormats、cleanToolSchemaNode 与 appendDroppedSchemaConstraints）。
- **行为**：Gemini/Vertex 工具声明清洗 SHALL 仅保留 Vertex AI v1 Schema 白名单字段与按类型合法的 format，将无 anyOf 的 oneOf 折叠为 anyOf、const 折算为 enum，并把被移除的非 $ 约束确定性追加到 description。
- **验收**：propertyNames/additionalItems/unevaluatedProperties/const/oneOf/allOf/defs/非法与合法 format、嵌套 properties/items/anyOf、description 排序确定性（稳定缓存前缀）、既有 Gemini/Claude 工具转换回归。
- **边界**：仅收窄工具 Schema 清洗合同，不改变 Gemini 路由、模型目录或已完成的 Gemini 200 带内错误 Ops 归因。

### F09 Antigravity 渠道定价同步补齐映射 Gemini 模型（#9160）

- **依据**：TestIntake027F09_AntigravityPricingSyncIncludesMappedGemini 失败，Antigravity 渠道同步仅按 anthropic 过滤，遗漏 DefaultAntigravityModelMapping 中的 gemini-* 模型；claude-* 对照通过。
- **最小前置与实际消费者**：channel_handler.go 的 SyncPricingModels、pricing_service.go 的 ListModelNamesByProvider 与 domain.DefaultAntigravityModelMapping 均存在；本地无 domain.LookupPlatform，直接传 platform+provider 适配，无需引入平台注册表。
- **Patch sites**：backend/internal/handler/admin/channel_handler.go（SyncPricingModels 传递 platform 与 provider）；backend/internal/service/pricing_service.go（按平台在 antigravity 下补充 DefaultAntigravityModelMapping 中的 gemini-* 定价条目）。
- **行为**：Antigravity 渠道同步定价模型列表 SHALL 同时包含 litellm_provider 为 anthropic 的条目及定价目录中受 DefaultAntigravityModelMapping 支持的 gemini-* 条目，结果排序且去重。
- **验收**：antigravity 含 claude-* 与已映射 gemini-*、排除未映射 gemini-*、anthropic/openai/gemini/grok 平台行为不变、非法/空 platform 400、既有渠道定价 API 与模型广场人工价回归。
- **边界**：不引入来源 domain.LookupPlatform 平台注册表，不引入未选的 gemini-4-carbon 定价条目，不改动已有模型广场计费逻辑。

### F10 生成的 Codex config.toml 移除上游已废弃配置项（#9171）

- **依据**：前端隔离探针 Intake027.UseKeyModal 失败：当前生成的 OpenAI Codex config.toml 仍含 disable_response_storage = true、network_access = "enabled"、windows_wsl_setup_acknowledged = true 且缺 [sandbox_workspace_write]。
- **最小前置与实际消费者**：UseKeyModal.vue 的 generateOpenAIFiles、generateOpenAIWsFiles、generateRoutedCodexFiles 与 Grok 模板均在本地存在。
- **Patch sites**：frontend/src/components/keys/UseKeyModal.vue（OpenAI HTTP/WS、Grok 注释模板与路由 Codex 模板移除三项废弃键并改用 [sandbox_workspace_write] network_access = true）。
- **行为**：前端为 API Key 生成的 Codex config.toml 模板 SHALL 不再输出已被 Codex 移除的顶层键（disable_response_storage、windows_wsl_setup_acknowledged、network_access = "enabled"），并在 OpenAI HTTP/WS 模板中输出 [sandbox_workspace_write] network_access = true。
- **验收**：OpenAI HTTP、OpenAI WS、Grok 及 DeepSeek/路由 Codex 模板全部断言通过，保留已有 reasoningEffortLine、codexLocalCatalogToml、base_url 与 OpenCode 配置回归，桌面/移动弹窗验证。
- **边界**：可见模板变更；不改动模型白名单、GPT-6.1/6.2 目录或复制权限逻辑。

### F11 Antigravity Refresh Token 批量导入保留已有额外选项（#9150）

- **依据**：前端隔离探针 Intake027.CreateAccountModal 失败：勾选 mixedScheduling 后通过 refresh token 导入时 createPayload.extra 为空对象 {}。
- **最小前置与实际消费者**：CreateAccountModal.vue 中的 buildAntigravityExtra() 与 handleAntigravityValidateRT 均存在；本地无 withUpstreamRequestIdHeader，不引入该未选字段。
- **Patch sites**：frontend/src/components/account/CreateAccountModal.vue（handleAntigravityValidateRT 将 extra: {} 替换为 extra: buildAntigravityExtra()）。
- **行为**：Antigravity 通过单个或多个 Refresh Token 导入创建账号时 SHALL 通过 buildAntigravityExtra() 保留用户勾选的 mixed_scheduling / allow_overages 等额外选项。
- **验收**：单条与批量 refresh token 导入勾选/未勾选 mixed_scheduling 与 allow_overages、部分失败汇总与其余字段（notes/proxy/groups/concurrency/priority/rate_multiplier/expires_at）保真，真实表单交互验证。
- **边界**：不引入来源未选的 withUpstreamRequestIdHeader 字段；不改变 OAuth 授权码流程或后端账号创建 API 合同。

### F12 管理端用量 Excel 导出补齐图片费用明细并保持数值类型（#9176）

- **依据**：前端隔离探针 Intake027.UsageView 失败：exportToExcel 缺失 usage.imageInputCost / usage.imageOutputCost 列，且 input/output/cache 费用列按字符串导出而非数值。
- **最小前置与实际消费者**：后端 DTO 与前端 UsageLog 类型、UsageTable 及 en/zh dashboard.ts 均已具备 image_input_cost / image_output_cost 及 i18n 键。
- **Patch sites**：frontend/src/views/admin/UsageView.vue（exportToExcel 表头补充图片输入/输出费用列，6 项费用明细列按 number 类型输出默认 0）。
- **行为**：管理端用量 Excel 导出 SHALL 包含图片输入费用与图片输出费用列，并将输入/输出/图片输入/图片输出/缓存读取/缓存写入费用以数值类型导出。
- **验收**：含图片费用与纯文本记录导出列对齐、数值类型校验（typeof === 'number'）、缺省值默认 0、既有分页/重试/取消/文件名与筛选参数回归、真实浏览器导出触发。
- **边界**：仅修复已有明细导出列与类型，不修改后端用量查询接口、schema 或总计/倍率列既有格式。

## 4. 第二档：值得移植，需组合状态/资源/前端/依赖验收

### S01 OpenAI 上游出字前 HTTP/2 连接重置同账号重试一次（#9198）

- **依据**：静态调用链确认：openai_gateway_forward.go 与 handleStreamingResponseWithReasoning 在客户端零有效输出前遇到已建连 HTTP/2 RST/GOAWAY/EOF 时直接转为 failover 或 502，未尝试同账号单次重放。
- **最小前置与实际消费者**：OpenAICompactKeepaliveAdjustedWrittenSize、IsResponseCommitted、UpstreamFailoverError 与 Forward 循环均在本地存在；本地无插件系统（PluginTransportError 缺席），省略该插件分支即可。
- **Patch sites**：backend/internal/service/gateway_service.go（UpstreamFailoverError.ConnectionResetBeforeOutput）；backend/internal/service/openai_gateway_forward.go（Forward 内建连后错误与流首输出前重置同账号单次重试）；backend/internal/service/openai_gateway_response_handling.go（标记 ConnectionResetBeforeOutput）；新增 openai_upstream_connection_reset.go。
- **行为**：OpenAI 上游已建连后的连接重置/EOF/GOAWAY 若发生在向客户端输出任何有效语义字节之前（纯心跳注释不计入）且请求体可重放、客户端未断开，SHALL 在同一账号上至多自动重试一次且不计入 failover/账号故障。
- **验收**：建连后重置/流首字节前重置单次重试成功、二次重置终止并走既有 failover、纯心跳后允许重试、已输出语义字节或已提交响应头禁止重试、dial/DNS/proxy/timeout/client-cancel 严禁重试、无 GetBody 禁止重试、真实本地 TCP/HTTP2 重置与 -race 验证。
- **边界**：存在上游侧重复计费风险（若首次请求已达上游），必须严格限制每请求至多 1 次、仅限出字前、仅限已建连重置；不引入 PluginTransportError。

### S02 Codex /models ETag 与 WS codex.response.metadata 对齐（#9199）

- **依据**：TestIntake027S02_CodexManifestWeakETag 失败（当前返回强 ETag "..."）；静态确认 WS 下行未改写 codex.response.metadata 的 x-models-etag，且 OAuth fetch 未保存 upstreamETag。
- **最小前置与实际消费者**：CodexModels handler、CodexModelsManifest（对应上游 OpenAIModelsResponse）、codexModelsManifestBodyETag 与两条 WS 下行写点均存在；本地无 openai_codex_models_pinned.go（NOBASE），无需引入固定账号框架，但需在 OAuth fetch 补齐 upstreamETag 记录。
- **Patch sites**：backend/internal/handler/openai_codex_models_handler.go（writeCodexModelsManifestResponse 记录分组 ETag）；backend/internal/service/openai_codex_models_service.go（弱 ETag W/"..."、补齐 OAuth upstreamETag 与 sourceETags 拷贝）；新增 openai_codex_models_etag.go；openai_ws_forwarder_ingress.go 与 openai_ws_v2_passthrough_adapter.go（改写 codex.response.metadata）。
- **行为**：网关下发的生成/加工 Codex 清单 SHALL 使用弱 ETag（W/"..."），在有界 TTL 注册表中按分组记录上游 ETag 到下发 ETag 的映射，并在 WS codex.response.metadata 中将 x-models-etag 改写为对应下发值（无映射或本地纯生成清单时移除该头）。
- **验收**：强/弱/引号归一化、OAuth 与 API Key 清单、分组改写后 WS 改写命中、本地配置清单清空旧映射、未知/过期映射删除头、容量上限淘汰、反代压缩兼容、两条 WS 通道真实联调与并发 -race。
- **边界**：不引入未选的固定账号清单（openai_codex_models_pinned.go）或扩大缓存上限至 512；保持 10 分钟 TTL 与有界条目数以契合 1C1G 内存约束。

### S03 WS HTTP 桥接回放历史内存上限与 1013 保护（#9203）

- **依据**：静态源码确认：openai_ws_forwarder_ingress.go 中的 bridgeReplayInput / bridgeAccountFailoverInput 与 openAIWSToolCallReplayCollector 无连接级或进程级字节上限，长会话持续累积直至 OOM。
- **最小前置与实际消费者**：OpenAIWSIngressHooks、ProxyResponsesWebSocketFromClient、proxyOpenAIWSHTTPBridgeTurn、openAIWSToolCallReplayCollector 与 shouldReportOpenAIWSProxyAccountFailure 均在本地存在。
- **Patch sites**：backend/internal/handler/openai_gateway_handler.go（ErrResponsesWSBridgeHistoryLimit 不计账号失败）；backend/internal/service/openai_ws_forwarder.go（Hooks.BridgeHistory）；openai_ws_forwarder_ingress.go；openai_ws_http_bridge.go；新增 openai_ws_http_bridge_history.go。
- **行为**：Responses WS HTTP 桥接回放历史与输出收集器 SHALL 受连接级与进程级有界内存预算控制；超出预算时释放已保留历史，并在后续需要续接历史的轮次以 WS 1013（TryAgainLater）优雅关闭且不惩罚账号健康。
- **验收**：正常多轮续接与工具调用去重、独立新输入重置预算、单轮超限不入历史但仍可当轮换号、后续续接返回 1013、连接关闭归零进程计数、独立字节拷贝不滞留大帧、并发多连接 -race 与 1C1G 实际内存夹具量测。
- **边界**：关键 1C1G 适配点：来源硬编码进程级上限 512 MiB / 单连接 64 MiB，实施时须评估与现有 64MiB 请求体/40MiB SSE/8MiB staging 默认协调的 1C1G 进程预算（或可配置保守默认），不得未经量测直接宣称 1C1G 安全。

### S04 429/503 限流与号池冷却响应返回有上限 Retry-After（#9197）

- **依据**：TestIntake027S04_CopyFailoverRetryAfterUncappedAndNon429 失败：当前 copyFailoverRetryAfter 直接转发长达 86400s 的上游头且不区分 capacity_shed/5xx；直连 429 与 no_account_error 号池冷却未下发 Retry-After。
- **最小前置与实际消费者**：GatewayConfig、GatewayService/OpenAIGatewayService.DiagnoseModelAvailabilityForPlatform、GetModelRateLimitRemainingTimeWithContext、isOpenAIRequestScopedCapacityShed 与 4 条错误出口均存在；跳过本地不存在的 openai_images_balance_test.go。
- **Patch sites**：backend/internal/config/config.go（gateway.retry_after_max_seconds 默认 300）；deploy/config.example.yaml；新增 backend/internal/service/retry_after.go；gateway_model_availability.go；openai_gateway_model_availability.go；openai_gateway_upstream_errors.go；backend/internal/handler/no_account_error.go、openai_gateway_handler.go、gateway_handler_chat_completions.go、gateway_handler_responses.go。
- **行为**：显式非 capacity-shed 上游 429 及全池持久化冷却导致的 429/503/529 响应 SHALL 下发向上取整并受 gateway.retry_after_max_seconds（默认 300 秒）封顶的整数 Retry-After；存在未冷却候选（受运行态配额/RPM 过滤）、404 model_not_found、capacity-shed 或通用 5xx 时 SHALL 省略该头。
- **验收**：Retry-After/Retry-After-Ms 头与 JSON body 解析、HTTP-date、封顶与最小 1s、capacity_shed 与 5xx 抑制、多号最早恢复与存在未冷却候选省略、404 绝不带头、OpenAI/Anthropic/Chat/Responses 全入口真实 HTTP 测试。
- **边界**：新增配置仅限 gateway.retry_after_max_seconds（零/负值回落 300），不改动既有错误码映射、固定用户配额语义或 64MiB/40MiB/8MiB/120s 资源默认。

### S05 Antigravity 会话中途 system 通知保留原位以提升前缀缓存命中（#9179）

- **依据**：TestIntake027S05_MidConversationSystemNoticeStaysInContents 失败：当前 buildContents 把模型回复之后的 {role: "system"} 通知并入 systemParts，每次破坏 Gemini 隐式前缀缓存；首轮前置 system 对照通过。
- **最小前置与实际消费者**：antigravity/request_transformer.go 的 buildContents 与既有工具结果排序均存在，补丁 CLEAN，无额外前置。
- **Patch sites**：backend/internal/pkg/antigravity/request_transformer.go（buildContents、trimSystemTextParts、systemReminderParts、isPlainTextPart）。
- **行为**：Antigravity Claude→Gemini 转换中首条 model 消息之前的 system 消息 SHALL 继续进入 systemInstruction；首条 model 消息之后的 system 通知 SHALL 包裹为 <system-reminder> 留在原会话位置的 user turn，且紧跟 functionCall 之后时延后至下一个 user turn 以维持 functionCall→functionResponse 相邻合同。
- **验收**：首轮/多轮 system 字符串与带 cache_control 文本块规范化一致、工具调用后 system 通知不插队到 functionCall 与 functionResponse 之间、连续 model 间与尾部悬空通知正确落盘、与 v0.2.26 F07 并行工具媒体排序及思考签名兼容、SQLite cache_read 计费回归。
- **边界**：可见协议与计费构成变化：cache_read 占比提升；不得破坏 Gemini 工具调用相邻约束、thinking signature 或已有身份中性化逻辑。

### S06 OpenAI 手动重置额度优先消耗最早到期重置卡（#9205）

- **依据**：静态源码确认：OpenAIQuotaService.ResetCredit 仅发送无 credit_id 的 redeem_request_id，由上游随机选择消耗，可能浪费最早到期的重置卡。
- **最小前置与实际消费者**：管理端 ResetCredit 与 queryResetCreditDetails 均存在；实测本地 openai_quota_reset_credits.go 仅缺 24 行前置（解析内部字段 id/credit_id/creditId 到服务内部结构 AutoResetCandidates，不进入 API DTO 或账号 extra），无需引入上游自动重置系统。
- **Patch sites**：backend/internal/service/openai_quota_reset_credits.go（24 行最小内部解析前置）；backend/internal/service/openai_quota_service.go（ResetCredit 查询并按需携带 credit_id）；新增 backend/internal/service/openai_quota_manual_reset.go。
- **行为**：OpenAI 手动重置额度 SHALL 先查询当前可用重置卡并在全部可用卡均有可解析 RFC3339 过期时间且数量完整时指定最早到期的 credit_id；查询失败、数量不全或时间不可解析时 SHALL 降级回原有无 credit_id 请求。
- **验收**：多张卡选最早到期、过滤非 codex_rate_limits 或非 available 卡、available_count 大于候选数/缺少 expires_at/非法时间/查询失败均安全降级无 credit_id、shadow 账号仍 409 拒绝、卡 ID 绝不泄露到管理端 API DTO/extra/日志、本地 HTTP 联调。
- **边界**：严禁借此引入自动额度重置后台任务或把上游卡 ID 暴露到 DTO/日志；保持 409 shadow 防护与既有缓存刷新语义。

### S07 内容审核后台 Worker 优雅退出 Stop()（#9187）

- **依据**：TestIntake027S07_ContentModerationHasStopMethod 失败：ContentModerationService 缺少 Stop()，其 worker 与 cleanupWorker 死循环无法退出。
- **最小前置与实际消费者**：v0.2.26 S07 已在本地落地惰性异步队列（asyncQueueLazy / dequeueAsyncTask / asyncWake）；本簇直接在其上补齐 stopCh、stopOnce、workers WaitGroup 与 waitRuntimeRefresh。
- **Patch sites**：backend/internal/service/content_moderation.go（stopCh/stopOnce/workers 字段、Stop/waitRuntimeRefresh/stopped/sleepUnlessStopped、worker/dequeueAsyncTask/cleanupWorker 响应停止信号）；按需检查服务关闭生命周期接入；更新现有 6 份审核测试（跳过本地 NOBASE 的 2 份测试）。
- **行为**：ContentModerationService SHALL 提供幂等、可安全在 nil 或未启动 worker 实例上调用的 Stop() 方法，关闭后台 worker 与 cleanupWorker 并等待当前在途任务与运行时快照刷新完成，无 goroutine 泄漏。
- **验收**：并发多次调用 Stop()、nil/无 repo 实例调用、正在处理任务时完成当前任务后退出、空闲等待 dequeue/cleanup 及时退出、在途 runtime refresh 同步等待、与 v0.2.26 S07 惰性队列内存预算和 -race 全量回归。
- **边界**：不引入 PR9191 的排除账户或 fastpath 改动，不改动最大队列 100000 合同或同步拦截语义，不触碰缺失的 image_safety/cyber_policy_allowlist 测试文件。

### S08 用户端 Keys/Usage 页面用量与错误列表竞态及不可用态修复（#9154）

- **依据**：前端隔离探针 Intake027.KeysView 失败：用量加载失败时显示 $0.0000 而非不可用占位 —；静态确认 UsageView 的 loadErrors 缺少请求序号防乱序且 loadStats 切换条件时不清空旧汇总。
- **最小前置与实际消费者**：KeysView.vue、UsageView.vue 与 en/zh dashboard.ts 均在本地存在。
- **Patch sites**：frontend/src/views/user/KeysView.vue（重载清空 usageStats、加载态/已加载/不可用 — 三态）；frontend/src/views/user/UsageView.vue（statsUnavailable 占位、loadStats 重置、errorReqSeq 防乱序及卸载/切 tab 失效）；frontend/src/i18n/locales/{en,zh}/dashboard.ts。
- **行为**：用户端 API Keys 列表与用量页在切换条件或重载时 SHALL 清空旧用量统计、在统计失败时展示不可用态（— / statsUnavailable）而非伪造 $0.0000，且错误请求列表 SHALL 忽略过期响应并在切 tab 或卸载后不回写加载态。
- **验收**：KeysView 加载中/成功含 $0.0000/失败显示 —/刷新恢复与再次失败、UsageView 切换 key 清空汇总/失败占位/刷新恢复、loadErrors 乱序 resolve/reject/切 tab/卸载竞态、Vitest 与桌面/移动 Chrome 验证。
- **边界**：不修改后端用量接口、导出逻辑或管理端 UsageView；保持现有 AbortController 与列显隐持久化合同。

### S09 golang.org/x/image CVE 安全维护升级至 v0.45.0（#9201）

- **依据**：上游明确标注 CVE fix(deps)；本地 backend/internal/service/user_service.go:26 直接导入 golang.org/x/image/draw；隔离临时 -modfile 验证 MVS 仅变更 golang.org/x/image（v0.41.0→v0.45.0），零其它模块变动，且 service 头像测试与 x/image/draw 包测试均通过。
- **最小前置与实际消费者**：backend/go.mod 与 backend/go.sum 为 CLEAN 状态；无需修改 Go 1.27.4 或任何其它依赖。
- **Patch sites**：backend/go.mod 与 backend/go.sum（仅升级 golang.org/x/image v0.41.0→v0.45.0）。
- **行为**：后端依赖 SHALL 将 golang.org/x/image 升级至 v0.45.0 以修复已知 CVE，且保持 MVS 图中除该模块外零其它依赖变化及头像缩放等功能无回归。
- **验收**：实施后核对 go list -m all 仅 golang.org/x/image 变化、go mod verify 通过、user_service 头像缩放/格式边界测试、golang.org/x/image/draw 包测试、全量 55 包 unit/embed build/golangci-lint 通过。
- **边界**：隔离临时 -modfile 仅证明评估期可行性，不等于升级完成；不得顺带升级其它 Go/前端依赖或改动 Go 1.27.4。

## 5. 按需、排除与旧轮遗留

### 5.1 本版未选内容与 tag 后观察

| 范围 | 档位 | 当前判断与成本 |
|---|---|---|
| #9191 内容审计排除账户与同步快速路径 | 第三档 | 新增排除账户豁免与快速路径（51 文件 +3320/-237）；含 PG 专属 `pq.Array`/`ANY($1)`/`ILIKE` 需 SQLite 适配、6 份 NOBASE 文件，且破坏性改变审计时机（选号后拦截不回滚 RPM/额度/并发槽）。个人单节点默认未重度使用同步拦截，按需评估。 |
| #9190 OpenAI API Key `openai_chat_session_id` | 第三档 | 面向自建 vllm-router 的可选 `X-Session-ID` 会话亲和头；另依赖本地未合的 `resolveOpenCodeSessionID`/`isolateOpenAIUpstreamSessionID` 链，按需决定。 |
| #9200 Codex 分组保留隐藏自动模式开关 | 第三档 | 默认关闭的新开关（如 `codex-auto-review`）；6/13 文件依赖未选固定清单框架，且自动审查流量按对应模型计费。需要时可仅评估 `mergeConfiguredCodexModelsManifest` 最小选项。 |
| #9135 创建弹窗自动停调阈值覆盖 UI | 第三档 | 实测本 fork 后端 `AllowedSchedulingThresholdPlatforms` 与前端 `SCHEDULING_THRESHOLD_PLATFORMS` 均仅含 `openai`/`anthropic`/`grok`（CN 平台/OpenCode Go/Command Code 全部缺席），编辑弹窗已完全对齐；仅剩创建时可选字段便利。 |
| #9195 调度缓存写前 MGET 跳过未变化账号 | 第三档 | 服务于多实例共享 Redis 的 AOF/复制写放大优化，且另一半依赖本地不存在的平台修订号快照缓存（`NOBASE`）；单节点 miniredis 下反而多一次 MGET 与字符串比对，仅外接 AOF Redis 大号池按需先测收益。 |
| #9204 Antigravity 转发地址与 429 冷却 Compose 文档 | 第三档 | 两环境变量（`GATEWAY_ANTIGRAVITY_FORWARD_BASE_URL`、`GATEWAY_ANTIGRAVITY_FALLBACK_COOLDOWN_SECONDS`）已在后端生效；本 fork 主用 `deploy/docker-compose.sqlite.yml` 与个人 SQLite 配置，需要通过 Compose 覆盖时按需补齐即可。 |
| #9181 Gemini 4 Argon / Carbon 正式价 | 第四档 | 实测 `billing_service.go` 与 `model_prices_and_context_window.json` 均无这两个未选型号，本地零定价消费者。**提示**：若未来按需引入该两型号，必须直接使用 `$4/$20/$0.20` 正式价（Priority 1.8x），不可复用过期 `$2/$10/$0.10` 优惠价。 |
| #9211 `.github/release-tools` 发版前 VERSION 校验 | 第四档 | 上游专属发版脚本（本地 `NOBASE`）；本 fork 已有独立 `.github/workflows/release.yml` 与 `deploy/tests/release-tag-preflight-test.sh`，且流程已强制先提交 VERSION 再打 tag。 |
| `f53641e53` / `4f41f253f` / `ce7940a90` | 第四档 | 上游 VERSION 与赞助商 README/Logo 变更；本 fork 保持独立 1.1.x 版本线与 SQLite 独立 README。支付能力继续严格排除（本版无支付 PR）。 |
| `667902572` PR #9162（tag 后 main） | 观察 | 晚于 v0.2.27 合并到上游 main：新增 `simple_mode.group_isolation`（默认 `false`）支持 Simple 模式按 API Key 分组隔离账号。与本 fork Simple 模式高度相关，单列观察，待下版或用户明确要求时再立项。 |

### 5.2 历史遗留的当前状态

以下按当前已发布 v1.1.29 / `2957b1d67` 消费者重述；历史报告的未实施措辞保留其当时时点，不覆盖后续实际完成状态。

| 旧范围 | 当前状态与仍保留的边界 |
|---|---|
| v0.2.26 两档（F01–F12 / S01–S13） | `0ccd06ae0` 已全部完成（41/41 + 44/44）并随 v1.1.29 发布，109/109 实施文件哈希本轮全匹配。本轮 F01 泛化其 F01 `terminal_info`，S07 承接其 S07 惰性审核队列补齐 `Stop()`。 |
| v0.2.26 按需尾项 | #9099 渠道实际响应模型、#9094 人工图片能力、#9093 raw `reasoning_content`、#8355 K3.1 Pro、#9076 思考摘要、#9064 账号错误趋势（需 SQLite 改写）、#8245 Antigravity 本地统计、#9069/#9118 代理账号数、#9088 出口 IP、#9042 用户名列、#9117 图片安全留证、#9005 等 5 项测试夹具维护仍按需；原生智谱/CommandCode/MCP 授权页/OpenCode 规范 UA/#8705 大请求优化仍第四档。 |
| 历史 backlog & followup（#7001/#6929 等） | `89060f532` 与 `cf02799e8` 共 38 任务已完成，含 Token 全模型统计、native Gemini 200 Ops、非 GPT 生成身份、S3 加密沿用、属性清空与前端会话归属，不重开。 |
| v0.2.25 两档与尾项 | `9fe9ef3d6` 完成 17 任务并随 v1.1.28 发布（脱敏、结构化错误、compact 防重与 Gorilla 维护）；#9052 身份变量与 #9008 名称备注同步仍第三档。 |
| v0.2.24 两档与尾项 | 25 簇 89 任务已完成；#8794 compaction 5m、#8801 Exa、#8803 来源块、#8804 完整 ToolSearch、#8900 费用估算、#8902 刷新提示、#8976 复制模型 ID、Grok 3→5 图仍按需。 |
| v0.2.22–23 两档、GPT-6.2、#8748/#6188 | 均已完成（含 SQLite 230 与 requested/effective effort）；Pro 200/500 放行、分组强制/渠道 Ultra Fast、Fable/Mythos 完整目录、Gemini 4 Argon/Carbon/Hydrogen（注意 #9181 正式价）、Qwen、Vertex us/eu、30m/12h 独立桶（需 schema）与 #8816/#8833/#8693 批处理/PG rollup 仍按需或无消费者。 |
| v0.2.21 / v0.2.20 / Fast / TPS / Terra / Grok 诊断 | 均已完成；#8389 MCP、#8319/#8476 受限 admin Key、#8504 邮箱黑名单、#8462 尺寸路由、#8557 Image2.6、#8522 quota-summary、完整 ojson/COW 与原生 Kimi 仍按需或排除；保留 64MiB 请求体预算，拒绝动态最低 1GiB 预算。 |
| v0.2.19 及更早遗留 | 两档、SQLite 后台任务、个人特性（含 Web Search 模拟，本轮 F07 维护）与 v0.2.0/v0.2.5 尾项均已完成；完整 `model_allowlist`/pinned/live、原生 OpenCode/CommandCode、插件/视频/多实例备份、跨节点抢占/租约、动态长上下文档位与独立 effort 倍率仍按需或不需要；WS 默认倍率 1.0 与 SQLite 227/固定窗口语义保留。 |

本轮未将任何旧第三/第四档项静默升档；21 份既有活动变更（579 项已完成、0 项未完成）及全部冻结历史证据保持完整。

## 6. 已具备、缺基座与来源反例

- **`ce7940a90` 的 `ALREADY` 是删除缺失文件的假阳性**：`git apply --reverse --check` 对 `deleted file mode` 在文件已不存在时退出 0；必须结合文件存在性与变更类型核验，不能将赞助商提交误报为已合并。
- **#9135 平台漂移在本 fork 不存在**：上游因为新增 Kimi/智谱/MiniMax/OpenCode Go/Command Code 才导致 `EditAccountModal` 与 `SCHEDULING_THRESHOLD_PLATFORMS` 脱节；本 fork 两端白名单均仅含 `openai`/`anthropic`/`grok`，编辑弹窗已完全一致。
- **#9181 的破坏性涨价在本 fork 无消费者**：不能仅因发布说明列为“破坏性变更”就盲目移植；实测两个 Gemini 4 型号均不在本 fork 计费目录中。
- **#9205 并非“缺自动重置大底座”**：实测 `openai_quota_reset_credits.go` 仅差 24 行内部 ID 解析，完全可以在不引入自动重置后台服务、不扩大 DTO 暴露面的前提下修复现有手动 `ResetCredit`。
- **#9199 与 #9160/#9150/#9198 均含局部 NOBASE/缺符号但消费者真实存在**：分别剔除固定清单文件、`domain.LookupPlatform`、`withUpstreamRequestIdHeader`、`PluginTransportError` 后即可干净适配本地既有路径。
- **#9203 的 512 MiB 进程上限不能照搬到 1C1G**：单连接 64 MiB + 进程 512 MiB 是多核大内存默认，落地 S03 时必须按 1C1G 单节点约束核算并与现有 64MiB/40MiB/8MiB 默认对齐。

## 7. 建议落地顺序

1. **F01–F06（核心 Codex / Claude Code / Grok 协议与安全）**：先落 agent 上下文泛化、WS 字符串 `input`、Responses→Anthropic `max_tokens` 抬高、`misalignment` 全出口剥离、Grok 调度 tier 投影与 `alpha/search` 400 换号；优先确认 F03 `max_tokens` 抬高与 F04 6 条出口全覆盖。
2. **F07–F12（既有搜索模拟、Gemini/Antigravity 工具与管理端修补）**：完成 Tavily Bearer 与测试错误透传、Vertex 工具 Schema 白名单、Antigravity 渠道同步补齐 Gemini、Codex `config.toml`、RT 导入选项与 Excel 数值图片费用导出。
3. **S01–S04（网关弹性、Codex ETag、WS 历史预算与 Retry-After）**：集中联调真实 TCP HTTP/SSE/WS 重置、ETag 改写、1C1G 桥接内存上限与全池冷却 `Retry-After`，同步验证 `-race` 与计费不重复。
4. **S05–S09（Antigravity 前缀缓存、重置卡、审核 Stop、用户页竞态与 `x/image` CVE）**：独立验证 S05 cache_read 计费构成变化、S06 24 行前置与不泄露卡 ID、S07 审核 worker 停机 `-race`、S08 浏览器竞态与 S09 仅单模块 MVS 升级。完成门禁后再勾任务并填写真实实施 SHA 与哈希。

## 8. 本轮实际验证及局限

| 检查 | 实际结果与边界 |
|---|---|
| 官方来源 / Git | GitHub API `releases/latest`、`releases?per_page=10`、`branches/main` 与 `git ls-remote`（HTTPS 临时覆盖）交叉确认 v0.2.27 与 `667902572`；31 整 PR + 3 直接提交严格覆盖 46 非 merge，204 条先反后正。 |
| 当前 backend 基线 | 7 包真实 `go test -list` 后执行（清除本机代理）：4 整包 1127 顶层/1692 含子例 + 3 核心包定向 2291 顶层/5139 含子例，合计 **3418 顶层 / 6831 含子例通过，0 跳过**。不是全仓 55 包 unit/race 验收。 |
| 当前 frontend 基线 | **5 文件 97 测试通过，0 跳过**；保留 pnpm11 配置提示与既有 Browserslist 提示。 |
| backend 行为探针 | 6 包仅通过 `-overlay` 增加虚拟测试，修正 3 处初始夹具（原日志/源码另存 `probe-notes.json`）后最终 **14 项预期顶层失败 / 9 项负对照顶层通过**（含子例 16 失败 / 13 通过），无编译失败、无 panic。 |
| frontend 行为探针 | **4 文件 4 项预期失败**（84 项由 `-t intake027` 过滤未执行，非产品 skip）；临时独立 spec 文件已在 `finally` 全部删除，源码保存于 `probes/`。 |
| `x/image v0.45.0` 可行性 | 临时 `-modfile` 验证 MVS 仅变更 `golang.org/x/image v0.41.0→v0.45.0`；`./internal/service` 头像/用户定向测试与 `golang.org/x/image/draw` 包测试均退出 0。未修改仓库 `go.mod`/`go.sum`，不代表升级已完成。 |
| 旧实施与保护 | v0.2.26 实施 **109/109 哈希全匹配**；旧 21 份活动变更 / 579 已完成任务与 10028 份初始 tracked 文件（除 `AGENTS.md` 与 `docs/upstream-sync/README.md`）完整受保护。 |
| 文档与 OpenSpec | 两批新提案均通过 `openspec validate --strict`，{t1_tasks}/{t2_tasks} 任务全未勾选，实施验收槽全空，本地链接与来源哈希由 `validate-intake.py` 校验。 |

本轮未执行全仓 55 包 backend unit/race/embed/lint、前端全量 typecheck/lint/build、真实浏览器交互、1C1G 容器内存压测或真实上游供应商调用；F02/S01/S03/S06 等部分仍以静态可达链 + 未来实施动态验收为主，不将探针失败数充作逐簇全链路复现，也不将隔离可行性充作实施完成。

## 9. 本轮通用教训

- `git apply --reverse --check` 对删除本地原本不存在文件的补丁会返回退出 0（`ALREADY`）；审查时必须核对变更类型 `D` 与本地文件是否存在，避免误判已合并。
- 行为探针出现预期外失败必须逐条读原始失败信息：例如 `claude-opus-5-5` 走 `adaptive` thinking 而非 `enabled` 固定预算，`json.Marshal` 会把 `<>` 转义为 `\u003c/\u003e`；先纠正夹具并保留首轮记录，不能凭“失败总数”蒙混过关。
- 发布说明里的“破坏性变更”不一定命中本 fork（如 #9181 针对未选的 Gemini 4 Argon/Carbon），而未标为高危的依赖 PR（如 #9201 `x/image` CVE）反而直接命中本地头像处理路径，必须逐消费者核验。
- 看似依赖大型未选系统的补丁应量化最小前置：#9205 手动选最早重置卡仅缺 24 行内部 ID 解析，完全不必引入自动重置体系；相反 #9135 在本 fork 缺全部新增平台，编辑端并无漂移。
- 多核大内存上游的内存上限默认（如 #9203 进程 512 MiB）不能直接套用于 1C1G 个人实例，须在第二档设计中显式要求与现有 64MiB/40MiB/8MiB 预算协调实测。

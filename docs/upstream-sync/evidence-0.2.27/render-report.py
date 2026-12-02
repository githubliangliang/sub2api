#!/usr/bin/env python3
"""Render PORTING-0.2.27.md, evidence metadata, and Tier 1/Tier 2 OpenSpec proposals."""
import collections
import csv
import json
from pathlib import Path

OUT = Path(__file__).resolve().parent
ROOT = OUT.parents[2]
BASE = json.loads((OUT / "baseline.json").read_text())
CANDIDATES = {
    row["candidate"]: row
    for row in csv.DictReader((OUT / "candidates.tsv").open(), delimiter="\t")
}
STATS = {
    row["candidate"]: row
    for row in csv.DictReader((OUT / "candidate-stats.tsv").open(), delimiter="\t")
}

CLUSTERS = [
    # ---- Tier 1 (F01-F12, 14 PRs) ----
    {
        "id": "F01",
        "tier": 1,
        "title": "Codex 任意 agent 命名空间独立上下文归一化",
        "prs": ["PR9152", "PR9194"],
        "capability": "openai-bootstrap-request-admission",
        "evidence": "TestIntake027F01_CodexBrowserTabsContext 与 CodexUnknownAgentContext 均失败；known_terminal_info 与带真实 call_id 的对照通过。",
        "prereq": "openai_page_context.go 与 HTTP/WS 预处理入口均存在；来源新增的 openai_call_output_probe.go 在本地 NOBASE，仅需在 handler 本地实现 ~25 行轻量门禁（检测 \\u 转义及无 call_id 的 agent function_call_output），无需引入整套零拷贝框架。",
        "patch_sites": "backend/internal/handler/openai_page_context.go（normalizeCodexPageContext/normalizeCodexTerminalContext、codexUntrustedContextText、安全标签正则 ^[A-Za-z0-9_]{1,128}$ 及本地轻量门禁）；backend/internal/handler/openai_gateway_handler.go（WS 入站上下文归一化入口）。",
        "behavior": "任意无 call_id 的 agent 命名空间独立 function_call_output 上下文 SHALL 转为保留原文的非可信 user 上下文消息，已知名称保留原有格式校验，未知名称仅在匹配安全标签正则时嵌入标签名否则回落 agent_context。",
        "acceptance": "browser_tabs、任意未知合法/非法标签名、转义键/值、已知 9 类名称格式校验、HTTP 与 WS 入站首轮及历史回放；真实 call_id、非 agent 命名空间、重复 JSON 字段与大整数保持现有边界。",
        "boundary": "不引入来源 openai_call_output_probe.go 整套零拷贝基础；不放宽普通未知 function_call_output 校验，不改变 developer/system 权限边界。",
    },
    {
        "id": "F02",
        "tier": 1,
        "title": "Codex WS 入站字符串 input 归一化为列表",
        "prs": ["PR9173"],
        "capability": "ws-bridge-replay-integrity",
        "evidence": "静态源码确认：HTTP 路径 applyCodexOAuthTransform 已把字符串 input 转为单条 user message 或 []，而 WS 入站 sendAndRelay 直接将原始字符串 input 发往 Codex 上游，触发上游 Input must be a list 拒绝。",
        "prereq": "account.UsesOpenAICodexProtocol()（account.go:1393）及 ProxyResponsesWebSocketFromClient 的 sendAndRelay 均在本地存在；新增小 helper 独立无外部依赖。",
        "patch_sites": "backend/internal/service/openai_ws_forwarder_ingress.go（sendAndRelay 中 stripMappedGPT55LiteMetadata 后、WriteJSONWithContextTimeout 前）；新增 backend/internal/service/openai_ws_string_input.go。",
        "behavior": "发往 Codex 原生上游 WS 的 response.create 载荷若 input 为字符串 SHALL 仅对上游副本转为与 HTTP 路径一致的列表形式（非空字符串转单条 user message，空白转 []），会话内保留的原始客户端载荷不变。",
        "acceptance": "非空字符串、空白字符串、数组/缺失/null input、Codex OAuth vs OpenAI API Key 账号、跨轮前缀比对与 HTTP bridge 路径原载荷保真、真实 WS 本地联调。",
        "boundary": "仅改发往 Codex 上游的载荷副本，不得破坏客户端历史前缀匹配、stripMappedGPT55LiteMetadata 或重复字段校验。",
    },
    {
        "id": "F03",
        "tier": 1,
        "title": "Responses 转 Anthropic 时确保 max_tokens 大于 thinking 预算",
        "prs": ["PR9140"],
        "capability": "upstream-request-compatibility",
        "evidence": "TestIntake027F03_ResponsesToAnthropicHighEffortRaisesMaxTokens 的 high/max 两个子例失败（MaxTokens=8192 <= BudgetTokens 10240/32768）；medium 与 adaptive 模型对照通过。",
        "prereq": "ResponsesToAnthropicRequest 与 defaultThinkingBudget 均存在，文件 CLEAN 可直接对应；不新增配置或平台。",
        "patch_sites": "backend/internal/pkg/apicompat/responses_to_anthropic_request.go（ResponsesToAnthropicRequest 末尾调用 ensureMaxTokensAboveThinkingBudget）。",
        "behavior": "Responses 转 Anthropic 在 thinking.type 为 enabled 且 max_tokens 不大于 positive budget_tokens 时 SHALL 自动抬高 max_tokens 至 budget_tokens + 1000。",
        "acceptance": "缺省 max_output_tokens 的 low/medium/high/max/xhigh、显式较小与足够大的 max_output_tokens、adaptive 思考模型（如 claude-opus-5-5）、无 thinking 请求、以及客户端原始请求不越界。",
        "boundary": "可见行为变更：未指定 max_output_tokens 且启用高预算 thinking 时 max_tokens 自动抬高；不改变 adaptive 思考模型或已有 min_output_tokens 策略。",
    },
    {
        "id": "F04",
        "tier": 1,
        "title": "客户端可见 failed/error 事件剥离 misalignment 安全审查详情",
        "prs": ["PR9147"],
        "capability": "openai-ws-capacity-shed-client-view",
        "evidence": "TestIntake027F04_StripSafetyReviewMisalignment 失败，sanitizeOpenAIResponseFailedEventForClient 原样透传 response.error.misalignment；capacity_shed 脱敏对照通过。",
        "prereq": "sanitizeOpenAIResponseFailedEventForClient、sanitizeOpenAICapacityShedErrorCodeForClient 及全部 5 条 HTTP/SSE/WS 出口均在本地存在。",
        "patch_sites": "backend/internal/service/openai_gateway_response_handling.go（stripOpenAISafetyReviewDetailsForClient 系列及 sanitizeOpenAIResponseFailedEventForClient）；openai_ws_forwarder_ingress.go；openai_ws_forwarder_v2.go（SSE 与非流式 JSON）；openai_ws_http_bridge.go；openai_ws_v2_passthrough_adapter.go（WriteFrame）。",
        "behavior": "面向客户端的 response.failed、error 事件及非流式 failed Responses JSON SHALL 剥离 error.misalignment 与 response.error.misalignment，保留稳定的 status/code/message；不含关键字时零分配原样返回。",
        "acceptance": "SSE（含 data 无 type 仅由 event 行指定）、非流式 JSON、WS ingress、WS v2、WS HTTP bridge、WS v2 passthrough 全 6 条出口；双路径嵌套、保留其它字段、非 failed 事件原样透传、容量降载脱敏与现有错误规则回归。",
        "boundary": "仅剥离 misalignment 安全审查详情，不改变上游审计/风控内部日志、现有凭据/host 脱敏或管理员错误透传规则边界。",
    },
    {
        "id": "F05",
        "tier": 1,
        "title": "Grok OAuth 调度元数据投影保留 subscription_tier",
        "prs": ["PR9073"],
        "capability": "scheduler-snapshot-projection-fidelity",
        "evidence": "TestIntake027F05_GrokSchedulerTierProjection 失败，buildSchedulerMetadataAccount 丢失 subscription_tier；access_token 不泄露对照通过。",
        "prereq": "account.IsGrokOAuth()、xai.SubscriptionTierFromJWT() 与 buildSchedulerMetadataAccount 均在本地存在。",
        "patch_sites": "backend/internal/repository/scheduler_cache.go（buildSchedulerMetadataAccount 为 Grok OAuth 投影 JWT 优先的 subscription_tier）。",
        "behavior": "Grok OAuth 账号写入调度元数据投影时 SHALL 保留按 live JWT 优先、credentials.subscription_tier 兜底解析出的 subscription_tier，同时绝不复制 access_token 等敏感凭据。",
        "acceptance": "JWT 数值/字符串 tier 优先于存储 tier、无 JWT 回退存储 tier、空值不污染 Credentials、非 Grok/API Key 不受影响、access_token 绝不进入元数据、Grok 媒体准入与 free 软门控端到端验证。",
        "boundary": "保留 v0.2.24 S13 的调度投影边界（省略 Group 关联对象与敏感凭据），不改变 Grok 定价或计费口径。",
    },
    {
        "id": "F06",
        "tier": 1,
        "title": "Codex 独立搜索 alpha/search 的 API Key 400 换号",
        "prs": ["PR9149"],
        "capability": "existing-gateway-resilience",
        "evidence": "TestIntake027F06_AlphaSearchAPIKey400Failover 失败，API Key 非请求级 400 直接透传而非返回 UpstreamFailoverError；cyber_policy 400 直接透传对照通过。",
        "prereq": "AlphaSearch、ForwardAlphaSearch、detectOpenAICyberPolicy、isOpenAIContextWindowError 与 handleFailoverExhausted 均在本地存在。",
        "patch_sites": "backend/internal/service/openai_alpha_search.go（OpenAIAlphaSearchRejectedReason、WriteAlphaSearchResponse、isOpenAIAlphaSearchRequestScoped400 及 400 换号返回）；backend/internal/handler/openai_alpha_search.go（不计入账号健康失败）；backend/internal/handler/openai_gateway_handler.go（handleFailoverExhausted 耗尽透传）。",
        "behavior": "API Key 账号访问独立 alpha/search 返回非请求级（非 cyber_policy 且非上下文超限）HTTP 400 时 SHALL 触发换号且不惩罚账号健康，全部耗尽时透传最后一次上游响应且不计费。",
        "acceptance": "API Key 一般 400 换号成功、多号全 400 透传最后响应体/头、cyber_policy 与 context_length 400 不换号直接透传、OAuth 账号原行为不变、不写账号失败调度结果、真实 HTTP 与 SQLite 零计费验证。",
        "boundary": "不扩大到普通 Responses/Chat 400 全局换号，不改变 gateway.failover_on_400 默认值，不引入新搜索能力。",
    },
    {
        "id": "F07",
        "tier": 1,
        "title": "联网搜索模拟 Tavily Bearer 鉴权与管理端测试错误透传",
        "prs": ["PR9137", "PR9138"],
        "capability": "openai-apikey-websearch-emulation",
        "evidence": "TestIntake027F07_TavilyUsesBearerHeaderNotBodyAPIKey 与 ManagerTestSearchSurfacesProviderError 均失败；空查询校验对照通过。",
        "prereq": "本 fork 在 v0.2.18-personal-features 已启用 OpenAI API Key 联网搜索模拟，TavilyProvider、Manager.TestSearch 与 SettingHandler.TestWebSearchEmulation 均存在且 4 个源码文件全 CLEAN。",
        "patch_sites": "backend/internal/pkg/websearch/tavily.go（改用 Authorization: Bearer 头并移除请求体 api_key）；backend/internal/pkg/websearch/manager.go（TestSearch 聚合各提供商错误）；backend/internal/handler/admin/setting_handler_runtime.go（TestWebSearchEmulation 400 返回具体原因）。",
        "behavior": "Tavily 联网搜索 SHALL 使用 Authorization: Bearer 鉴权头且不在 JSON body 中发送 api_key；管理端 TestSearch 与测试端点在提供商失败时 SHALL 返回具体失败原因而非吞错。",
        "acceptance": "Tavily 请求头与请求体字段断言、多提供商依次失败聚合错误、前失败后成功降级通过、空查询/无可用提供商边界、管理端 HTTP 400 响应不泄露敏感密钥、现有 websearch 取消回归。",
        "boundary": "仅修复已启用的联网搜索模拟鉴权与测试诊断，不新增 Exa/其它搜索提供商配置或计费项。",
    },
    {
        "id": "F08",
        "tier": 1,
        "title": "Gemini Vertex 工具参数 Schema 白名单与约束降级",
        "prs": ["PR9167"],
        "capability": "upstream-request-compatibility",
        "evidence": "TestIntake027F08_VertexToolSchemaAllowlist 失败，cleanToolSchema 保留了 Vertex 拒绝的 propertyNames 与 format: uri；合法 format: date-time 对照通过。",
        "prereq": "cleanToolSchema / cleanToolSchemaNode 在 gemini_messages_compat_service.go 存在且补丁 CLEAN，无外部依赖。",
        "patch_sites": "backend/internal/service/gemini_messages_compat_service.go（vertexSchemaFields、vertexSchemaFormats、cleanToolSchemaNode 与 appendDroppedSchemaConstraints）。",
        "behavior": "Gemini/Vertex 工具声明清洗 SHALL 仅保留 Vertex AI v1 Schema 白名单字段与按类型合法的 format，将无 anyOf 的 oneOf 折叠为 anyOf、const 折算为 enum，并把被移除的非 $ 约束确定性追加到 description。",
        "acceptance": "propertyNames/additionalItems/unevaluatedProperties/const/oneOf/allOf/defs/非法与合法 format、嵌套 properties/items/anyOf、description 排序确定性（稳定缓存前缀）、既有 Gemini/Claude 工具转换回归。",
        "boundary": "仅收窄工具 Schema 清洗合同，不改变 Gemini 路由、模型目录或已完成的 Gemini 200 带内错误 Ops 归因。",
    },
    {
        "id": "F09",
        "tier": 1,
        "title": "Antigravity 渠道定价同步补齐映射 Gemini 模型",
        "prs": ["PR9160"],
        "capability": "pricing-catalog-override",
        "evidence": "TestIntake027F09_AntigravityPricingSyncIncludesMappedGemini 失败，Antigravity 渠道同步仅按 anthropic 过滤，遗漏 DefaultAntigravityModelMapping 中的 gemini-* 模型；claude-* 对照通过。",
        "prereq": "channel_handler.go 的 SyncPricingModels、pricing_service.go 的 ListModelNamesByProvider 与 domain.DefaultAntigravityModelMapping 均存在；本地无 domain.LookupPlatform，直接传 platform+provider 适配，无需引入平台注册表。",
        "patch_sites": "backend/internal/handler/admin/channel_handler.go（SyncPricingModels 传递 platform 与 provider）；backend/internal/service/pricing_service.go（按平台在 antigravity 下补充 DefaultAntigravityModelMapping 中的 gemini-* 定价条目）。",
        "behavior": "Antigravity 渠道同步定价模型列表 SHALL 同时包含 litellm_provider 为 anthropic 的条目及定价目录中受 DefaultAntigravityModelMapping 支持的 gemini-* 条目，结果排序且去重。",
        "acceptance": "antigravity 含 claude-* 与已映射 gemini-*、排除未映射 gemini-*、anthropic/openai/gemini/grok 平台行为不变、非法/空 platform 400、既有渠道定价 API 与模型广场人工价回归。",
        "boundary": "不引入来源 domain.LookupPlatform 平台注册表，不引入未选的 gemini-4-carbon 定价条目，不改动已有模型广场计费逻辑。",
    },
    {
        "id": "F10",
        "tier": 1,
        "title": "生成的 Codex config.toml 移除上游已废弃配置项",
        "prs": ["PR9171"],
        "capability": "admin-console-usability",
        "evidence": "前端隔离探针 Intake027.UseKeyModal 失败：当前生成的 OpenAI Codex config.toml 仍含 disable_response_storage = true、network_access = \"enabled\"、windows_wsl_setup_acknowledged = true 且缺 [sandbox_workspace_write]。",
        "prereq": "UseKeyModal.vue 的 generateOpenAIFiles、generateOpenAIWsFiles、generateRoutedCodexFiles 与 Grok 模板均在本地存在。",
        "patch_sites": "frontend/src/components/keys/UseKeyModal.vue（OpenAI HTTP/WS、Grok 注释模板与路由 Codex 模板移除三项废弃键并改用 [sandbox_workspace_write] network_access = true）。",
        "behavior": "前端为 API Key 生成的 Codex config.toml 模板 SHALL 不再输出已被 Codex 移除的顶层键（disable_response_storage、windows_wsl_setup_acknowledged、network_access = \"enabled\"），并在 OpenAI HTTP/WS 模板中输出 [sandbox_workspace_write] network_access = true。",
        "acceptance": "OpenAI HTTP、OpenAI WS、Grok 及 DeepSeek/路由 Codex 模板全部断言通过，保留已有 reasoningEffortLine、codexLocalCatalogToml、base_url 与 OpenCode 配置回归，桌面/移动弹窗验证。",
        "boundary": "可见模板变更；不改动模型白名单、GPT-6.1/6.2 目录或复制权限逻辑。",
    },
    {
        "id": "F11",
        "tier": 1,
        "title": "Antigravity Refresh Token 批量导入保留已有额外选项",
        "prs": ["PR9150"],
        "capability": "admin-input-correctness",
        "evidence": "前端隔离探针 Intake027.CreateAccountModal 失败：勾选 mixedScheduling 后通过 refresh token 导入时 createPayload.extra 为空对象 {}。",
        "prereq": "CreateAccountModal.vue 中的 buildAntigravityExtra() 与 handleAntigravityValidateRT 均存在；本地无 withUpstreamRequestIdHeader，不引入该未选字段。",
        "patch_sites": "frontend/src/components/account/CreateAccountModal.vue（handleAntigravityValidateRT 将 extra: {} 替换为 extra: buildAntigravityExtra()）。",
        "behavior": "Antigravity 通过单个或多个 Refresh Token 导入创建账号时 SHALL 通过 buildAntigravityExtra() 保留用户勾选的 mixed_scheduling / allow_overages 等额外选项。",
        "acceptance": "单条与批量 refresh token 导入勾选/未勾选 mixed_scheduling 与 allow_overages、部分失败汇总与其余字段（notes/proxy/groups/concurrency/priority/rate_multiplier/expires_at）保真，真实表单交互验证。",
        "boundary": "不引入来源未选的 withUpstreamRequestIdHeader 字段；不改变 OAuth 授权码流程或后端账号创建 API 合同。",
    },
    {
        "id": "F12",
        "tier": 1,
        "title": "管理端用量 Excel 导出补齐图片费用明细并保持数值类型",
        "prs": ["PR9176"],
        "capability": "admin-console-usability",
        "evidence": "前端隔离探针 Intake027.UsageView 失败：exportToExcel 缺失 usage.imageInputCost / usage.imageOutputCost 列，且 input/output/cache 费用列按字符串导出而非数值。",
        "prereq": "后端 DTO 与前端 UsageLog 类型、UsageTable 及 en/zh dashboard.ts 均已具备 image_input_cost / image_output_cost 及 i18n 键。",
        "patch_sites": "frontend/src/views/admin/UsageView.vue（exportToExcel 表头补充图片输入/输出费用列，6 项费用明细列按 number 类型输出默认 0）。",
        "behavior": "管理端用量 Excel 导出 SHALL 包含图片输入费用与图片输出费用列，并将输入/输出/图片输入/图片输出/缓存读取/缓存写入费用以数值类型导出。",
        "acceptance": "含图片费用与纯文本记录导出列对齐、数值类型校验（typeof === 'number'）、缺省值默认 0、既有分页/重试/取消/文件名与筛选参数回归、真实浏览器导出触发。",
        "boundary": "仅修复已有明细导出列与类型，不修改后端用量查询接口、schema 或总计/倍率列既有格式。",
    },
    # ---- Tier 2 (S01-S09, 9 PRs) ----
    {
        "id": "S01",
        "tier": 2,
        "title": "OpenAI 上游出字前 HTTP/2 连接重置同账号重试一次",
        "prs": ["PR9198"],
        "capability": "existing-gateway-resilience",
        "evidence": "静态调用链确认：openai_gateway_forward.go 与 handleStreamingResponseWithReasoning 在客户端零有效输出前遇到已建连 HTTP/2 RST/GOAWAY/EOF 时直接转为 failover 或 502，未尝试同账号单次重放。",
        "prereq": "OpenAICompactKeepaliveAdjustedWrittenSize、IsResponseCommitted、UpstreamFailoverError 与 Forward 循环均在本地存在；本地无插件系统（PluginTransportError 缺席），省略该插件分支即可。",
        "patch_sites": "backend/internal/service/gateway_service.go（UpstreamFailoverError.ConnectionResetBeforeOutput）；backend/internal/service/openai_gateway_forward.go（Forward 内建连后错误与流首输出前重置同账号单次重试）；backend/internal/service/openai_gateway_response_handling.go（标记 ConnectionResetBeforeOutput）；新增 openai_upstream_connection_reset.go。",
        "behavior": "OpenAI 上游已建连后的连接重置/EOF/GOAWAY 若发生在向客户端输出任何有效语义字节之前（纯心跳注释不计入）且请求体可重放、客户端未断开，SHALL 在同一账号上至多自动重试一次且不计入 failover/账号故障。",
        "acceptance": "建连后重置/流首字节前重置单次重试成功、二次重置终止并走既有 failover、纯心跳后允许重试、已输出语义字节或已提交响应头禁止重试、dial/DNS/proxy/timeout/client-cancel 严禁重试、无 GetBody 禁止重试、真实本地 TCP/HTTP2 重置与 -race 验证。",
        "boundary": "存在上游侧重复计费风险（若首次请求已达上游），必须严格限制每请求至多 1 次、仅限出字前、仅限已建连重置；不引入 PluginTransportError。",
    },
    {
        "id": "S02",
        "tier": 2,
        "title": "Codex /models ETag 与 WS codex.response.metadata 对齐",
        "prs": ["PR9199"],
        "capability": "codex-model-catalog-eligibility",
        "evidence": "TestIntake027S02_CodexManifestWeakETag 失败（当前返回强 ETag \"...\"）；静态确认 WS 下行未改写 codex.response.metadata 的 x-models-etag，且 OAuth fetch 未保存 upstreamETag。",
        "prereq": "CodexModels handler、CodexModelsManifest（对应上游 OpenAIModelsResponse）、codexModelsManifestBodyETag 与两条 WS 下行写点均存在；本地无 openai_codex_models_pinned.go（NOBASE），无需引入固定账号框架，但需在 OAuth fetch 补齐 upstreamETag 记录。",
        "patch_sites": "backend/internal/handler/openai_codex_models_handler.go（writeCodexModelsManifestResponse 记录分组 ETag）；backend/internal/service/openai_codex_models_service.go（弱 ETag W/\"...\"、补齐 OAuth upstreamETag 与 sourceETags 拷贝）；新增 openai_codex_models_etag.go；openai_ws_forwarder_ingress.go 与 openai_ws_v2_passthrough_adapter.go（改写 codex.response.metadata）。",
        "behavior": "网关下发的生成/加工 Codex 清单 SHALL 使用弱 ETag（W/\"...\"），在有界 TTL 注册表中按分组记录上游 ETag 到下发 ETag 的映射，并在 WS codex.response.metadata 中将 x-models-etag 改写为对应下发值（无映射或本地纯生成清单时移除该头）。",
        "acceptance": "强/弱/引号归一化、OAuth 与 API Key 清单、分组改写后 WS 改写命中、本地配置清单清空旧映射、未知/过期映射删除头、容量上限淘汰、反代压缩兼容、两条 WS 通道真实联调与并发 -race。",
        "boundary": "不引入未选的固定账号清单（openai_codex_models_pinned.go）或扩大缓存上限至 512；保持 10 分钟 TTL 与有界条目数以契合 1C1G 内存约束。",
    },
    {
        "id": "S03",
        "tier": 2,
        "title": "WS HTTP 桥接回放历史内存上限与 1013 保护",
        "prs": ["PR9203"],
        "capability": "ws-bridge-replay-integrity",
        "evidence": "静态源码确认：openai_ws_forwarder_ingress.go 中的 bridgeReplayInput / bridgeAccountFailoverInput 与 openAIWSToolCallReplayCollector 无连接级或进程级字节上限，长会话持续累积直至 OOM。",
        "prereq": "OpenAIWSIngressHooks、ProxyResponsesWebSocketFromClient、proxyOpenAIWSHTTPBridgeTurn、openAIWSToolCallReplayCollector 与 shouldReportOpenAIWSProxyAccountFailure 均在本地存在。",
        "patch_sites": "backend/internal/handler/openai_gateway_handler.go（ErrResponsesWSBridgeHistoryLimit 不计账号失败）；backend/internal/service/openai_ws_forwarder.go（Hooks.BridgeHistory）；openai_ws_forwarder_ingress.go；openai_ws_http_bridge.go；新增 openai_ws_http_bridge_history.go。",
        "behavior": "Responses WS HTTP 桥接回放历史与输出收集器 SHALL 受连接级与进程级有界内存预算控制；超出预算时释放已保留历史，并在后续需要续接历史的轮次以 WS 1013（TryAgainLater）优雅关闭且不惩罚账号健康。",
        "acceptance": "正常多轮续接与工具调用去重、独立新输入重置预算、单轮超限不入历史但仍可当轮换号、后续续接返回 1013、连接关闭归零进程计数、独立字节拷贝不滞留大帧、并发多连接 -race 与 1C1G 实际内存夹具量测。",
        "boundary": "关键 1C1G 适配点：来源硬编码进程级上限 512 MiB / 单连接 64 MiB，实施时须评估与现有 64MiB 请求体/40MiB SSE/8MiB staging 默认协调的 1C1G 进程预算（或可配置保守默认），不得未经量测直接宣称 1C1G 安全。",
    },
    {
        "id": "S04",
        "tier": 2,
        "title": "429/503 限流与号池冷却响应返回有上限 Retry-After",
        "prs": ["PR9197"],
        "capability": "gateway-correctness",
        "evidence": "TestIntake027S04_CopyFailoverRetryAfterUncappedAndNon429 失败：当前 copyFailoverRetryAfter 直接转发长达 86400s 的上游头且不区分 capacity_shed/5xx；直连 429 与 no_account_error 号池冷却未下发 Retry-After。",
        "prereq": "GatewayConfig、GatewayService/OpenAIGatewayService.DiagnoseModelAvailabilityForPlatform、GetModelRateLimitRemainingTimeWithContext、isOpenAIRequestScopedCapacityShed 与 4 条错误出口均存在；跳过本地不存在的 openai_images_balance_test.go。",
        "patch_sites": "backend/internal/config/config.go（gateway.retry_after_max_seconds 默认 300）；deploy/config.example.yaml；新增 backend/internal/service/retry_after.go；gateway_model_availability.go；openai_gateway_model_availability.go；openai_gateway_upstream_errors.go；backend/internal/handler/no_account_error.go、openai_gateway_handler.go、gateway_handler_chat_completions.go、gateway_handler_responses.go。",
        "behavior": "显式非 capacity-shed 上游 429 及全池持久化冷却导致的 429/503/529 响应 SHALL 下发向上取整并受 gateway.retry_after_max_seconds（默认 300 秒）封顶的整数 Retry-After；存在未冷却候选（受运行态配额/RPM 过滤）、404 model_not_found、capacity-shed 或通用 5xx 时 SHALL 省略该头。",
        "acceptance": "Retry-After/Retry-After-Ms 头与 JSON body 解析、HTTP-date、封顶与最小 1s、capacity_shed 与 5xx 抑制、多号最早恢复与存在未冷却候选省略、404 绝不带头、OpenAI/Anthropic/Chat/Responses 全入口真实 HTTP 测试。",
        "boundary": "新增配置仅限 gateway.retry_after_max_seconds（零/负值回落 300），不改动既有错误码映射、固定用户配额语义或 64MiB/40MiB/8MiB/120s 资源默认。",
    },
    {
        "id": "S05",
        "tier": 2,
        "title": "Antigravity 会话中途 system 通知保留原位以提升前缀缓存命中",
        "prs": ["PR9179"],
        "capability": "antigravity-forward-endpoint",
        "evidence": "TestIntake027S05_MidConversationSystemNoticeStaysInContents 失败：当前 buildContents 把模型回复之后的 {role: \"system\"} 通知并入 systemParts，每次破坏 Gemini 隐式前缀缓存；首轮前置 system 对照通过。",
        "prereq": "antigravity/request_transformer.go 的 buildContents 与既有工具结果排序均存在，补丁 CLEAN，无额外前置。",
        "patch_sites": "backend/internal/pkg/antigravity/request_transformer.go（buildContents、trimSystemTextParts、systemReminderParts、isPlainTextPart）。",
        "behavior": "Antigravity Claude→Gemini 转换中首条 model 消息之前的 system 消息 SHALL 继续进入 systemInstruction；首条 model 消息之后的 system 通知 SHALL 包裹为 <system-reminder> 留在原会话位置的 user turn，且紧跟 functionCall 之后时延后至下一个 user turn 以维持 functionCall→functionResponse 相邻合同。",
        "acceptance": "首轮/多轮 system 字符串与带 cache_control 文本块规范化一致、工具调用后 system 通知不插队到 functionCall 与 functionResponse 之间、连续 model 间与尾部悬空通知正确落盘、与 v0.2.26 F07 并行工具媒体排序及思考签名兼容、SQLite cache_read 计费回归。",
        "boundary": "可见协议与计费构成变化：cache_read 占比提升；不得破坏 Gemini 工具调用相邻约束、thinking signature 或已有身份中性化逻辑。",
    },
    {
        "id": "S06",
        "tier": 2,
        "title": "OpenAI 手动重置额度优先消耗最早到期重置卡",
        "prs": ["PR9205"],
        "capability": "openai-scheduling-availability",
        "evidence": "静态源码确认：OpenAIQuotaService.ResetCredit 仅发送无 credit_id 的 redeem_request_id，由上游随机选择消耗，可能浪费最早到期的重置卡。",
        "prereq": "管理端 ResetCredit 与 queryResetCreditDetails 均存在；实测本地 openai_quota_reset_credits.go 仅缺 24 行前置（解析内部字段 id/credit_id/creditId 到服务内部结构 AutoResetCandidates，不进入 API DTO 或账号 extra），无需引入上游自动重置系统。",
        "patch_sites": "backend/internal/service/openai_quota_reset_credits.go（24 行最小内部解析前置）；backend/internal/service/openai_quota_service.go（ResetCredit 查询并按需携带 credit_id）；新增 backend/internal/service/openai_quota_manual_reset.go。",
        "behavior": "OpenAI 手动重置额度 SHALL 先查询当前可用重置卡并在全部可用卡均有可解析 RFC3339 过期时间且数量完整时指定最早到期的 credit_id；查询失败、数量不全或时间不可解析时 SHALL 降级回原有无 credit_id 请求。",
        "acceptance": "多张卡选最早到期、过滤非 codex_rate_limits 或非 available 卡、available_count 大于候选数/缺少 expires_at/非法时间/查询失败均安全降级无 credit_id、shadow 账号仍 409 拒绝、卡 ID 绝不泄露到管理端 API DTO/extra/日志、本地 HTTP 联调。",
        "boundary": "严禁借此引入自动额度重置后台任务或把上游卡 ID 暴露到 DTO/日志；保持 409 shadow 防护与既有缓存刷新语义。",
    },
    {
        "id": "S07",
        "tier": 2,
        "title": "内容审核后台 Worker 优雅退出 Stop()",
        "prs": ["PR9187"],
        "capability": "single-node-stability",
        "evidence": "TestIntake027S07_ContentModerationHasStopMethod 失败：ContentModerationService 缺少 Stop()，其 worker 与 cleanupWorker 死循环无法退出。",
        "prereq": "v0.2.26 S07 已在本地落地惰性异步队列（asyncQueueLazy / dequeueAsyncTask / asyncWake）；本簇直接在其上补齐 stopCh、stopOnce、workers WaitGroup 与 waitRuntimeRefresh。",
        "patch_sites": "backend/internal/service/content_moderation.go（stopCh/stopOnce/workers 字段、Stop/waitRuntimeRefresh/stopped/sleepUnlessStopped、worker/dequeueAsyncTask/cleanupWorker 响应停止信号）；按需检查服务关闭生命周期接入；更新现有 6 份审核测试（跳过本地 NOBASE 的 2 份测试）。",
        "behavior": "ContentModerationService SHALL 提供幂等、可安全在 nil 或未启动 worker 实例上调用的 Stop() 方法，关闭后台 worker 与 cleanupWorker 并等待当前在途任务与运行时快照刷新完成，无 goroutine 泄漏。",
        "acceptance": "并发多次调用 Stop()、nil/无 repo 实例调用、正在处理任务时完成当前任务后退出、空闲等待 dequeue/cleanup 及时退出、在途 runtime refresh 同步等待、与 v0.2.26 S07 惰性队列内存预算和 -race 全量回归。",
        "boundary": "不引入 PR9191 的排除账户或 fastpath 改动，不改动最大队列 100000 合同或同步拦截语义，不触碰缺失的 image_safety/cyber_policy_allowlist 测试文件。",
    },
    {
        "id": "S08",
        "tier": 2,
        "title": "用户端 Keys/Usage 页面用量与错误列表竞态及不可用态修复",
        "prs": ["PR9154"],
        "capability": "admin-console-usability",
        "evidence": "前端隔离探针 Intake027.KeysView 失败：用量加载失败时显示 $0.0000 而非不可用占位 —；静态确认 UsageView 的 loadErrors 缺少请求序号防乱序且 loadStats 切换条件时不清空旧汇总。",
        "prereq": "KeysView.vue、UsageView.vue 与 en/zh dashboard.ts 均在本地存在。",
        "patch_sites": "frontend/src/views/user/KeysView.vue（重载清空 usageStats、加载态/已加载/不可用 — 三态）；frontend/src/views/user/UsageView.vue（statsUnavailable 占位、loadStats 重置、errorReqSeq 防乱序及卸载/切 tab 失效）；frontend/src/i18n/locales/{en,zh}/dashboard.ts。",
        "behavior": "用户端 API Keys 列表与用量页在切换条件或重载时 SHALL 清空旧用量统计、在统计失败时展示不可用态（— / statsUnavailable）而非伪造 $0.0000，且错误请求列表 SHALL 忽略过期响应并在切 tab 或卸载后不回写加载态。",
        "acceptance": "KeysView 加载中/成功含 $0.0000/失败显示 —/刷新恢复与再次失败、UsageView 切换 key 清空汇总/失败占位/刷新恢复、loadErrors 乱序 resolve/reject/切 tab/卸载竞态、Vitest 与桌面/移动 Chrome 验证。",
        "boundary": "不修改后端用量接口、导出逻辑或管理端 UsageView；保持现有 AbortController 与列显隐持久化合同。",
    },
    {
        "id": "S09",
        "tier": 2,
        "title": "golang.org/x/image CVE 安全维护升级至 v0.45.0",
        "prs": ["PR9201"],
        "capability": "gateway-dependency-maintenance",
        "evidence": "上游明确标注 CVE fix(deps)；本地 backend/internal/service/user_service.go:26 直接导入 golang.org/x/image/draw；隔离临时 -modfile 验证 MVS 仅变更 golang.org/x/image（v0.41.0→v0.45.0），零其它模块变动，且 service 头像测试与 x/image/draw 包测试均通过。",
        "prereq": "backend/go.mod 与 backend/go.sum 为 CLEAN 状态；无需修改 Go 1.27.4 或任何其它依赖。",
        "patch_sites": "backend/go.mod 与 backend/go.sum（仅升级 golang.org/x/image v0.41.0→v0.45.0）。",
        "behavior": "后端依赖 SHALL 将 golang.org/x/image 升级至 v0.45.0 以修复已知 CVE，且保持 MVS 图中除该模块外零其它依赖变化及头像缩放等功能无回归。",
        "acceptance": "实施后核对 go list -m all 仅 golang.org/x/image 变化、go mod verify 通过、user_service 头像缩放/格式边界测试、golang.org/x/image/draw 包测试、全量 55 包 unit/embed build/golangci-lint 通过。",
        "boundary": "隔离临时 -modfile 仅证明评估期可行性，不等于升级完成；不得顺带升级其它 Go/前端依赖或改动 Go 1.27.4。",
    },
]

TIER34 = [
    ("PR9191", 3, "按需新功能（风控内容审计排除账户与同步快速路径）；含 PG 专属 SQL（pq.Array / ANY($1) / ILIKE）需 SQLite 适配、6 个缺失文件（systemone/cached_contents/typesafe/image_safety）及破坏性语义（配置任一排除账户后推迟至选号后审计且不回滚 RPM/额度/并发槽）。个人单节点默认未重度使用同步拦截，留待用户明确按需决定。"),
    ("PR9190", 3, "按需新功能（OpenAI API Key 账号 extra.openai_chat_session_id 发送 X-Session-ID 给 vllm-router 等自建路由）；同时依赖本地未合的 resolveOpenCodeSessionID / isolateOpenAIUpstreamSessionID 辅助链，仅自托管多副本 vLLM 路由用户需要。"),
    ("PR9200", 3, "按需新功能（分组新增 keep_hidden_auto_modes 开关保留 codex-auto-review 等上游隐藏自动模式）；6/13 文件因未选固定清单配置而 NOBASE，且含可见计费提示（自动审查流量按对应模型计费）。若用户有需求可仅在 mergeConfiguredCodexModelsManifest 评估最小接入。"),
    ("PR9135", 3, "按需 UI 便利（创建弹窗增加可选自动停调阈值覆盖）；经实测本 fork 后端 AllowedSchedulingThresholdPlatforms 与前端 SCHEDULING_THRESHOLD_PLATFORMS 均仅含 openai/anthropic/grok（Kimi/智谱/MiniMax/OpenCode Go/Command Code 均不存在），EditAccountModal 已完全对齐，无需为缺失平台补齐。"),
    ("PR9195", 3, "按需多实例 Redis 写放大优化（writeAccountIDs 写前 MGET 跳过未变化账号）；本 fork 为单节点 SQLite + 进程内 miniredis，且缺少来源平台修订号进程内快照缓存（scheduler_cache_snapshot_memo_unit_test.go 为 NOBASE）。外接持久化 AOF Redis 大号池用户可先实测收益再决定。"),
    ("PR9204", 3, "按需部署模板文档（docker-compose/.env.example 透传 GATEWAY_ANTIGRAVITY_FORWARD_BASE_URL 与 GATEWAY_ANTIGRAVITY_FALLBACK_COOLDOWN_SECONDS）；两环境变量在后端已生效，本 fork 主用 deploy/docker-compose.sqlite.yml 与 config.personal.sqlite.yaml，需要通过 Compose 覆盖时按需同步即可。"),
    ("PR9181", 4, "第四档（无本地消费者）：将 Gemini 4 Argon / Carbon 优惠价翻倍至正式价 $4/$20/$0.20 并补 Priority 1.8x；实测本 fork billing_service.go 与 model_prices_and_context_window.json 均不包含这两个未选第三档型号（若未来按需引入该型号，须直接采用正式价而非过期优惠价）。"),
    ("PR9211", 4, "第四档（不适用）：修改上游专属 .github/release-tools/release_matrix.py（本地 NOBASE）；本 fork 已有独立 .github/workflows/release.yml 与 deploy/tests/release-tag-preflight-test.sh，且 AGENTS.md 已强制先提交 VERSION 再打 tag。"),
    ("f53641e53", 4, "第四档（上游版本文件）：同步上游 VERSION 到 0.2.26；本 fork 保持独立 1.1.x 版本线（当前 1.1.29）。"),
    ("ce7940a90", 4, "第四档（上游赞助商）：更新上游赞助商 README 并删除 assets/partners/logos/NiuProxy.jpg（本 fork 聚焦 SQLite 独立 README 且不含该文件；reverse check 对删除缺失文件返回 ALREADY 并非已合并赞助商）。"),
    ("4f41f253f", 4, "第四档（上游版本文件）：上游发布 v0.2.27 VERSION 提交；本 fork 保持独立 1.1.x 版本线。"),
]

# Verify 100% coverage of all 34 candidates
classification = []
seen = set()
for c in CLUSTERS:
    for pr in c["prs"]:
        assert pr not in seen, pr
        seen.add(pr)
        classification.append({
            "candidate": pr,
            "tier": c["tier"],
            "cluster": c["id"],
            "title": c["title"],
            "kind": CANDIDATES[pr]["kind"],
            "sha": CANDIDATES[pr]["sha"],
            "states": STATS[pr],
            "note": c["behavior"],
        })
for cand, tier, reason in TIER34:
    assert cand not in seen, cand
    seen.add(cand)
    classification.append({
        "candidate": cand,
        "tier": tier,
        "cluster": None,
        "title": CANDIDATES[cand]["subject"],
        "kind": CANDIDATES[cand]["kind"],
        "sha": CANDIDATES[cand]["sha"],
        "states": STATS[cand],
        "note": reason,
    })
assert seen == set(CANDIDATES), (seen ^ set(CANDIDATES))

(OUT / "classification.json").write_text(json.dumps(classification, ensure_ascii=False, indent=2) + "\n")
(OUT / "review.json").write_text(json.dumps(CLUSTERS, ensure_ascii=False, indent=2) + "\n")

# decisions.md
dec_lines = [
    "# v0.2.27 全部 34 项候选完整决策（2026-12-02）",
    "",
    "覆盖 `v0.2.26..v0.2.27` 全部 46 个非 merge 提交（31 整 PR + 3 直接提交），无遗漏、无重复。混合 PR 仅选定对应簇的明确行为，不整包引入未选能力或缺失平台。",
    "",
    "| 候选 | 档位 | 簇 | 文件态 A/C/X/N | 提交摘要 | 判断依据与边界 |",
    "|---|---|---|---|---|---|",
]
for row in classification:
    st = row["states"]
    ax = f"{st['ALREADY']}/{st['CLEAN']}/{st['CONFLICT']}/{st['NOBASE']}"
    cl = row["cluster"] or "—"
    subj = CANDIDATES[row["candidate"]]["subject"].replace("|", "\\|")
    note = row["note"].replace("|", "\\|")
    dec_lines.append(f"| `{row['candidate']}` | 第{row['tier']}档 | {cl} | {ax} | {subj} | {note} |")
dec_lines += [
    "",
    "## tag 后 upstream/main 观察（不在 v0.2.27 窗口内）",
    "",
    "- `667902572` — **PR #9162** (`fix(scheduler): support opt-in group isolation in simple mode`，合并于 `2026-12-02T19:59:08+08:00`，晚于 v0.2.27 发布时间 `16:35:24+08:00`)：新增 `simple_mode.group_isolation`（默认 `false`），允许 Simple 模式按 API Key 分组隔离账号池。与本 fork 的 Simple 模式高度相关，单列为 tag 后观察，待下一正式版或用户明确选定时评估，不混入本轮 v0.2.27 批次。",
    "",
]
(OUT / "decisions.md").write_text("\n".join(dec_lines))

# probe-notes.json
probe_notes = {
    "initial_run": "behaviour-probes.json / behaviour-probes.log",
    "final_run": "behaviour-probes-final.json / behaviour-probes-final.log",
    "adjustments": [
        {
            "package": "internal/pkg/websearch",
            "initial_issue": "Compile error: attempted to assign to const tavilySearchEndpoint.",
            "fix": "Injected a custom http.RoundTripper into NewTavilyProvider and Manager.clientCache[\"\"] (matching upstream PR #9138 test pattern), zero network traffic.",
            "initial_source": "probes/websearch.initial.go.txt",
        },
        {
            "package": "internal/pkg/apicompat",
            "initial_issue": "Initial fixture used claude-opus-5-5 which routes to adaptive thinking (Type=\"adaptive\") instead of enabled budget thinking (Type=\"enabled\"), failing on the wrong assertion.",
            "fix": "Switched target probe to claude-sonnet-4-5 (enabled thinking with BudgetTokens 10240/32768 > MaxTokens 8192) and retained claude-opus-5-5 adaptive thinking as an explicit negative control.",
            "initial_source": "probes/apicompat.initial.go.txt",
        },
        {
            "package": "internal/handler",
            "initial_issue": "Control test compared raw json.Marshal output which HTML-escapes '<' and '>' as \\u003c/\\u003e.",
            "fix": "Decoded JSON input[0].content[0].text before asserting exact tag text.",
            "initial_source": "probes/handler.initial.go.txt",
        },
    ],
    "frontend_notes": "All 4 isolated frontend probes ran cleanly on first execution via temporary sibling files and were removed in finally; 84 existing tests were filtered by -t intake027 (not product skips).",
}
(OUT / "probe-notes.json").write_text(json.dumps(probe_notes, ensure_ascii=False, indent=2) + "\n")

# applicability-controls.json
applicability = {
    "absent_consumers_and_bases": {
        "PR9181_gemini4_argon_carbon": {
            "files_checked": ["backend/internal/service/billing_service.go", "backend/resources/model-pricing/model_prices_and_context_window.json"],
            "present_in_pricing": False,
            "conclusion": "Tier 4 — unselected third-tier models from v0.2.22-23; zero local pricing consumers. If ever adopted later, use regular $4/$20/$0.20 rates.",
        },
        "PR9211_release_tools": {
            "path": ".github/release-tools/release_matrix.py",
            "exists": False,
            "conclusion": "Tier 4 — fork uses its own .github/workflows/release.yml and deploy/tests/release-tag-preflight-test.sh.",
        },
        "PR9135_cn_and_opencode_threshold_platforms": {
            "backend_AllowedSchedulingThresholdPlatforms": ["openai", "anthropic", "grok"],
            "frontend_SCHEDULING_THRESHOLD_PLATFORMS": ["openai", "anthropic", "grok"],
            "conclusion": "EditAccountModal already matches all 3 supported platforms locally; Kimi/Zhipu/MiniMax/OpenCode Go/Command Code do not exist here. Create-time override input is Tier 3.",
        },
        "PR9190_opencode_session_helpers": {
            "missing_symbols": ["resolveOpenCodeSessionID", "isolateOpenAIUpstreamSessionID", "openCodeInboundBodies"],
            "conclusion": "Tier 3 — optional vllm-router X-Session-ID header also lacks absent OpenCode session helpers.",
        },
        "PR9191_excluded_accounts_pg_sql": {
            "pg_only_constructs": ["pq.Array", "ANY($1)", "ILIKE ... ESCAPE"],
            "nobase_files": [
                "backend/internal/handler/gateway_systemone.go",
                "backend/internal/handler/gemini_cached_contents_handler.go",
                "backend/internal/pkg/typesafe/client.go",
                "backend/internal/service/content_moderation_engines.go",
                "backend/internal/service/content_moderation_image_safety.go",
                "backend/internal/service/content_moderation_typesafe.go",
            ],
            "conclusion": "Tier 3 — new risk-control feature with PG-only SQL and breaking non-rollback RPM/quota/slot semantics.",
        },
        "PR9195_multi_instance_snapshot_memo": {
            "missing_symbols": ["schedulerAccountMetaRevisionKeyForPlatform", "schedulerMetaPlatformChanged"],
            "nobase_files": ["backend/internal/repository/scheduler_cache_snapshot_memo_unit_test.go"],
            "conclusion": "Tier 3 — fork is single-node SQLite + in-process miniredis without multi-instance Redis replication/AOF amplification or platform-revision memo.",
        },
        "PR9200_codex_manifest_pinned_config": {
            "nobase_files": [
                "backend/internal/domain/codex_models_manifest_config.go",
                "backend/internal/service/group_codex_models_manifest.go",
                "frontend/src/components/admin/group/CodexManifestAccountsField.vue",
            ],
            "conclusion": "Tier 3 — new optional group toggle for hidden codex-auto-* modes; 6/13 files depend on unselected pinned-manifest config.",
        },
        "ce7940a90_already_on_deleted_file": {
            "path": "assets/partners/logos/NiuProxy.jpg",
            "local_exists": False,
            "explanation": "Reverse git apply --check on a file deletion (D) succeeds when the file is already absent; this does NOT mean upstream sponsors were merged.",
        },
    },
    "measured_minimal_prerequisites": {
        "F01_PR9194": "openai_call_output_probe.go is NOBASE; local handler/openai_page_context.go needs only ~25 lines for escape + agent function_call_output gate.",
        "F09_PR9160": "domain.LookupPlatform is absent; channel_handler.go already has platformToLiteLLMProvider and domain.DefaultAntigravityModelMapping exists.",
        "F11_PR9150": "withUpstreamRequestIdHeader is absent; CreateAccountModal.vue already has buildAntigravityExtra().",
        "S01_PR9198": "PluginTransportError is absent (no plugin system); omit plugin check while keeping GetBody/IsResponseCommitted/keepalive guards.",
        "S02_PR9199": "openai_codex_models_pinned.go is NOBASE and local struct is CodexModelsManifest; add upstreamETag population on OAuth fetch plus bounded ETag registry.",
        "S06_PR9205": "openai_quota_reset_credits.go differs by exactly 24 lines to parse internal credit IDs into AutoResetCandidates without exposing IDs in DTOs or adding auto-reset.",
    },
}
(OUT / "applicability-controls.json").write_text(json.dumps(applicability, ensure_ascii=False, indent=2) + "\n")

# openspec-tool-note.json
(OUT / "openspec-tool-note.json").write_text(json.dumps({
    "initial_command": "openspec validate ... --strict",
    "note": "openspec is not installed on global PATH; reusing the exact pre-existing pnpm-store @fission-ai/openspec 1.15.0 node entrypoint without installation or dependency changes.",
    "node_entrypoint": "/home/liang/.local/share/pnpm/store/v11/links/@fission-ai/openspec/1.15.0/8737b91070a30c3ccc2fcd2dfce283d25083304da6bc70291959da96e0188196/node_modules/@fission-ai/openspec/bin/openspec.js",
}, ensure_ascii=False, indent=2) + "\n")

# check-summary.json
b1 = json.loads((OUT / "baseline-consumers.json").read_text())
b2 = json.loads((OUT / "baseline-consumers-core.json").read_text())
bp = json.loads((OUT / "behaviour-probes-final.json").read_text())
fp = json.loads((OUT / "frontend-probes.json").read_text())
xi = json.loads((OUT / "ximage-feasibility.json").read_text())
prev = json.loads((OUT / "previous-implementation-hash-check.json").read_text())
check_summary = {
    "backend_baseline_4pkg": {"top_pass": b1["test_counts_top"]["pass"], "all_pass": b1["test_counts_all"]["pass"], "packages": 4, "exit_code": b1["exit_code"]},
    "backend_baseline_3pkg_targeted": {"top_pass": b2["test_counts_top"]["pass"], "all_pass": b2["test_counts_all"]["pass"], "packages": 3, "exit_code": b2["exit_code"]},
    "backend_baseline_combined": {
        "top_pass": b1["test_counts_top"]["pass"] + b2["test_counts_top"]["pass"],
        "all_pass": b1["test_counts_all"]["pass"] + b2["test_counts_all"]["pass"],
        "packages": 7,
    },
    "frontend_baseline": {"files": 5, "passed": 97, "skipped": 0, "exit_code": 0},
    "backend_probes_final": {
        "packages": 6,
        "top_fail": bp["test_counts_top"]["fail"],
        "top_pass": bp["test_counts_top"]["pass"],
        "all_fail": bp["test_counts_all"]["fail"],
        "all_pass": bp["test_counts_all"]["pass"],
        "exit_code": bp["exit_code"],
    },
    "frontend_probes": {"files": 4, "failed": 4, "filtered_out_by_t": 84, "exit_code": fp["exit_code"]},
    "ximage_feasibility": xi,
    "previous_v0226_impl_hashes": {"matched": prev["matched"], "total": prev["total"]},
}
(OUT / "check-summary.json").write_text(json.dumps(check_summary, ensure_ascii=False, indent=2) + "\n")

# Helper for A/C/X/N summary of a cluster
def cluster_axcn(prs):
    tot = collections.Counter()
    for pr in prs:
        st = STATS[pr]
        for k in ("ALREADY", "CLEAN", "CONFLICT", "NOBASE"):
            tot[k] += int(st[k])
    return f"{tot['ALREADY']}/{tot['CLEAN']}/{tot['CONFLICT']}/{tot['NOBASE']}"

def pr_labels(prs):
    return "、".join("#" + p[2:] for p in prs)

# ---- Generate PORTING-0.2.27.md ----
t1 = [c for c in CLUSTERS if c["tier"] == 1]
t2 = [c for c in CLUSTERS if c["tier"] == 2]
t1_tasks = 1 + len(t1) * 3 + 4
t2_tasks = 1 + len(t2) * 3 + 4

porting_lines = [
    "# 上游 v0.2.27 移植评估（2026-12-02）",
    "",
    f"**建议选择第一档 {len(t1)} 簇、第二档 {len(t2)} 簇，合计 23 个 PR 的选定内容；目前全部未实施。** 优先处理已有 Claude Code / Codex / Grok 的协议、安全脱敏、连接重置恢复、Codex 清单 ETag 与 WS 桥接内存上限，以及既有联网搜索模拟、Gemini/Antigravity 工具 Schema 与用户端竞态修复。两个批次分别为[第一档 {t1_tasks} 项未勾任务](../../openspec/changes/port-upstream-0.2.27-tier1/README.md)、[第二档 {t2_tasks} 项未勾任务](../../openspec/changes/port-upstream-0.2.27-tier2/README.md)，实施验收槽为空。",
    "",
    "官方最新正式 Release 为 **v0.2.27，2026-12-02 08:35:24 UTC / 16:35:24 上海时间发布**。完整原文、HTTP 头、整 PR 来源、失败探针、依赖可行性、局限与范围验证见[证据目录](./evidence-0.2.27/MANIFEST.md)。本轮为评估：仅新增评估文档、未实施规格与隔离测试证据，保留全部产品源码、版本、schema、依赖与历史内容；没有产品实施、提交、推送、发布、归档或业务实例操作。",
    "",
    "## 1. 基线与完整增量",
    "",
    "| 项目 | 冻结值 |",
    "|---|---|",
    f"| 当前 fork HEAD / 已发布版本 | `{BASE['fork_head']}` / `{BASE['version']}` |",
    f"| HEAD tree / real index tree | `{BASE['head_tree']}` / `{BASE['real_index_tree']}`（干净工作区） |",
    f"| Go / SQLite 最大迁移 / auth 快照 | `{BASE['go_version']} / {BASE['sqlite_max_migration']} / {BASE['auth_snapshot_version']}` |",
    f"| 上次评估 tag / 本次 tag commit | v0.2.26 `{BASE['refs']['v0.2.26']}` → v0.2.27 `{BASE['refs']['v0.2.27']}` |",
    f"| v0.2.27 annotated tag object | `{BASE['tag_objects']['v0.2.27']}` |",
    f"| 上次已观察 main / 本次 main | `f53641e53c8da5efd959595c1eac696bdc0a3a57` → `{BASE['refs']['upstream/main']}` |",
    f"| 完整窗口 | **{BASE['counts']['nonmerge']} 个非 merge，{BASE['counts']['prs']} 个整 PR + {BASE['counts']['direct']} 个直接提交**，无遗漏/重复覆盖 |",
    f"| 全部候选×文件状态 | **{BASE['counts']['files']} 条，A{BASE['counts']['states'].get('ALREADY',0)}/C{BASE['counts']['states'].get('CLEAN',0)}/X{BASE['counts']['states'].get('CONFLICT',0)}/N{BASE['counts']['states'].get('NOBASE',0)}**；净变化 {BASE['counts']['net_shortstat']} |",
    "| 四档候选 | 第一档 14 PR / 第二档 9 PR / 第三档 6 PR / 第四档 2 PR + 3 直接提交 |",
    f"| 新批次 | 第一档 {len(t1)} 簇 {t1_tasks} 任务；第二档 {len(t2)} 簇 {t2_tasks} 任务，**{t1_tasks + t2_tasks} 项全未勾选** |",
    f"| 既有活动 OpenSpec | {BASE['counts']['old_active_changes']} 份、{BASE['counts']['old_completed_tasks']} 项完成、{BASE['counts']['old_unchecked_tasks']} 项未完成；v0.2.26 实施 109/109 哈希全匹配 |",
    f"| 启动保护范围 | 干净工作区 {BASE['tracked_file_count']} 份 tracked 文件、0 份初始未跟踪 |",
    "| tag 后 main | `667902572`（PR #9162 `fix(scheduler): support opt-in group isolation in simple mode`，晚于 v0.2.27 发布），单列观察，不混入本轮批次 |",
    "",
    "当前 HEAD `2957b1d67`（已发布 v1.1.29）包含 v0.2.26 两档全部实现（109/109 实施文件哈希匹配）及模型广场人工参考价计费（`133adc011`），工作区初始完全干净。私有 index 由该干净 tree 生成，真实 index 不动。",
    "",
    "第一档：",
    "",
    "| 簇 | 选定行为 | 来源整 PR | A/C/X/N |",
    "|---|---|---|---|",
]
for c in t1:
    porting_lines.append(f"| {c['id']} | {c['title']} | {pr_labels(c['prs'])} | {cluster_axcn(c['prs'])} |")

porting_lines += [
    "",
    "第二档：",
    "",
    "| 簇 | 选定行为 | 来源整 PR | A/C/X/N |",
    "|---|---|---|---|",
]
for c in t2:
    porting_lines.append(f"| {c['id']} | {c['title']} | {pr_labels(c['prs'])} | {cluster_axcn(c['prs'])} |")

porting_lines += [
    "",
    "以上 A/C/X/N 按整 PR 候选×文件计数，混合 PR 只建议选定行为。完整 34 项决策和 patch 哈希见[decisions.md](./evidence-0.2.27/decisions.md)、[candidates.tsv](./evidence-0.2.27/candidates.tsv)。",
    "",
    "## 2. 方法、最小前置与迁移编号",
    "",
    "1. 本机直连 GitHub SSH 22 端口超时，通过临时只读参数 `git -c url.\"https://github.com/\".insteadOf=\"git@github.com:\" fetch upstream --tags --prune`（未修改 `.git/config`）同步上游 refs，并用官方 GitHub API `releases/latest`、`releases?per_page=10`、`branches/main` 与 `git ls-remote` 交叉冻结 tag 对象、peeled commit、发布时间与 main SHA。",
    "2. 从 v0.2.26 到 v0.2.27 枚举全部 46 个非 merge 与 34 个 first-parent，PR 严格取 `merge^1..merge` 完整 diff（使用锚定正则 `^Merge pull request #(\\d+)`），3 个直接提交独立保存；覆盖集合与 46 个非 merge 严格相等。",
    "3. 先对全部 204 条候选×文件做 `--reverse`，再做正向检查，均针对同一冻结私有 index 执行 `--cached --check`，不向任何工作树或真实 index 应用补丁。唯一的 `A1` 来自 `ce7940a90` 删除 `assets/partners/logos/NiuProxy.jpg`：该文件在本 fork 原本不存在，reverse 检查对缺失文件的删除返回退出 0，**不代表赞助商改动已合入**。",
    f"4. [1749 条新增调用扫描](./evidence-0.2.27/added-call-inventory.tsv)、[70 份 source 测试清单](./evidence-0.2.27/source-test-inventory.tsv)、[本地声明](./evidence-0.2.27/local-base-symbols.txt) 仅作索引，不冒称编译证明。所有缺基座/按需判断与实测最小前置（如 S06 仅缺 24 行解析、F01 仅需 ~25 行本地门禁）详见[applicability-controls.json](./evidence-0.2.27/applicability-controls.json)。",
    "5. 当前后端定向测试先真实 `go test -list` 再执行（清除本机代理环境变量并设 `NO_PROXY='*'`）；全仓 76 份 `_integration_test.go` 首行单列于[integration-build-tags.json](./evidence-0.2.27/integration-build-tags.json)，其中 53 份含 `postgres` 构建约束，不能当 SQLite 覆盖。",
    "6. 后端行为探针仅通过 `go test -overlay` 挂载虚拟 `*_test.go` 文件；前端探针通过 `run-frontend-probes.py` 短暂写入独立临时 spec 并在 `finally` 删除；`golang.org/x/image v0.45.0` 可行性仅在临时目录 `-modfile` 运行，产品磁盘文件与 `go.mod`/`go.sum` 未改动。",
    "7. tag 窗口内无任何 SQL 迁移、Ent schema 或前端 lockfile 净变化，仅 PR #9201 更新 `backend/go.mod`/`go.sum` 中的 `golang.org/x/image`。当前保留 VERSION `1.1.29`、Go `1.27.4`、SQLite `230` / auth `21`、Ent/Wire、固定配额窗口、独立账号成本、Fast 与 64MiB/40MiB/8MiB/120s 资源默认。",
    "",
    "## 3. 第一档：已确认且可小范围修复",
    "",
]

for c in t1:
    porting_lines += [
        f"### {c['id']} {c['title']}（{pr_labels(c['prs'])}）",
        "",
        f"- **依据**：{c['evidence']}",
        f"- **最小前置与实际消费者**：{c['prereq']}",
        f"- **Patch sites**：{c['patch_sites']}",
        f"- **行为**：{c['behavior']}",
        f"- **验收**：{c['acceptance']}",
        f"- **边界**：{c['boundary']}",
        "",
    ]

porting_lines += [
    "## 4. 第二档：值得移植，需组合状态/资源/前端/依赖验收",
    "",
]

for c in t2:
    porting_lines += [
        f"### {c['id']} {c['title']}（{pr_labels(c['prs'])}）",
        "",
        f"- **依据**：{c['evidence']}",
        f"- **最小前置与实际消费者**：{c['prereq']}",
        f"- **Patch sites**：{c['patch_sites']}",
        f"- **行为**：{c['behavior']}",
        f"- **验收**：{c['acceptance']}",
        f"- **边界**：{c['boundary']}",
        "",
    ]

porting_lines += [
    "## 5. 按需、排除与旧轮遗留",
    "",
    "### 5.1 本版未选内容与 tag 后观察",
    "",
    "| 范围 | 档位 | 当前判断与成本 |",
    "|---|---|---|",
    "| #9191 内容审计排除账户与同步快速路径 | 第三档 | 新增排除账户豁免与快速路径（51 文件 +3320/-237）；含 PG 专属 `pq.Array`/`ANY($1)`/`ILIKE` 需 SQLite 适配、6 份 NOBASE 文件，且破坏性改变审计时机（选号后拦截不回滚 RPM/额度/并发槽）。个人单节点默认未重度使用同步拦截，按需评估。 |",
    "| #9190 OpenAI API Key `openai_chat_session_id` | 第三档 | 面向自建 vllm-router 的可选 `X-Session-ID` 会话亲和头；另依赖本地未合的 `resolveOpenCodeSessionID`/`isolateOpenAIUpstreamSessionID` 链，按需决定。 |",
    "| #9200 Codex 分组保留隐藏自动模式开关 | 第三档 | 默认关闭的新开关（如 `codex-auto-review`）；6/13 文件依赖未选固定清单框架，且自动审查流量按对应模型计费。需要时可仅评估 `mergeConfiguredCodexModelsManifest` 最小选项。 |",
    "| #9135 创建弹窗自动停调阈值覆盖 UI | 第三档 | 实测本 fork 后端 `AllowedSchedulingThresholdPlatforms` 与前端 `SCHEDULING_THRESHOLD_PLATFORMS` 均仅含 `openai`/`anthropic`/`grok`（CN 平台/OpenCode Go/Command Code 全部缺席），编辑弹窗已完全对齐；仅剩创建时可选字段便利。 |",
    "| #9195 调度缓存写前 MGET 跳过未变化账号 | 第三档 | 服务于多实例共享 Redis 的 AOF/复制写放大优化，且另一半依赖本地不存在的平台修订号快照缓存（`NOBASE`）；单节点 miniredis 下反而多一次 MGET 与字符串比对，仅外接 AOF Redis 大号池按需先测收益。 |",
    "| #9204 Antigravity 转发地址与 429 冷却 Compose 文档 | 第三档 | 两环境变量（`GATEWAY_ANTIGRAVITY_FORWARD_BASE_URL`、`GATEWAY_ANTIGRAVITY_FALLBACK_COOLDOWN_SECONDS`）已在后端生效；本 fork 主用 `deploy/docker-compose.sqlite.yml` 与个人 SQLite 配置，需要通过 Compose 覆盖时按需补齐即可。 |",
    "| #9181 Gemini 4 Argon / Carbon 正式价 | 第四档 | 实测 `billing_service.go` 与 `model_prices_and_context_window.json` 均无这两个未选型号，本地零定价消费者。**提示**：若未来按需引入该两型号，必须直接使用 `$4/$20/$0.20` 正式价（Priority 1.8x），不可复用过期 `$2/$10/$0.10` 优惠价。 |",
    "| #9211 `.github/release-tools` 发版前 VERSION 校验 | 第四档 | 上游专属发版脚本（本地 `NOBASE`）；本 fork 已有独立 `.github/workflows/release.yml` 与 `deploy/tests/release-tag-preflight-test.sh`，且流程已强制先提交 VERSION 再打 tag。 |",
    "| `f53641e53` / `4f41f253f` / `ce7940a90` | 第四档 | 上游 VERSION 与赞助商 README/Logo 变更；本 fork 保持独立 1.1.x 版本线与 SQLite 独立 README。支付能力继续严格排除（本版无支付 PR）。 |",
    "| `667902572` PR #9162（tag 后 main） | 观察 | 晚于 v0.2.27 合并到上游 main：新增 `simple_mode.group_isolation`（默认 `false`）支持 Simple 模式按 API Key 分组隔离账号。与本 fork Simple 模式高度相关，单列观察，待下版或用户明确要求时再立项。 |",
    "",
    "### 5.2 历史遗留的当前状态",
    "",
    "以下按当前已发布 v1.1.29 / `2957b1d67` 消费者重述；历史报告的未实施措辞保留其当时时点，不覆盖后续实际完成状态。",
    "",
    "| 旧范围 | 当前状态与仍保留的边界 |",
    "|---|---|",
    "| v0.2.26 两档（F01–F12 / S01–S13） | `0ccd06ae0` 已全部完成（41/41 + 44/44）并随 v1.1.29 发布，109/109 实施文件哈希本轮全匹配。本轮 F01 泛化其 F01 `terminal_info`，S07 承接其 S07 惰性审核队列补齐 `Stop()`。 |",
    "| v0.2.26 按需尾项 | #9099 渠道实际响应模型、#9094 人工图片能力、#9093 raw `reasoning_content`、#8355 K3.1 Pro、#9076 思考摘要、#9064 账号错误趋势（需 SQLite 改写）、#8245 Antigravity 本地统计、#9069/#9118 代理账号数、#9088 出口 IP、#9042 用户名列、#9117 图片安全留证、#9005 等 5 项测试夹具维护仍按需；原生智谱/CommandCode/MCP 授权页/OpenCode 规范 UA/#8705 大请求优化仍第四档。 |",
    "| 历史 backlog & followup（#7001/#6929 等） | `89060f532` 与 `cf02799e8` 共 38 任务已完成，含 Token 全模型统计、native Gemini 200 Ops、非 GPT 生成身份、S3 加密沿用、属性清空与前端会话归属，不重开。 |",
    "| v0.2.25 两档与尾项 | `9fe9ef3d6` 完成 17 任务并随 v1.1.28 发布（脱敏、结构化错误、compact 防重与 Gorilla 维护）；#9052 身份变量与 #9008 名称备注同步仍第三档。 |",
    "| v0.2.24 两档与尾项 | 25 簇 89 任务已完成；#8794 compaction 5m、#8801 Exa、#8803 来源块、#8804 完整 ToolSearch、#8900 费用估算、#8902 刷新提示、#8976 复制模型 ID、Grok 3→5 图仍按需。 |",
    "| v0.2.22–23 两档、GPT-6.2、#8748/#6188 | 均已完成（含 SQLite 230 与 requested/effective effort）；Pro 200/500 放行、分组强制/渠道 Ultra Fast、Fable/Mythos 完整目录、Gemini 4 Argon/Carbon/Hydrogen（注意 #9181 正式价）、Qwen、Vertex us/eu、30m/12h 独立桶（需 schema）与 #8816/#8833/#8693 批处理/PG rollup 仍按需或无消费者。 |",
    "| v0.2.21 / v0.2.20 / Fast / TPS / Terra / Grok 诊断 | 均已完成；#8389 MCP、#8319/#8476 受限 admin Key、#8504 邮箱黑名单、#8462 尺寸路由、#8557 Image2.6、#8522 quota-summary、完整 ojson/COW 与原生 Kimi 仍按需或排除；保留 64MiB 请求体预算，拒绝动态最低 1GiB 预算。 |",
    "| v0.2.19 及更早遗留 | 两档、SQLite 后台任务、个人特性（含 Web Search 模拟，本轮 F07 维护）与 v0.2.0/v0.2.5 尾项均已完成；完整 `model_allowlist`/pinned/live、原生 OpenCode/CommandCode、插件/视频/多实例备份、跨节点抢占/租约、动态长上下文档位与独立 effort 倍率仍按需或不需要；WS 默认倍率 1.0 与 SQLite 227/固定窗口语义保留。 |",
    "",
    "本轮未将任何旧第三/第四档项静默升档；21 份既有活动变更（579 项已完成、0 项未完成）及全部冻结历史证据保持完整。",
    "",
    "## 6. 已具备、缺基座与来源反例",
    "",
    "- **`ce7940a90` 的 `ALREADY` 是删除缺失文件的假阳性**：`git apply --reverse --check` 对 `deleted file mode` 在文件已不存在时退出 0；必须结合文件存在性与变更类型核验，不能将赞助商提交误报为已合并。",
    "- **#9135 平台漂移在本 fork 不存在**：上游因为新增 Kimi/智谱/MiniMax/OpenCode Go/Command Code 才导致 `EditAccountModal` 与 `SCHEDULING_THRESHOLD_PLATFORMS` 脱节；本 fork 两端白名单均仅含 `openai`/`anthropic`/`grok`，编辑弹窗已完全一致。",
    "- **#9181 的破坏性涨价在本 fork 无消费者**：不能仅因发布说明列为“破坏性变更”就盲目移植；实测两个 Gemini 4 型号均不在本 fork 计费目录中。",
    "- **#9205 并非“缺自动重置大底座”**：实测 `openai_quota_reset_credits.go` 仅差 24 行内部 ID 解析，完全可以在不引入自动重置后台服务、不扩大 DTO 暴露面的前提下修复现有手动 `ResetCredit`。",
    "- **#9199 与 #9160/#9150/#9198 均含局部 NOBASE/缺符号但消费者真实存在**：分别剔除固定清单文件、`domain.LookupPlatform`、`withUpstreamRequestIdHeader`、`PluginTransportError` 后即可干净适配本地既有路径。",
    "- **#9203 的 512 MiB 进程上限不能照搬到 1C1G**：单连接 64 MiB + 进程 512 MiB 是多核大内存默认，落地 S03 时必须按 1C1G 单节点约束核算并与现有 64MiB/40MiB/8MiB 默认对齐。",
    "",
    "## 7. 建议落地顺序",
    "",
    "1. **F01–F06（核心 Codex / Claude Code / Grok 协议与安全）**：先落 agent 上下文泛化、WS 字符串 `input`、Responses→Anthropic `max_tokens` 抬高、`misalignment` 全出口剥离、Grok 调度 tier 投影与 `alpha/search` 400 换号；优先确认 F03 `max_tokens` 抬高与 F04 6 条出口全覆盖。",
    "2. **F07–F12（既有搜索模拟、Gemini/Antigravity 工具与管理端修补）**：完成 Tavily Bearer 与测试错误透传、Vertex 工具 Schema 白名单、Antigravity 渠道同步补齐 Gemini、Codex `config.toml`、RT 导入选项与 Excel 数值图片费用导出。",
    "3. **S01–S04（网关弹性、Codex ETag、WS 历史预算与 Retry-After）**：集中联调真实 TCP HTTP/SSE/WS 重置、ETag 改写、1C1G 桥接内存上限与全池冷却 `Retry-After`，同步验证 `-race` 与计费不重复。",
    "4. **S05–S09（Antigravity 前缀缓存、重置卡、审核 Stop、用户页竞态与 `x/image` CVE）**：独立验证 S05 cache_read 计费构成变化、S06 24 行前置与不泄露卡 ID、S07 审核 worker 停机 `-race`、S08 浏览器竞态与 S09 仅单模块 MVS 升级。完成门禁后再勾任务并填写真实实施 SHA 与哈希。",
    "",
    "## 8. 本轮实际验证及局限",
    "",
    "| 检查 | 实际结果与边界 |",
    "|---|---|",
    "| 官方来源 / Git | GitHub API `releases/latest`、`releases?per_page=10`、`branches/main` 与 `git ls-remote`（HTTPS 临时覆盖）交叉确认 v0.2.27 与 `667902572`；31 整 PR + 3 直接提交严格覆盖 46 非 merge，204 条先反后正。 |",
    f"| 当前 backend 基线 | 7 包真实 `go test -list` 后执行（清除本机代理）：4 整包 {b1['test_counts_top']['pass']} 顶层/{b1['test_counts_all']['pass']} 含子例 + 3 核心包定向 {b2['test_counts_top']['pass']} 顶层/{b2['test_counts_all']['pass']} 含子例，合计 **{check_summary['backend_baseline_combined']['top_pass']} 顶层 / {check_summary['backend_baseline_combined']['all_pass']} 含子例通过，0 跳过**。不是全仓 55 包 unit/race 验收。 |",
    "| 当前 frontend 基线 | **5 文件 97 测试通过，0 跳过**；保留 pnpm11 配置提示与既有 Browserslist 提示。 |",
    f"| backend 行为探针 | 6 包仅通过 `-overlay` 增加虚拟测试，修正 3 处初始夹具（原日志/源码另存 `probe-notes.json`）后最终 **{bp['test_counts_top']['fail']} 项预期顶层失败 / {bp['test_counts_top']['pass']} 项负对照顶层通过**（含子例 {bp['test_counts_all']['fail']} 失败 / {bp['test_counts_all']['pass']} 通过），无编译失败、无 panic。 |",
    "| frontend 行为探针 | **4 文件 4 项预期失败**（84 项由 `-t intake027` 过滤未执行，非产品 skip）；临时独立 spec 文件已在 `finally` 全部删除，源码保存于 `probes/`。 |",
    "| `x/image v0.45.0` 可行性 | 临时 `-modfile` 验证 MVS 仅变更 `golang.org/x/image v0.41.0→v0.45.0`；`./internal/service` 头像/用户定向测试与 `golang.org/x/image/draw` 包测试均退出 0。未修改仓库 `go.mod`/`go.sum`，不代表升级已完成。 |",
    f"| 旧实施与保护 | v0.2.26 实施 **{prev['matched']}/{prev['total']} 哈希全匹配**；旧 {BASE['counts']['old_active_changes']} 份活动变更 / {BASE['counts']['old_completed_tasks']} 已完成任务与 {BASE['tracked_file_count']} 份初始 tracked 文件（除 `AGENTS.md` 与 `docs/upstream-sync/README.md`）完整受保护。 |",
    "| 文档与 OpenSpec | 两批新提案均通过 `openspec validate --strict`，{t1_tasks}/{t2_tasks} 任务全未勾选，实施验收槽全空，本地链接与来源哈希由 `validate-intake.py` 校验。 |",
    "",
    "本轮未执行全仓 55 包 backend unit/race/embed/lint、前端全量 typecheck/lint/build、真实浏览器交互、1C1G 容器内存压测或真实上游供应商调用；F02/S01/S03/S06 等部分仍以静态可达链 + 未来实施动态验收为主，不将探针失败数充作逐簇全链路复现，也不将隔离可行性充作实施完成。",
    "",
    "## 9. 本轮通用教训",
    "",
    "- `git apply --reverse --check` 对删除本地原本不存在文件的补丁会返回退出 0（`ALREADY`）；审查时必须核对变更类型 `D` 与本地文件是否存在，避免误判已合并。",
    "- 行为探针出现预期外失败必须逐条读原始失败信息：例如 `claude-opus-5-5` 走 `adaptive` thinking 而非 `enabled` 固定预算，`json.Marshal` 会把 `<>` 转义为 `\\u003c/\\u003e`；先纠正夹具并保留首轮记录，不能凭“失败总数”蒙混过关。",
    "- 发布说明里的“破坏性变更”不一定命中本 fork（如 #9181 针对未选的 Gemini 4 Argon/Carbon），而未标为高危的依赖 PR（如 #9201 `x/image` CVE）反而直接命中本地头像处理路径，必须逐消费者核验。",
    "- 看似依赖大型未选系统的补丁应量化最小前置：#9205 手动选最早重置卡仅缺 24 行内部 ID 解析，完全不必引入自动重置体系；相反 #9135 在本 fork 缺全部新增平台，编辑端并无漂移。",
    "- 多核大内存上游的内存上限默认（如 #9203 进程 512 MiB）不能直接套用于 1C1G 个人实例，须在第二档设计中显式要求与现有 64MiB/40MiB/8MiB 预算协调实测。",
    "",
]
(ROOT / "docs/upstream-sync/PORTING-0.2.27.md").write_text("\n".join(porting_lines))

# ---- Generate OpenSpec Tier 1 and Tier 2 ----
def render_openspec(tier, items, task_count):
    slug = f"port-upstream-0.2.27-tier{tier}"
    d = ROOT / "openspec/changes" / slug
    d.mkdir(parents=True, exist_ok=True)
    specs_dir = d / "specs"
    if specs_dir.exists():
        for p in specs_dir.rglob("*"):
            if p.is_file():
                p.unlink()

    tier_label = "第1档：已有路径小范围维护" if tier == 1 else "第2档：弹性、资源、前端竞态与安全依赖维护"
    tier_prs = sorted({pr for c in items for pr in c["prs"]})

    # README.md
    readme = [
        f"# v0.2.27 {tier_label}",
        "",
        f"**状态：仅完成评估与规格，尚未实施（0/{task_count}）。** [验收模板（空槽）](verification.md)。",
        "",
        "[评估与唯一 patch sites](../../../docs/upstream-sync/PORTING-0.2.27.md) / [完整来源证据](../../../docs/upstream-sync/evidence-0.2.27/MANIFEST.md) / [proposal](proposal.md) / [冻结 source-baseline](source-baseline.md) / [source-feature-map](source-feature-map.md) / [design](design.md) / [tasks](tasks.md)。",
        "",
        "| 簇 | 行为 | 来源 |",
        "|---|---|---|",
    ]
    for c in items:
        readme.append(f"| {c['id']} | {c['title']} | {pr_labels(c['prs'])} |")
    readme += [
        "",
        f"当前评估基于干净基线 `{BASE['fork_head']}`（tree `{BASE['head_tree']}`），VERSION `{BASE['version']}` / Go `{BASE['go_version']}` / SQLite `{BASE['sqlite_max_migration']}` / auth `{BASE['auth_snapshot_version']}`。评估期基线测试、期望失败探针与依赖可行性均保存于评估证据目录，不当作本批实施验收。未来实施须另行记录真实起点，不得回写来源 SHA 或整 PR 哈希。",
        "",
        f"保留已有 {BASE['counts']['old_active_changes']} 份活动变更 / {BASE['counts']['old_completed_tasks']} 已完成任务、v0.2.26 全部实现及冻结历史；支付、第三/第四档未选能力、tag 后 PR #9162、版本发布/归档或业务实例操作均不在本批范围。",
        "",
    ]
    (d / "README.md").write_text("\n".join(readme))

    # proposal.md
    why_list = "；".join(f"{c['id']} {c['title']}" for c in items)
    impact_extra = "保持 VERSION 1.1.29、Go 1.27.4、SQLite 230/auth 21、依赖及既有 64MiB/40MiB/8MiB/120s 默认。" if tier == 1 else "保持 VERSION 1.1.29、Go 1.27.4、SQLite 230/auth 21、Ent/Wire 及既有 64MiB/40MiB/8MiB/120s 默认（S03 进程级桥接历史上限须按 1C1G 实测核算；S09 仅升级 golang.org/x/image 至 v0.45.0，零其它模块变化；S04 新增 gateway.retry_after_max_seconds 默认 300）。"
    proposal = [
        "# Why",
        "",
        f"当前已有网关与单节点管理消费者存在已确认缺口；完整依据和失败控制见[本轮评估](../../../docs/upstream-sync/PORTING-0.2.27.md)。本批选择：{why_list}。第{tier}档判定不意味着整 PR 全部行为或缺失平台都获选。",
        "",
        "# What Changes",
        "",
        f"仅维护下列已有合同，逐簇行为和场景在 specs 中定义，patch sites 只在评估文档。新增 {task_count} 项实施任务全部保持未勾选，尚未写入产品。",
        "",
        "| 簇 | 行为 | 来源 |",
        "|---|---|---|",
    ]
    for c in items:
        proposal.append(f"| {c['id']} | {c['title']} | {pr_labels(c['prs'])} |")
    proposal += [
        "",
        "# Impact",
        "",
        f"保留 SQLite-only/miniredis/simple、固定 quota 窗口、usage dedup、独立用户费/账号成本、Fast、模型广场人工参考价与 requested/effective 日志；{impact_extra}按实际影响执行 backend/前端、真实 HTTP/SSE/WS/SQLite/miniredis、`-race` 与浏览器验收。",
        "",
        "# Non-goals",
        "",
        "第三/第四档未获选功能（#9191 排除账户/快速路径、#9190 vllm-router session ID、#9200 隐藏自动模式、#9135 创建阈值 UI、#9195 多实例写跳过、#9204 Compose 文档、#9181 缺失 Gemini 4 定价、#9211 上游发版脚本）、支付、tag 后 main 的 PR #9162、上游 VERSION、发布/推送/归档或业务实例操作均不在本批范围。",
        "",
    ]
    (d / "proposal.md").write_text("\n".join(proposal))

    # source-baseline.md (frozen)
    sb = [
        "# Source Baseline（冻结，实施不得回写）",
        "",
        "日期 2026-12-02；这是评估来源，不是实际实施起点。",
        "",
        "| 项目 | 冻结值 |",
        "|---|---|",
        f"| fork HEAD / tree | `{BASE['fork_head']}` / `{BASE['head_tree']}` |",
        f"| real index / snapshot tree | `{BASE['real_index_tree']}` / `{BASE['snapshot_tree']}`（干净工作区） |",
        f"| VERSION / Go / SQLite / auth snapshot | `{BASE['version']} / {BASE['go_version']} / {BASE['sqlite_max_migration']} / {BASE['auth_snapshot_version']}` |",
        f"| 来源 tag commit / tag object | `{BASE['refs']['v0.2.27']}` / `{BASE['tag_objects']['v0.2.27']}` |",
        f"| 上次 tag / 本次 upstream main | `{BASE['refs']['v0.2.26']}` / `{BASE['refs']['upstream/main']}` |",
        f"| 全库存 | {BASE['counts']['nonmerge']} 非 merge，{BASE['counts']['prs']} 整 PR + {BASE['counts']['direct']} 直接提交；{BASE['counts']['files']} 文件态 A{BASE['counts']['states'].get('ALREADY',0)}/C{BASE['counts']['states'].get('CLEAN',0)}/X{BASE['counts']['states'].get('CONFLICT',0)}/N{BASE['counts']['states'].get('NOBASE',0)}，全部先反后正 |",
        f"| 初始保护 | {BASE['tracked_file_count']} tracked、0 初始未跟踪；{BASE['counts']['old_active_changes']} 活动 change / {BASE['counts']['old_completed_tasks']} 完成任务 |",
        "",
        "| 本批完整 PR | merge / first parent | 完整 patch SHA256 |",
        "|---|---|---|",
    ]
    for pr in tier_prs:
        row = CANDIDATES[pr]
        sb.append(f"| #{pr[2:]} | `{row['sha']}` / `{row['parent1']}` | `{row['patch_sha256']}` |")
    sb += [
        "",
        "完整 patch 见[来源目录](../../../docs/upstream-sync/evidence-0.2.27/patches)，全部候选见[candidates.tsv](../../../docs/upstream-sync/evidence-0.2.27/candidates.tsv)。整 PR 只定义审查范围，选定内容以 source-feature-map 为准；CLEAN 不证明可编译，隔离可行性不等于已经实施。",
        "",
    ]
    (d / "source-baseline.md").write_text("\n".join(sb))

    # source-feature-map.md (frozen)
    sfm = [
        "# Source Feature Map",
        "",
        "只选择下述行为；来源冻结，实施过程不得回写来源版本或整 PR 哈希。",
        "",
        "| 簇 / 完整 PR | 选定行为 | 边界与未选内容 | 验收合同 |",
        "|---|---|---|---|",
    ]
    for c in items:
        sfm.append(f"| {c['id']} / {pr_labels(c['prs'])} | {c['behavior']} | {c['boundary']} | {c['acceptance']} |")
    sfm.append("")
    (d / "source-feature-map.md").write_text("\n".join(sfm))

    # design.md
    des = [
        "# Context",
        "",
        f"实际评估 HEAD `{BASE['fork_head']}`（v1.1.29）已有 {BASE['counts']['old_active_changes']} 份活动变更 / {BASE['counts']['old_completed_tasks']} 项完成任务与干净工作区。当前提案未实施；新 {task_count} 项任务全未完成，实际实施起点另填 verification。",
        "",
        "# Decisions",
        "",
    ]
    for c in items:
        des += [
            f"## {c['id']} {c['title']}",
            "",
            c["behavior"],
            "",
            f"最小前置：{c['prereq']}",
            "",
            f"边界约束：{c['boundary']}",
            "",
        ]
    (d / "design.md").write_text("\n".join(des))

    # tasks.md (ALL unchecked)
    tasks = [
        "# Tasks（尚未实施，全部未勾选）",
        "",
        "## 1. 冻结真实实施起点",
        "",
        "- [ ] 1.1 核对真实 HEAD/工作区、来源与旧任务/历史保护，保存实施初始哈希；不回写 source-baseline。",
        "",
    ]
    for idx, c in enumerate(items, start=2):
        tasks += [
            f"## {idx}. {c['id']} {c['title']}",
            "",
            f"- [ ] {idx}.1 在实际实施基线重放目标与正常对照，确认本地消费者及当前行为。",
            f"- [ ] {idx}.2 实现本簇行为并守住 source-feature-map 边界：{c['behavior']}",
            f"- [ ] {idx}.3 完成场景验收并保存真实失败/通过证据：{c['acceptance']}",
            "",
        ]
    last = len(items) + 2
    tasks += [
        f"## {last}. 组合验收与记录",
        "",
        f"- [ ] {last}.1 完成 backend unit/build/lint、相关 `-race`、实际 HTTP/SSE/WS、SQLite/miniredis 及固定 quota/dedup/独立成本组合控制。",
        f"- [ ] {last}.2 按前端实际影响完成 unit/typecheck/lint:check/build 及桌面/移动浏览器；若无前端改动则记录明确 N/A 依据。",
        f"- [ ] {last}.3 核对 VERSION/依赖/schema/Ent/Wire/资源默认及旧 {BASE['counts']['old_active_changes']} 变更 {BASE['counts']['old_completed_tasks']} 任务/冻结历史保护。",
        f"- [ ] {last}.4 完成严格 OpenSpec、verification 中的真实实施 SHA/命令/计数/失败边界与最终文件哈希，仅在工作实际完成后勾选。",
        "",
    ]
    (d / "tasks.md").write_text("\n".join(tasks))

    # verification.md (ALL empty evidence slots!)
    ver = [
        "# Verification（尚未实施，证据槽为空）",
        "",
        "完成实施前不得填写本表，也不得把评估期基线测试、失败探针或隔离可行性填入实施验收槽。",
        "",
        "| 字段 | 实际证据 |",
        "|---|---|",
        "| 实际实施起点 HEAD 与工作区 | |",
        "| 最终源与测试哈希 | |",
        "| 后端 unit/build/lint/race | |",
        "| 实际 HTTP/SSE/WS/SQLite/miniredis | |",
        "| 固定 quota、dedup、独立用户费和账号成本 | |",
        "| 前端与浏览器 | |",
        "| 依赖与 1C1G 资源核验 | |",
        "| 版本、schema、生成代码与旧 OpenSpec 保护 | |",
        "| 原始失败、过程失败和最终通过 | |",
        "| 严格 OpenSpec 与最终提交/范围复验 | |",
        "",
        "| 簇 | 实际验收与证据 |",
        "|---|---|",
    ]
    for c in items:
        ver.append(f"| {c['id']} {c['title']} | |")
    ver.append("")
    (d / "verification.md").write_text("\n".join(ver))

    # specs/<capability>/spec.md grouped by capability
    by_cap = collections.defaultdict(list)
    for c in items:
        by_cap[c["capability"]].append(c)
    for cap, cap_items in by_cap.items():
        cap_dir = specs_dir / cap
        cap_dir.mkdir(parents=True, exist_ok=True)
        lines = ["## ADDED Requirements", ""]
        for c in cap_items:
            lines += [
                f"### Requirement: v0.2.27 {c['id']} {c['title']}",
                "",
                c["behavior"],
                "",
                f"#### Scenario: {c['id']} 现有消费者触发目标行为",
                "",
                "- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化",
                f"- **THEN** {c['behavior']}",
                "",
                f"#### Scenario: {c['id']} 边界与正常对照保持",
                "",
                "- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界",
                f"- **THEN** {c['acceptance']}",
                f"- **AND** {c['boundary']}",
                "",
            ]
        (cap_dir / "spec.md").write_text("\n".join(lines))

render_openspec(1, t1, t1_tasks)
render_openspec(2, t2, t2_tasks)

# ---- Generate MANIFEST.md ----
manifest = [
    "# v0.2.27 评估证据（2026-12-02）",
    "",
    "主结论及唯一 patch sites 在[PORTING-0.2.27.md](../PORTING-0.2.27.md)。本目录分开保存当前基线、期望失败、正常对照、依赖隔离可行性及未来实施验收；**没有产品移植**。两份新 OpenSpec 为第一档 12 簇 41 项、第二档 9 簇 32 项，全部未勾选，实施 verification 为空。",
    "",
    "## 来源与实际基线",
    "",
    "| 证据 | 内容与边界 |",
    "|---|---|",
    f"| [initial-facts.json](initial-facts.json) / [初始全文件哈希 gzip](protected-initial-hashes.json.gz) | HEAD `{BASE['fork_head'][:9]}`、VERSION `{BASE['version']}`、Go `{BASE['go_version']}`、SQLite `{BASE['sqlite_max_migration']}`、auth `{BASE['auth_snapshot_version']}`；干净工作区 `{BASE['tracked_file_count']}` tracked、0 未跟踪。 |",
    "| [latest-release.json](latest-release.json) / [HTTP 头](latest-release.json.headers) / [releases.json](releases.json) / [selected-releases.json](selected-releases.json) | 官方 latest 与最近 10 个 Release 原文，最新 v0.2.27 于 2026-12-02 08:35:24Z 发布。 |",
    "| [main.json](main.json) / [HTTP 头](main.json.headers) / [git-checks.json](git-checks.json) | 官方 main 与 `git ls-remote`（HTTPS 临时覆盖，SSH 22 超时记录）交叉确认 `667902572`；tag peeled `4f41f253f` 与 annotated 对象 `bf6ede462` 分列。 |",
    "| [latest-recheck.json](latest-recheck.json) / [最终 Release](latest-recheck-release.json) / [最终 main](latest-recheck-main.json) | 完成前再次查询官方 API 与远端 refs，确认 release 身份与 main 状态。 |",
    "| [baseline.json](baseline.json) / [initial-status.txt](initial-status.txt) | fork HEAD/tree、真实 index、两个上游 tag 与本地 v1.1.29 对象、全量统计。 |",
    "| [commits.tsv](commits.tsv) / [candidates.tsv](candidates.tsv) / [patches 目录](patches) | 46 非 merge 严格由 31 整 PR 与 3 直接提交覆盖；34 候选唯一，无遗漏重叠，完整 patch 与 SHA256 冻结。 |",
    "| [files.tsv](files.tsv) / [candidate-stats.tsv](candidate-stats.tsv) | 全 204 条对同一私有 index 先 reverse 再 forward，仅 check，A1/C111/X67/N25；其中 A1 为删除本地不存在文件的假阳性。 |",
    "| [post-release-commits.txt](post-release-commits.txt) / [依赖与迁移 diff](dependency-and-migration-diff.txt) | tag 后 main 含 PR #9162（Simple 模式按组隔离，单列观察）；tag 窗口无迁移/前端依赖变化，仅 PR #9201 变更 `backend/go.mod`/`go.sum`。 |",
    "",
    "## 判断、前置与反例",
    "",
    "- [完整 34 项决策](decisions.md) / [classification.json](classification.json)：第一档 14 PR、第二档 9 PR、第三档 6 PR、第四档 2 PR + 3 直接提交。混合 PR 不授权全部来源行为。",
    "- [review.json](review.json)：21 簇逐一保存真实消费者、最小前置、证据强度、patch sites、行为、验收及未选边界。F02/S01/S03/S06 等仍含静态可达证据，不冒称全动态复现。",
    "- [新增调用扫描](added-call-inventory.tsv) / [hunks](hunks.tsv) / [source 测试清单](source-test-inventory.tsv)：1749 条调用索引与 70 份来源测试文件，不证明直接可编译。",
    "- [本地声明](local-base-symbols.txt) / [负向与最小前置控制](applicability-controls.json)：逐符号确认缺 Gemini 4 Argon/Carbon 定价、缺 `.github/release-tools`、缺 CN/OpenCode 停调平台、缺 multi-instance 平台修订号缓存及 S06 仅缺 24 行前置等事实。",
    "- [integration 首行](integration-build-tags.json)：76 文件，其中 53 份含 `postgres` 构建约束，非 SQLite 覆盖。",
    "- [旧 21 活动变更](older-active-changes.json) / [前轮 109 哈希核对](previous-implementation-hash-check.json)：579 项完成 / 0 项未完成；v0.2.26 全部 109 份实施文件哈希 100% 匹配。",
    "",
    "## 当前基线、期望失败与依赖可行性",
    "",
    "| 检查 | 实际结果与证据 |",
    "|---|---|",
    "| [backend test-list](baseline-test-list.json) / [完整 log](baseline-test-list.log) | 7 个受影响包真实 `go test -list`。 |",
    f"| [backend 4 整包基线](baseline-consumers.json) / [log](baseline-consumers.log) | `apicompat`/`antigravity`/`websearch`/`handler/admin` **{b1['test_counts_top']['pass']} 顶层 / {b1['test_counts_all']['pass']} 含子例通过，0 跳过**。 |",
    f"| [backend 3 核心包定向](baseline-consumers-core.json) / [log](baseline-consumers-core.log) | `handler`/`repository`/`service` **{b2['test_counts_top']['pass']} 顶层 / {b2['test_counts_all']['pass']} 含子例通过，0 跳过**；合计 7 包 {check_summary['backend_baseline_combined']['top_pass']} 顶层 / {check_summary['backend_baseline_combined']['all_pass']} 含子例通过。 |",
    "| [frontend 当前基线](baseline-frontend.json) / [log](baseline-frontend.log) | 5 文件 97 项通过，0 跳过；保留 pnpm11/Browserslist 提示。 |",
    f"| [最终 backend 探针](behaviour-probes-final.json) / [log](behaviour-probes-final.log) | 6 包编译无错无 panic：**{bp['test_counts_top']['fail']} 项预期顶层失败 / {bp['test_counts_top']['pass']} 项负对照顶层通过**（含子例 {bp['test_counts_all']['fail']} 失败 / {bp['test_counts_all']['pass']} 通过）。 |",
    "| [首轮 backend 探针](behaviour-probes.json) / [说明](probe-notes.json) | 保留首轮 `websearch` const 赋值编译错误、`claude-opus-5-5` adaptive 分支与 HTML 转义夹具记录及修正说明。 |",
    "| [frontend 探针](frontend-probes.json) / [log](frontend-probes.log) | 4 文件 4 项预期失败（84 项由 `-t intake027` 过滤，非 skip）；临时文件已由 `run-frontend-probes.py` 在 `finally` 删除，源码留存 `probes/`。 |",
    "| [x/image v0.45.0 隔离可行性](ximage-feasibility.json) / [service log](ximage-feasibility.log) / [draw log](ximage-draw-test.log) | 临时 `-modfile` 实测 MVS 仅变更 `golang.org/x/image v0.41.0→v0.45.0`，service 头像测试与 `golang.org/x/image/draw` 均退出 0；仓库 `go.mod`/`go.sum` 未改动。 |",
    "| [汇总](check-summary.json) | 统一记录全部基线、探针与可行性指标。 |",
    "",
    "## 校验与范围保护",
    "",
    "- [collect-intake.py](collect-intake.py) / [run-check.py](run-check.py) / [run-frontend-probes.py](run-frontend-probes.py) / [render-report.py](render-report.py)：可审计只读评估脚本，实施阶段不得重跑改写冻结 `source-baseline.md` / `source-feature-map.md`。",
    "- [OpenSpec 工具说明](openspec-tool-note.json) / [tier1 严格校验](openspec-tier1.json) / [tier2 严格校验](openspec-tier2.json)：复用本机已有 pnpm-store OpenSpec 1.15.0，无新安装。",
    "- [validate-intake.py](validate-intake.py) / [document-validation.json](document-validation.json) / [source-freeze.json](source-freeze.json) / [artifacts.json](artifacts.json)：校验全覆盖、整 PR 哈希、链接、严格 OpenSpec、73 未勾任务、全空验收槽、HEAD/index 与全部受保护原文件。",
    "",
]
(OUT / "MANIFEST.md").write_text("\n".join(manifest))
print("Rendered PORTING-0.2.27.md, evidence metadata, MANIFEST.md, and Tier 1/2 OpenSpec changes cleanly!")
print(f"Tier 1: {len(t1)} clusters, {t1_tasks} tasks; Tier 2: {len(t2)} clusters, {t2_tasks} tasks.")

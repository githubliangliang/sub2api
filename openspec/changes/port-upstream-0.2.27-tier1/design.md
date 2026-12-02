# Context

实际评估 HEAD `2957b1d670c0d8fbe323fd90e6b685d5b685449f`（v1.1.29）已有 21 份活动变更 / 579 项完成任务与干净工作区。当前提案未实施；新 41 项任务全未完成，实际实施起点另填 verification。

# Decisions

## F01 Codex 任意 agent 命名空间独立上下文归一化

任意无 call_id 的 agent 命名空间独立 function_call_output 上下文 SHALL 转为保留原文的非可信 user 上下文消息，已知名称保留原有格式校验，未知名称仅在匹配安全标签正则时嵌入标签名否则回落 agent_context。

最小前置：openai_page_context.go 与 HTTP/WS 预处理入口均存在；来源新增的 openai_call_output_probe.go 在本地 NOBASE，仅需在 handler 本地实现 ~25 行轻量门禁（检测 \u 转义及无 call_id 的 agent function_call_output），无需引入整套零拷贝框架。

边界约束：不引入来源 openai_call_output_probe.go 整套零拷贝基础；不放宽普通未知 function_call_output 校验，不改变 developer/system 权限边界。

## F02 Codex WS 入站字符串 input 归一化为列表

发往 Codex 原生上游 WS 的 response.create 载荷若 input 为字符串 SHALL 仅对上游副本转为与 HTTP 路径一致的列表形式（非空字符串转单条 user message，空白转 []），会话内保留的原始客户端载荷不变。

最小前置：account.UsesOpenAICodexProtocol()（account.go:1393）及 ProxyResponsesWebSocketFromClient 的 sendAndRelay 均在本地存在；新增小 helper 独立无外部依赖。

边界约束：仅改发往 Codex 上游的载荷副本，不得破坏客户端历史前缀匹配、stripMappedGPT55LiteMetadata 或重复字段校验。

## F03 Responses 转 Anthropic 时确保 max_tokens 大于 thinking 预算

Responses 转 Anthropic 在 thinking.type 为 enabled 且 max_tokens 不大于 positive budget_tokens 时 SHALL 自动抬高 max_tokens 至 budget_tokens + 1000。

最小前置：ResponsesToAnthropicRequest 与 defaultThinkingBudget 均存在，文件 CLEAN 可直接对应；不新增配置或平台。

边界约束：可见行为变更：未指定 max_output_tokens 且启用高预算 thinking 时 max_tokens 自动抬高；不改变 adaptive 思考模型或已有 min_output_tokens 策略。

## F04 客户端可见 failed/error 事件剥离 misalignment 安全审查详情

面向客户端的 response.failed、error 事件及非流式 failed Responses JSON SHALL 剥离 error.misalignment 与 response.error.misalignment，保留稳定的 status/code/message；不含关键字时零分配原样返回。

最小前置：sanitizeOpenAIResponseFailedEventForClient、sanitizeOpenAICapacityShedErrorCodeForClient 及全部 5 条 HTTP/SSE/WS 出口均在本地存在。

边界约束：仅剥离 misalignment 安全审查详情，不改变上游审计/风控内部日志、现有凭据/host 脱敏或管理员错误透传规则边界。

## F05 Grok OAuth 调度元数据投影保留 subscription_tier

Grok OAuth 账号写入调度元数据投影时 SHALL 保留按 live JWT 优先、credentials.subscription_tier 兜底解析出的 subscription_tier，同时绝不复制 access_token 等敏感凭据。

最小前置：account.IsGrokOAuth()、xai.SubscriptionTierFromJWT() 与 buildSchedulerMetadataAccount 均在本地存在。

边界约束：保留 v0.2.24 S13 的调度投影边界（省略 Group 关联对象与敏感凭据），不改变 Grok 定价或计费口径。

## F06 Codex 独立搜索 alpha/search 的 API Key 400 换号

API Key 账号访问独立 alpha/search 返回非请求级（非 cyber_policy 且非上下文超限）HTTP 400 时 SHALL 触发换号且不惩罚账号健康，全部耗尽时透传最后一次上游响应且不计费。

最小前置：AlphaSearch、ForwardAlphaSearch、detectOpenAICyberPolicy、isOpenAIContextWindowError 与 handleFailoverExhausted 均在本地存在。

边界约束：不扩大到普通 Responses/Chat 400 全局换号，不改变 gateway.failover_on_400 默认值，不引入新搜索能力。

## F07 联网搜索模拟 Tavily Bearer 鉴权与管理端测试错误透传

Tavily 联网搜索 SHALL 使用 Authorization: Bearer 鉴权头且不在 JSON body 中发送 api_key；管理端 TestSearch 与测试端点在提供商失败时 SHALL 返回具体失败原因而非吞错。

最小前置：本 fork 在 v0.2.18-personal-features 已启用 OpenAI API Key 联网搜索模拟，TavilyProvider、Manager.TestSearch 与 SettingHandler.TestWebSearchEmulation 均存在且 4 个源码文件全 CLEAN。

边界约束：仅修复已启用的联网搜索模拟鉴权与测试诊断，不新增 Exa/其它搜索提供商配置或计费项。

## F08 Gemini Vertex 工具参数 Schema 白名单与约束降级

Gemini/Vertex 工具声明清洗 SHALL 仅保留 Vertex AI v1 Schema 白名单字段与按类型合法的 format，将无 anyOf 的 oneOf 折叠为 anyOf、const 折算为 enum，并把被移除的非 $ 约束确定性追加到 description。

最小前置：cleanToolSchema / cleanToolSchemaNode 在 gemini_messages_compat_service.go 存在且补丁 CLEAN，无外部依赖。

边界约束：仅收窄工具 Schema 清洗合同，不改变 Gemini 路由、模型目录或已完成的 Gemini 200 带内错误 Ops 归因。

## F09 Antigravity 渠道定价同步补齐映射 Gemini 模型

Antigravity 渠道同步定价模型列表 SHALL 同时包含 litellm_provider 为 anthropic 的条目及定价目录中受 DefaultAntigravityModelMapping 支持的 gemini-* 条目，结果排序且去重。

最小前置：channel_handler.go 的 SyncPricingModels、pricing_service.go 的 ListModelNamesByProvider 与 domain.DefaultAntigravityModelMapping 均存在；本地无 domain.LookupPlatform，直接传 platform+provider 适配，无需引入平台注册表。

边界约束：不引入来源 domain.LookupPlatform 平台注册表，不引入未选的 gemini-4-carbon 定价条目，不改动已有模型广场计费逻辑。

## F10 生成的 Codex config.toml 移除上游已废弃配置项

前端为 API Key 生成的 Codex config.toml 模板 SHALL 不再输出已被 Codex 移除的顶层键（disable_response_storage、windows_wsl_setup_acknowledged、network_access = "enabled"），并在 OpenAI HTTP/WS 模板中输出 [sandbox_workspace_write] network_access = true。

最小前置：UseKeyModal.vue 的 generateOpenAIFiles、generateOpenAIWsFiles、generateRoutedCodexFiles 与 Grok 模板均在本地存在。

边界约束：可见模板变更；不改动模型白名单、GPT-6.1/6.2 目录或复制权限逻辑。

## F11 Antigravity Refresh Token 批量导入保留已有额外选项

Antigravity 通过单个或多个 Refresh Token 导入创建账号时 SHALL 通过 buildAntigravityExtra() 保留用户勾选的 mixed_scheduling / allow_overages 等额外选项。

最小前置：CreateAccountModal.vue 中的 buildAntigravityExtra() 与 handleAntigravityValidateRT 均存在；本地无 withUpstreamRequestIdHeader，不引入该未选字段。

边界约束：不引入来源未选的 withUpstreamRequestIdHeader 字段；不改变 OAuth 授权码流程或后端账号创建 API 合同。

## F12 管理端用量 Excel 导出补齐图片费用明细并保持数值类型

管理端用量 Excel 导出 SHALL 包含图片输入费用与图片输出费用列，并将输入/输出/图片输入/图片输出/缓存读取/缓存写入费用以数值类型导出。

最小前置：后端 DTO 与前端 UsageLog 类型、UsageTable 及 en/zh dashboard.ts 均已具备 image_input_cost / image_output_cost 及 i18n 键。

边界约束：仅修复已有明细导出列与类型，不修改后端用量查询接口、schema 或总计/倍率列既有格式。

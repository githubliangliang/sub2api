# v0.2.26 完整候选决策

冻结来源为57整PR、1个VERSION直接提交和1个直接revert；全部78非merge覆盖。以下只作评估，不表示实施。完整patch、first parent与SHA256见[candidates.tsv](candidates.tsv)。A/C/X/N按候选×文件计数，不是净变化文件数。

| 候选 | 档位 / 簇 | A/C/X/N | 当前判断 |
|---|---|---|---|
| `0f6671457` | 第4档  | 0/0/1/0 | 上轮已观察的VERSION同步；fork使用自身1.1.x版本，不摘取上游版本。 |
| #8860 | 第2档 S10 | 0/1/2/0 | S10：已有账号配额刷新与精度。Claude刷新键已由旧移植维护；Gemini credentials的oauth_type/project_id/tier_id/base_url尚未加入；Antigravity利用率int截断且长label固定32px。 |
| #8994 | 第1档 F01 | 0/0/2/0 | F01：Codex 独立终端上下文。normalizeCodexPageContext 与有效工具结果校验已在实际 HTTP/WS 入口使用；只补两个 terminal_info 识别位置。 |
| #8995 | 第2档 S13 | 0/1/1/0 | S13：已有 Ops 错误详情的请求者展示。当前请求详情可有phase=upstream,error_owner=provider且同时带user/account；单个卡片按isUpstreamError二选一，隐藏请求者。 |
| #9004 | 第2档 S02 | 0/2/4/0 | S02：粘性会话终值原子写回。现有 BindStickySession 终值无条件 SET；Redis/miniredis 与原子Lua脚本可复用，接口需扩展可选 compare 能力。利润门消费者存在，不能省略其 attempted 集合。 |
| #9012 | 第2档 S01 | 0/2/3/0 | S01：跨流片段恢复真实工具名。ToolNameRewrite、静态映射、ReverseOrdered 及三条 Anthropic/native/Chat/Responses 流出口均存在；来源新增263行有界 restorer，需手工接入。 |
| #9034 | 第2档 S06 | 0/2/5/0 | S06：传输不可达与代理认证分开冷却。现有三条传输错误helper和SQLite仓库/本地runtime block存在；来源改共享分类、只缩短OpenAI不可达冷却。 |
| #9046 | 第4档  | 0/0/0/2 | 仅来源原生智谱过载分类器；本地ratelimit_cn_providers及对应平台入口缺失，普通OpenAI自定义端点不等于存在此消费者。 |
| #9060 | 第1档 F06 | 0/1/1/0 | F06：Gemini 空 metadata 不抹除用量。extractGeminiUsage 由 Gemini JSON/SSE/聚合转换使用；usageMetadata:{} 当前返回全零非空结果。 |
| #9064 | 第3档  | 0/13/1/0 | 新增账号错误次数/趋势展示。已有Ops可复用，但来源ANY/pq.Array/TO_CHAR需SQLite重写、查询开销与Wire；不是现有计费故障。 |
| #9069 | 第3档  | 0/6/2/1 | 代理账号数新展示的一部分，与后续#9118整体评估；不因只是刷新key就自动加入。 |
| #9076 | 第3档  | 0/2/3/0 | 新增Antigravity思考摘要配置，默认保持当前行为；现有协议修复不依赖该开关。 |
| #9079 | 第1档 F07 | 0/3/0/0 | F07：Antigravity 既有 Claude 转换完整性。NeutralizeSystemIdentity、buildParts、getClaudeTransformOptions 与 Group.MCPXMLInject 已存在；只需小范围规则/排序/上下文读取。 |
| #9080 | 第2档 S07 | 0/3/0/0 | S07：内容审核队列按需保留内存。NewContentModerationService 无条件分配100000×280字节任务槽，现有worker、drop阈值、shutdown和record副作用合同均存在。 |
| #9081 | 第2档 S03 | 0/3/0/0 | S03：跨 failover 的请求级心跳计数。compact/Responses 每次尝试可重建心跳器并覆盖 context key；writer 已写字节仍含旧实例注释，需要请求级原子累计。 |
| #9084 | 第4档  | 0/0/2/0 | CommandCode原生账号/目录消费者不存在；现有API Key图片转换不依赖新平台枚举。 |
| #9085 | 第4档  | 0/1/1/0 | 来源OpenCode规范UA/版本解析消费者不存在；本地同名文件只转发调用者会话header，没有来源body缓存/UA规范化路径。 |
| #9087 | 第2档 S11 | 0/1/1/0 | S11：现有提示浮层视口与滚动定位。HelpTooltip使用fixed却叠加scrollX/Y；UsageTable/StatsCards、账号/分组当前提示已存在；复用最小定位helper，来源Groups大段改版不是前置。 |
| #9088 | 第3档  | 0/9/0/0 | 代理出口IP和检测时间展示新能力；字段/读取可复用现有测试代理，不是核心转发修复。 |
| #9093 | 第3档  | 0/1/3/0 | 显式openai_chat_reasoning_content新开关；已选Ollama兼容不要求向所有原生Chat API Key扩展。 |
| #9095 | 第1档 F10 | 0/2/0/1 | F10：已有 DeepSeek 映射的默认 effort。isDeepSeekCodexModel、既有 low/high/max 目录及 Anthropic effort helper 已存在；不是引入 DeepSeek 原生平台。 |
| #9099 | 第3档  | 0/15/5/0 | 渠道向用户暴露最终响应模型是新可选合同；须独立核对账单/显示映射及当前模型广场未提交改动，默认关闭不构成修复前置。 |
| #9094 | 第3档  | 0/1/1/0 | 账号image_input_models人工能力声明是新功能；已有同步metadata和模型别名正确性不要求该覆盖层。 |
| #8987 | 第2档 S05 | 0/2/0/0 | S05：Antigravity 最终 reset 与配额耗尽换号。shouldTriggerAntigravitySmartRetry、分类器、credits重试、bare429请求级claim和外层failover均在本地；组合后要重新审查冷却与错误规则边界。 |
| #9001 | 第1档 F11 | 0/2/0/0 | F11：旧 Gemini JavaScript 客户端心跳兼容。geminiClientRejectsSSEComments、downstreamRejectsSSEComments 及真实 SSE 心跳调用存在；仅现有 Go/Python 判定未覆盖旧 gl-node。 |
| #9005 | 第3档  | 0/1/0/0 | 仅签名历史allocation测试改子进程；当前相关基线通过，未观察本地噪声失败。留作按需测试维护，不宣称产品性能修复。 |
| #9027 | 第4档  | 0/0/0/2 | MCP授权页及相应主题下拉消费者不存在，不导入整个授权功能。 |
| #9042 | 第3档  | 0/4/2/0 | 使用记录可切换用户名列/导出新能力；已有用户ID/用户名字段，不是用量写入缺陷。 |
| #9049 | 第2档 S08 | 0/5/2/0 | S08：Claude 桥接保留 reasoning token 明细。现有AnthropicUsage、ClaudeUsage归并、Responses及Chat转换链完整；只增加上游已给明细的presence/传播，不重算总账。 |
| #9105 | 第1档 F07 | 0/2/0/0 | F07：Antigravity 既有 Claude 转换完整性。NeutralizeSystemIdentity、buildParts、getClaudeTransformOptions 与 Group.MCPXMLInject 已存在；只需小范围规则/排序/上下文读取。 |
| #9107 | 第2档 S09 | 0/12/1/0 | S09：已有 Codex 型号的基础提示维护。CodexBaseInstructionsForModel、已有GPT5.6/6Sol/Luna路由及6.1/6.2冻结描述都存在。来源JSON差异仅base_instructions/instructions_template。 |
| #9117 | 第3档  | 0/7/4/0 | 新记录上游图片安全拒绝事件，仅留证而不封禁/邮件。可独立选择，但不是既有URL图片审核修复#9121的前置。 |
| #9118 | 第3档  | 0/4/2/1 | 代理下拉账号数及刷新归属，和#9069组成新展示功能；失败时保留旧计数只服务该未选展示。 |
| #7672 | 第4档  | 0/2/0/0 | 发布tag最后明确revert本PR；与直接撤销候选抵消，不能宣称v0.2.26已强制checksum。此结论不表示本地可选checksum已变为强制。 |
| #8217 | 第1档 F09 | 0/0/2/1 | F09：compact 失败事件的模型与必填时间。现有 writeOpenAICompactSSEFailureEvent 及 ctxkey.Model/compositeClientModel 均可复用；本地还缺来源上下文已存在的 created_at，需明确补齐这一个前置。 |
| #8245 | 第3档  | 0/2/0/0 | 新增Antigravity本地统计展示，保留为个人按需能力；小数配额修复#8244可独立落地。 |
| #8246 | 第1档 F07 | 0/2/0/0 | F07：Antigravity 既有 Claude 转换完整性。NeutralizeSystemIdentity、buildParts、getClaudeTransformOptions 与 Group.MCPXMLInject 已存在；只需小范围规则/排序/上下文读取。 |
| #8254 | 第2档 S10 | 0/0/2/0 | S10：已有账号配额刷新与精度。Claude刷新键已由旧移植维护；Gemini credentials的oauth_type/project_id/tier_id/base_url尚未加入；Antigravity利用率int截断且长label固定32px。 |
| #8295 | 第2档 S04 | 0/4/1/0 | S04：Sol/Terra 工具能力不匹配时换号。RequiresResponsesForToolCalls、模型/effort校验、有效工具归一化与现有UpstreamFailoverError循环存在；增加本地request_compatibility阶段。 |
| #8312 | 第1档 F04 | 0/3/0/0 | F04：Anthropic URL 图片转换及审核提取。AnthropicImageSource、anthropicImageToDataURI、ExtractContentModerationInput 的实际消费者均已存在。 |
| #8355 | 第3档  | 0/3/10/0 | K3.1 Pro是新型号/路由/参考价选择；现有Kimi API Key映射并不授权新型号及计价，人工模型广场价格也需另行协调。 |
| #8596 | 第3档  | 0/1/1/0 | 仅Grok quota测试同步/私有缓存重置；现有相关基线通过。本轮不重复Grok已完成诊断，必要fixture稳定化可单独选。 |
| #8705 | 第4档  | 0/2/3/3 | 逐函数复核：requestmodel候选解析、NormalizeCompactionTriggerInputOrder和OpenCode body hint缓存/JSON构造都无本地消费者，不导入完整框架制造优化对象。 |
| #8756 | 第3档  | 0/0/1/0 | 仅WS TTFT fixture同步；当前相关用例通过，留测试维护，不将其计为未修协议。 |
| #8839 | 第3档  | 0/1/0/0 | 仅precontent keepalive fixture虚拟时钟；现有测试通过，按需维护，不改变已实现保活/计费。 |
| #8843 | 第3档  | 0/1/0/0 | 仅OAuth deadline fixture确定性；已实现不可逆轮换保护不重开，当前定向基线未证明时序失败。 |
| #9115 | 第1档 F08 | 0/0/3/0 | F08：Claude OAuth 两个桥接入口的额度采样。RateLimitService.UpdateSessionWindow、被动5h/7d字段与仓库已实现；ForwardAsChatCompletions/Responses 的成功响应旁路了采样。 |
| #9121 | 第1档 F04 | 0/2/0/0 | F04：Anthropic URL 图片转换及审核提取。AnthropicImageSource、anthropicImageToDataURI、ExtractContentModerationInput 的实际消费者均已存在。 |
| #8244 | 第2档 S10 | 0/4/3/0 | S10：已有账号配额刷新与精度。Claude刷新键已由旧移植维护；Gemini credentials的oauth_type/project_id/tier_id/base_url尚未加入；Antigravity利用率int截断且长label固定32px。 |
| #8704 | 第2档 S11 | 0/7/3/0 | S11：现有提示浮层视口与滚动定位。HelpTooltip使用fixed却叠加scrollX/Y；UsageTable/StatsCards、账号/分组当前提示已存在；复用最小定位helper，来源Groups大段改版不是前置。 |
| #9124 | 第1档 F03 | 0/2/1/0 | F03：无 index 并行工具与截断终态。ChatCompletionsChunkToResponsesEvents 和 FinalizeChatCompletionsResponsesStream 都是已使用的桥接出口。 |
| #9125 | 第1档 F05 | 0/3/1/1 | F05：原生 Claude 起始输出用量。通用 parseSSEUsage 的 message_start 漏 output_tokens；本地 parseSSEUsagePassthrough 经 mergeRawAnthropicUsage 已保留，不能重复覆盖。 |
| #9126 | 第2档 S12 | 0/2/0/0 | S12：第三方首次建号的邮箱验证码。VerifyOAuthEmailCode及pending发码端点有意独立全局email_verify_enabled；现有表单却按该开关隐藏入口并清空提交值。 |
| #9127 | 第2档 S05 | 0/2/3/0 | S05：Antigravity 最终 reset 与配额耗尽换号。shouldTriggerAntigravitySmartRetry、分类器、credits重试、bare429请求级claim和外层failover均在本地；组合后要重新审查冷却与错误规则边界。 |
| #9129 | 第1档 F02 | 0/2/0/0 | F02：Responses 历史参数与 assistant commentary。ResponsesInputItem.UnmarshalJSON、buildChatMessagesFromItems、现有工具输出邻接整理均存在；无需引入 ToolSearch 新桥接。 |
| #9130 | 第1档 F02 | 0/1/1/0 | F02：Responses 历史参数与 assistant commentary。ResponsesInputItem.UnmarshalJSON、buildChatMessagesFromItems、现有工具输出邻接整理均存在；无需引入 ToolSearch 新桥接。 |
| #9131 | 第1档 F03 | 0/2/0/0 | F03：无 index 并行工具与截断终态。ChatCompletionsChunkToResponsesEvents 和 FinalizeChatCompletionsResponsesStream 都是已使用的桥接出口。 |
| #9132 | 第1档 F12 | 0/2/1/0 | F12：AI Studio 历史工具调用的 thought signature。sendCCUpstreamRequest 是现有OpenAI API Key原生/Responses/Anthropic回退的共用出站点；AI Studio自定义base_url无需新增平台。来源独立69行host限定补齐helper可复用本地原生占位值。 |
| `9494105c7` | 第4档  | 2/0/0/0 | 直接撤销#7672；与该PR最终净diff为0，ALREADY两条是撤销方向相容，不能解释为checksum修复已在本地。 |

仅测试的第三档不代表需要新产品功能，也不自动取得实施授权；本轮没有复现这些旧夹具在当前基线的不稳定。#7672及其revert分别保留，最终更新器源码与前版相同。

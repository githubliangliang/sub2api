# 上游 v0.2.26 移植评估（2026-11-28）

**建议选择第一档12簇、第二档13簇，合计34个PR的选定内容；目前全部未实施。** 优先处理已有Claude Code/Codex工具调用与终态、输出用量/额度采样、AI Studio历史工具签名，以及跨重试心跳、长转发粘性归属。两个批次分别为[第一档41项未勾任务](../../openspec/changes/port-upstream-0.2.26-tier1/README.md)、[第二档44项未勾任务](../../openspec/changes/port-upstream-0.2.26-tier2/README.md)，实施验收槽为空。

官方最新正式Release为**v0.2.26，2026-11-28 08:23:08 UTC / 16:23:08上海时间发布**。完整原文、HTTP头、整PR来源、失败探针、局限与范围验证见[证据目录](./evidence-0.2.26/MANIFEST.md)。本轮为评估：新增文档/规格与隔离测试证据，保留产品工作区及历史内容；没有产品实施、提交、推送、发布、归档或业务实例操作。

## 1. 基线与完整增量

| 项目 | 冻结值 |
|---|---|
| 当前fork HEAD / 已发布版本 | `04aa2cb7c704ad16a7b8c7232812e043ae7fc133` / `1.1.28` |
| HEAD tree / 初始真实index tree | `249397e9b998b8442e5cc35bd03057d985113a9b` / `249397e9b998b8442e5cc35bd03057d985113a9b` |
| **初始实际工作区私有快照tree** | `8ce443b3c34f1c63979fde9f264b098a971b6861`，包含启动时未提交模型广场改动 |
| Go / SQLite最大迁移 / auth快照 | `1.27.4 / 230 / 21` |
| 上次评估tag / 本次tag commit | v0.2.25 `348997267d756eab5729bb6b78a275a15d18796a` → v0.2.26 `9494105c7e350937a61bd78b3f913a5a10867f58` |
| v0.2.26 annotated tag object | `bb3690b32171c0f6003b55e00ddb66a8026bbcdb` |
| 上次已观察main / 本次main | `0f6671457132425d1b84f3d80536b53e02942424` → `f53641e53c8da5efd959595c1eac696bdc0a3a57` |
| 完整窗口 | **78个非merge，57个整PR+1个VERSION直接提交+1个直接revert**，无遗漏/重复覆盖 |
| 全部候选×文件状态 | **257条，A2/C158/X85/N12**；净变化201文件，+10030/-1110 |
| 四档候选 | 第一档17PR / 第二档17PR / 第三档17PR / 第四档6PR+2直接提交 |
| 新批次 | 第一档12簇41任务；第二档13簇44任务，**85项全未勾选** |
| 既有活动OpenSpec | 19份、494项完成、0项未完成；原文及实施证据保持 |
| 启动保护范围 | 9666份tracked文件、20份已有tracked修改、4份untracked（3源码+原Fast诊断） |
| tag后main | 只有`f53641e53`把上游VERSION同步到0.2.26，不作为新增产品工作 |

当前HEAD已包含历史backlog与followup两轮完成项，以及已提交的模型广场人工参考价；另有20份tracked文件修改、3份新源码及原Fast诊断。**本轮四态/基线测试针对该初始实际工作区**，不能写成干净HEAD的验收，也不能将已有模型广场计费代码混作本轮实施。私有index由实际工作区生成，真实index不动。

第一档：

| 簇 | 选定行为 | 来源整 PR | A/C/X/N |
|---|---|---|---|
| F01 | Codex 独立终端上下文 | #8994 | 0/0/2/0 |
| F02 | Responses 历史参数与 assistant commentary | #9129、#9130 | 0/3/1/0 |
| F03 | 无 index 并行工具与截断终态 | #9131、#9124 | 0/4/1/0 |
| F04 | Anthropic URL 图片转换及审核提取 | #8312、#9121 | 0/5/0/0 |
| F05 | 原生 Claude 起始输出用量 | #9125 | 0/3/1/1 |
| F06 | Gemini 空 metadata 不抹除用量 | #9060 | 0/1/1/0 |
| F07 | Antigravity 既有 Claude 转换完整性 | #9079、#9105、#8246 | 0/7/0/0 |
| F08 | Claude OAuth 两个桥接入口的额度采样 | #9115 | 0/0/3/0 |
| F09 | compact 失败事件的模型与必填时间 | #8217 | 0/0/2/1 |
| F10 | 已有 DeepSeek 映射的默认 effort | #9095 | 0/2/0/1 |
| F11 | 旧 Gemini JavaScript 客户端心跳兼容 | #9001 | 0/2/0/0 |
| F12 | AI Studio 历史工具调用的 thought signature | #9132 | 0/2/1/0 |

第二档：

| 簇 | 选定行为 | 来源整 PR | A/C/X/N |
|---|---|---|---|
| S01 | 跨流片段恢复真实工具名 | #9012 | 0/2/3/0 |
| S02 | 粘性会话终值原子写回 | #9004 | 0/2/4/0 |
| S03 | 跨 failover 的请求级心跳计数 | #9081 | 0/3/0/0 |
| S04 | Sol/Terra 工具能力不匹配时换号 | #8295 | 0/4/1/0 |
| S05 | Antigravity 最终 reset 与配额耗尽换号 | #8987、#9127 | 0/4/3/0 |
| S06 | 传输不可达与代理认证分开冷却 | #9034 | 0/2/5/0 |
| S07 | 内容审核队列按需保留内存 | #9080 | 0/3/0/0 |
| S08 | Claude 桥接保留 reasoning token 明细 | #9049 | 0/5/2/0 |
| S09 | 已有 Codex 型号的基础提示维护 | #9107 | 0/12/1/0 |
| S10 | 已有账号配额刷新与精度 | #8860、#8244、#8254 | 0/5/7/0 |
| S11 | 现有提示浮层视口与滚动定位 | #9087、#8704 | 0/8/4/0 |
| S12 | 第三方首次建号的邮箱验证码 | #9126 | 0/2/0/0 |
| S13 | 已有 Ops 错误详情的请求者展示 | #8995 | 0/1/1/0 |

以上A/C/X/N仍按整PR候选×文件计数，混合PR只建议选定行为。完整59项决策和patch哈希见[decisions.md](./evidence-0.2.26/decisions.md)、[candidates.tsv](./evidence-0.2.26/candidates.tsv)。

## 2. 方法、最小前置与迁移编号

1. `git fetch upstream --tags --prune`后，用官方latest/最近10个Release、branches/main、`git ls-remote`交叉确认tag、main与发布时间。初次网页工具空返回；完成前已读到官方tag页的Latest标识与正文，仍以原始API/响应头和Git交叉冻结。完成前的再次核对单独保存。
2. 从v0.2.25到v0.2.26枚举全部非merge和first-parent，PR取`merge^1..merge`完整diff。直接VERSION及最终revert独立保存；覆盖集合与78个非merge严格相等。
3. 先对全部257条做reverse，再做forward，均对同一冻结私有index执行`--cached --check`，不应用产品补丁。A2全部属于**#7672撤销候选**：不能据此宣称强制checksum已完成。CLEAN不证明可编译，CONFLICT/NOBASE须逐函数找真实消费者。
4. [1763条新增调用扫描](./evidence-0.2.26/added-call-inventory.tsv)、[source测试清单](./evidence-0.2.26/source-test-inventory.tsv)、[本地声明](./evidence-0.2.26/local-base-symbols.txt)只作索引，包含标准库/第三方/测试，不冒称完整编译证明。每簇最小前置/出口在下方说明；缺requestmodel、原生智谱/CommandCode、MCP授权页等有独立[负向可达控制](./evidence-0.2.26/applicability-controls.json)。
5. 当前相关测试先真实`go test -list`再执行；76份integration文件首行单列，其中53份带postgres约束，不能当SQLite覆盖。当前定向测试包含真实SQLite/Ent/固定quota/dedup控制，不能由通过数推导完整生产接受。
6. 缺陷探针仅增加虚拟test文件；前端只短暂增加独立测试文件，finally删除。资源候选仅把#9080单个干净diff应用于临时私有index，候选文件通过Go overlay可见，未写入产品。其编译与构造器benchmark属于**隔离可行性**。
7. tag窗口没有go.mod/go.sum、前端manifest/lock或migrations净变化。保留SQLite230/auth21、Go1.27.4、Ent/Wire、用户固定窗口、独立账号成本与Fast；不递增迁移、不摘取上游VERSION。本轮没有新的全仓安全审计，旧audit数字不能充作当前结果。

采集器初次复用的未锚定正则将`Revert "Merge pull request #7672..."`误当第二次合并，并覆盖同名patch。原始错误库存保留于[collection-initial](./evidence-0.2.26/collection-initial/baseline.json)，最终改为`^Merge pull request`后完整重跑，revert使用独立9494105c7候选；详细说明见[collection-note.json](./evidence-0.2.26/collection-note.json)。初始库存不作为最终来源。

## 3. 第一档：已确认且可小范围修复

### F01 Codex 独立终端上下文（#8994）

- **依据**：TestIntake026TerminalContext 失败，带真实 call_id 的对照通过。
- **最小前置与实际消费者**：normalizeCodexPageContext 与有效工具结果校验已在实际 HTTP/WS 入口使用；只补两个 terminal_info 识别位置。
- **Patch sites**：backend/internal/handler/openai_page_context.go: normalizeCodexPageContext、validCodexUntrustedContext；实际 HTTP/WS 预处理入口。
- **行为**：独立 agent terminal_info 输出 SHALL 转为保留原文的非可信 user 上下文，再执行工具结果校验。
- **验收**：独立终端/混合首轮/历史回放、HTTP 与 WS；真实 call_id、空白、错误 namespace、重复字段和大整数保持现有边界。
- **边界**：复用本地命名及已实现的严格 JSON 门禁，不放宽未知 function_call_output，不改变 developer/system 权限。

### F02 Responses 历史参数与 assistant commentary（#9129、#9130）

- **依据**：TestIntake026ObjectArguments、TestIntake026AssistantCommentary 失败；字符串 arguments 对照通过。
- **最小前置与实际消费者**：ResponsesInputItem.UnmarshalJSON、buildChatMessagesFromItems、现有工具输出邻接整理均存在；无需引入 ToolSearch 新桥接。
- **Patch sites**：backend/internal/pkg/apicompat/types.go: ResponsesInputItem.UnmarshalJSON；chatcompletions_responses_bridge.go: buildChatMessagesFromItems。
- **行为**：既有 Responses 转换 SHALL 接受对象或字符串形式的 arguments，并将同一工具轮紧邻的 assistant commentary 合并到对应 assistant 工具消息。
- **验收**：对象/字符串/null 与无 tools 历史、连续与并行工具轮、reasoning、commentary 前后组合、工具输出媒体；保持顺序和全部内容。
- **边界**：不添加 ToolSearch 发现/执行能力；不能用纯文本拼接丢掉已有图片等多模态内容，必要时按内容块合并。

### F03 无 index 并行工具与截断终态（#9131、#9124）

- **依据**：TestIntake026ParallelWithoutIndex 因参数串联失败；LengthTerminal 得到 response.completed；正常 stop 对照通过。
- **最小前置与实际消费者**：ChatCompletionsChunkToResponsesEvents 和 FinalizeChatCompletionsResponsesStream 都是已使用的桥接出口。
- **Patch sites**：backend/internal/pkg/apicompat/chatcompletions_responses_bridge.go: 工具 slot 分配和 FinalizeChatCompletionsResponsesStream。
- **行为**：Chat 流缺失 index 时 SHALL 区分并行工具调用；length 截断 SHALL 以 response.incomplete 收尾且事件名与 response.status 一致。
- **验收**：缺 index 的不同/相同/空 id、显式 index 交错、工具参数合法性、output_index/序号、length/stop/tool_calls、单次终态与既有 usage。
- **边界**：截断事件名属于可见协议变化；保留标准有 index 流和已实现的终态/usage 语义，不改变模型/计价。

### F04 Anthropic URL 图片转换及审核提取（#8312、#9121）

- **依据**：TestIntake026URLImage 和 ModerationURLImage 失败；base64 图片对照通过。
- **最小前置与实际消费者**：AnthropicImageSource、anthropicImageToDataURI、ExtractContentModerationInput 的实际消费者均已存在。
- **Patch sites**：backend/internal/pkg/apicompat/types.go、anthropic_to_responses.go: URL source；backend/internal/service/content_moderation_input.go: source.url。
- **行为**：Anthropic URL 图片 SHALL 在既有协议转换中保留，并纳入当前用户轮的既有图片审核输入。
- **验收**：直接图片/工具结果图片、URL/base64/空 source、多图/去重、当前用户轮/历史工具边界；本地 HTTP 转换与审核入口。
- **边界**：仅传递既有 URL，不在网关新增远程抓取或绕过 URL 安全策略；不引入图片安全拒绝留证新功能。

### F05 原生 Claude 起始输出用量（#9125）

- **依据**：TestIntake026MessageStartOutput/standard 失败；passthrough、message_delta 累计覆盖对照通过。
- **最小前置与实际消费者**：通用 parseSSEUsage 的 message_start 漏 output_tokens；本地 parseSSEUsagePassthrough 经 mergeRawAnthropicUsage 已保留，不能重复覆盖。
- **Patch sites**：backend/internal/service/gateway_upstream_response.go: extractSSEUsagePatch(message_start)；native/bridge 中断结算的现有调用点。
- **行为**：通用 Anthropic 流解析 SHALL 保留 message_start 已观测的正 output_tokens，后续累计 message_delta 覆盖而非累加。
- **验收**：start 后断流/取消、delta 覆盖、缺省/零/负值、输入/cache5m/1h/Fast、实际 HTTP→SQLite 部分结算、dedup 与独立账号成本。
- **边界**：有实际计费影响：此前漏记的已上报输出将被结算；不估算未上报 token，不重写已正确的透传解析器。

### F06 Gemini 空 metadata 不抹除用量（#9060）

- **依据**：TestIntake026GeminiEmptyMetadata 失败；显式零计数 GeminiZeroControl 通过。
- **最小前置与实际消费者**：extractGeminiUsage 由 Gemini JSON/SSE/聚合转换使用；usageMetadata:{} 当前返回全零非空结果。
- **Patch sites**：backend/internal/service/gemini_messages_compat_service.go: extractGeminiUsage 及流内更新 usage 的出口。
- **行为**：没有任何实际计数的 Gemini metadata SHALL 不替换此前已观测的用量；显式零计数仍属于有效读数。
- **验收**：缺失/null/空/非对象、实际零、IMAGE 明细、thinking/cache 扣除、先有用量后空帧的 JSON/SSE/聚合；SQLite 计费与已选 Ops 归因。
- **边界**：不新增 Gemini 思考摘要开关，不重开已完成的 Gemini200带内错误 Ops/SLA 归因。

### F07 Antigravity 既有 Claude 转换完整性（#9079、#9105、#8246）

- **依据**：VersionlessIdentity、ParallelToolResults、MCPGroupOverride 三个探针失败。
- **最小前置与实际消费者**：NeutralizeSystemIdentity、buildParts、getClaudeTransformOptions 与 Group.MCPXMLInject 已存在；只需小范围规则/排序/上下文读取。
- **Patch sites**：backend/internal/pkg/antigravity/request_transformer.go: systemIdentityOpeners、buildParts；backend/internal/service/antigravity_gateway_service.go: getClaudeTransformOptions。
- **行为**：Antigravity Claude 转换 SHALL 识别无版本身份开头、尊重当前分组 MCPXMLInject，并让并行工具结果连续位于提示与媒体之前。
- **验收**：行首/普通提及/正文保留，分组 absent/typed nil/true/false，跨真实 Claude 转换；多工具/图片/提示顺序、签名与模型映射。
- **边界**：不新增 MCP/提示注入功能，不导入来源平台策略；Go1.27.4 已在本地，不重复工具链升级。

### F08 Claude OAuth 两个桥接入口的额度采样（#9115）

- **依据**：源测试仅改唯一测试名后隔离运行：两入口×stream/buffered 四个子例均缺 sessionWindowCalls。
- **最小前置与实际消费者**：RateLimitService.UpdateSessionWindow、被动5h/7d字段与仓库已实现；ForwardAsChatCompletions/Responses 的成功响应旁路了采样。
- **Patch sites**：backend/internal/service/gateway_forward_as_chat_completions.go: ForwardAsChatCompletions；gateway_forward_as_responses.go: ForwardAsResponses 的成功响应处理。
- **行为**：Claude OAuth/setup-token 经 Chat 或 Responses 成功转发 SHALL 采样已有5h/7d额度响应头。
- **验收**：两入口×stream/buffered、OAuth/setup-token/API Key、非2xx、缺头、采样失效/取消、独立7d/5h读数、真实SQLite持久化与调度。
- **边界**：不把被动读数升级为新限流或改变固定用户配额，不增加上游查询、刷新或支付策略。

### F09 compact 失败事件的模型与必填时间（#8217）

- **依据**：CompactFailureIdentity 与 CompactCreatedAt 分别失败；重复终态拦截对照通过。
- **最小前置与实际消费者**：现有 writeOpenAICompactSSEFailureEvent 及 ctxkey.Model/compositeClientModel 均可复用；本地还缺来源上下文已存在的 created_at，需明确补齐这一个前置。
- **Patch sites**：backend/internal/service/openai_compact_stream_bridge.go: writeOpenAICompactSSEFailureEvent；共享请求模型上下文。
- **行为**：compact 失败事件 SHALL 包含面向客户端的请求模型及有效 created_at，并保持既有单次有序终态。
- **验收**：原始/映射/Composite 模型、请求为空、防重、created_at 整数、递增序号、心跳已提交与未提交、真实 HTTP 严格 SSE 解码。
- **边界**：不恢复来源 sequence_number=0；保留本地 NextOpenAIResponsesSequence、防重、脱敏与结构化错误字段合同。

### F10 已有 DeepSeek 映射的默认 effort（#9095）

- **依据**：DeepSeekDefault 得到 medium 而非 high；显式 none 对照通过。
- **最小前置与实际消费者**：isDeepSeekCodexModel、既有 low/high/max 目录及 Anthropic effort helper 已存在；不是引入 DeepSeek 原生平台。
- **Patch sites**：backend/internal/service/openai_compat_model.go: openAICompatAnthropicReasoningEffort；openai_codex_models_service.go 的共享默认值。
- **行为**：Anthropic 桥接在最终映射目标为已有 DeepSeek 型号且未显式选择 effort 时 SHALL 使用已有合法默认 high。
- **验收**：映射后型号、无配置/空配置、显式 low/high/max/disabled、非DeepSeek、真实出站 JSON 与 requested/effective 日志。
- **边界**：不引入新平台或 Kimi、新型号/价卡；不能覆盖客户端明确选择或改变 GPT-6.1/6.2 effort/Fast 规则。

### F11 旧 Gemini JavaScript 客户端心跳兼容（#9001）

- **依据**：LegacyGeminiJS(1.30.0) 失败；ModernGeminiJS(1.32.0) 对照通过。
- **最小前置与实际消费者**：geminiClientRejectsSSEComments、downstreamRejectsSSEComments 及真实 SSE 心跳调用存在；仅现有 Go/Python 判定未覆盖旧 gl-node。
- **Patch sites**：backend/internal/service/gemini_sse_comment_compat.go: 客户端提示/版本识别；Gemini/Antigravity 心跳调用点。
- **行为**：已识别的 js-genai<1.32 客户端 SHALL 不收到会破坏其解析的 SSE 注释心跳；新版本继续当前心跳。
- **验收**：UA/X-Goog-Api-Client 两来源、1.30/1.31/1.32/2.x、非法版本、现有Go/Python、取消/空闲、真实TCP SSE保活与终态。
- **边界**：版本阈值使用冻结来源合同，不声称本轮重新验证Google SDK发行；不关闭其它客户端的正常保活。

### F12 AI Studio 历史工具调用的 thought signature（#9132）

- **依据**：aistudio-probes：直接捕获实际sendCCUpstreamRequest出站body，缺失签名目标失败；已有签名、OpenAI及恶意hostname后缀对照通过。
- **最小前置与实际消费者**：sendCCUpstreamRequest 是现有OpenAI API Key原生/Responses/Anthropic回退的共用出站点；AI Studio自定义base_url无需新增平台。来源独立69行host限定补齐helper可复用本地原生占位值。
- **Patch sites**：backend/internal/service/openai_gateway_cc_pipeline.go: sendCCUpstreamRequest；新增仅AI Studio来源生效的thought-signature helper。
- **行为**：发往官方AI Studio兼容Chat端点的既有工具历史 SHALL 对缺失thought_signature补齐既有合法占位值，保留已有签名。
- **验收**：精确hostname/大小写/端口/恶意后缀、已有签名/缺省/空值、多个assistant及并行调用、call_id与原始body所有权、原生Chat/Responses/Anthropic回退实际出站JSON；其它来源字节不变。
- **边界**：不引入Gemini新平台或thought签名持久化框架，不导入来源另一个缺失的DeepSeek占位helper；不同Google后端的call-id签名不能直接回用。

## 4. 第二档：值得移植，需组合状态/资源/前端验收

### S01 跨流片段恢复真实工具名（#9012）

- **依据**：当前 restoreToolNamesInBytes 只替换单帧完整假名，桥接逐条直接解析；跨帧缺少 carry 状态。静态可达，未做本轮完整流复现。
- **最小前置与实际消费者**：ToolNameRewrite、静态映射、ReverseOrdered 及三条 Anthropic/native/Chat/Responses 流出口均存在；来源新增263行有界 restorer，需手工接入。
- **Patch sites**：backend/internal/service/gateway_tool_rewrite.go；新有界 stream restorer；gateway_upstream_response.go、gateway_forward_as_chat_completions.go、gateway_forward_as_responses.go。
- **行为**：实际工具名跨上游片段拆分时 SHALL 在既有三条流出口正确还原，且不提前发出假名残片。
- **验收**：静态/动态映射、每个拆分点、UTF8/JSON转义、嵌套/并行index、消息终止/EOF/错误/取消、buffer上界、三入口真实HTTP/SSE与race。
- **边界**：保持本地签名thinking、usage/TTFT、预输出failover与已输出错误处理；不导入新协议状态机或无限缓冲。

### S02 粘性会话终值原子写回（#9004）

- **依据**：实际 handler 成功尾部及 service→repository SET 路径可达；旧完成条件不比较转发期间的新绑定。当前定向Sticky基线通过，未运行新增并发复现。
- **最小前置与实际消费者**：现有 BindStickySession 终值无条件 SET；Redis/miniredis 与原子Lua脚本可复用，接口需扩展可选 compare 能力。利润门消费者存在，不能省略其 attempted 集合。
- **Patch sites**：backend/internal/handler/gateway_handler.go: Messages 成功写回；service/gateway_service.go: sticky helper；repository/gateway_cache.go: CAS Lua。
- **行为**：长转发成功后的粘性写回 SHALL 不覆盖其它请求已经改绑的账号，只刷新相同值或替换本请求有权替换的值。
- **验收**：真实Redis/miniredis Lua、缺失/相同/第三方改绑、TTL、利润门失败账号集合、普通重试集合重置、组隔离、并发/取消/5秒有界尾写与实际HTTP。
- **边界**：单节点也有并发归属问题；不引入跨节点租约、抢占/队列唤醒或新利润策略，保持选择时已有绑定语义。

### S03 跨 failover 的请求级心跳计数（#9081）

- **依据**：KeepaliveAcrossAttempts 仅第一次手动 beat、第二次尚未 beat，AdjustedWrittenSize 返回13而不是-1。
- **最小前置与实际消费者**：compact/Responses 每次尝试可重建心跳器并覆盖 context key；writer 已写字节仍含旧实例注释，需要请求级原子累计。
- **Patch sites**：backend/internal/service/openai_compact_sse_keepalive.go: start、beat、StopCommitted、AdjustedWrittenSize；handler failover 判定。
- **行为**：同一请求跨重试/嵌套心跳器 SHALL 共享累计注释字节，纯心跳不阻止安全 failover，真实语义字节仍阻止重试。
- **验收**：两次/多次尝试、嵌套writer、旧实例停拍/未停拍、已提交头、语义输出、compact失败、取消、HTTP/SSE真实writer与race。
- **边界**：原子计数不代表gin.Context任意并发安全；保持启动归属和writer互斥，保留64MiB/40MiB/8MiB/120s默认。

### S04 Sol/Terra 工具能力不匹配时换号（#8295）

- **依据**：ResponsesToolsCapabilityFailover 返回普通错误并提交400，未给现有selector换号机会。
- **最小前置与实际消费者**：RequiresResponsesForToolCalls、模型/effort校验、有效工具归一化与现有UpstreamFailoverError循环存在；增加本地request_compatibility阶段。
- **Patch sites**：backend/internal/service/openai_gateway_responses_chat_fallback.go；gateway_service.go: 失败阶段/调度归因；backend/internal/handler/openai_gateway_handler.go: 换号耗尽。
- **行为**：既有Sol/Terra工具请求选到仅Chat账号时 SHALL 在出站/提交响应前进入现有换号机制，并保持本地能力错误归因。
- **验收**：Sol/Terra及有效工具来源、最终映射型号、非法effort优先、selector真实多号/单号、全部不支持400、无上游健康惩罚/无计费；实际HTTP及配额控制。
- **边界**：不新增ToolSearch能力或平台；单账号直接调用仍400，不把本地验证错误当上游故障或造成无限换号。

### S05 Antigravity 最终 reset 与配额耗尽换号（#8987、#9127）

- **依据**：当前最后一次attempt不更新reset；QUOTA_EXHAUSTED仍进入同号重试分支，Claude二次重试对switch信号未完整转交。静态实际调用链证据。
- **最小前置与实际消费者**：shouldTriggerAntigravitySmartRetry、分类器、credits重试、bare429请求级claim和外层failover均在本地；组合后要重新审查冷却与错误规则边界。
- **Patch sites**：backend/internal/service/antigravity_gateway_retry.go: handleSmartRetry、最终reset、429冷却；antigravity_gateway_claude.go；antigravity_gateway_service.go: retry switch helper。
- **行为**：明确配额耗尽 SHALL 在必要credits尝试后立即冷却并换号；最终重试同模型的新reset SHALL 决定后续模型冷却。
- **验收**：带reset/仅message配额耗尽、credits成功/失败、裸429同请求只冷却一号、真实RATE_LIMIT/容量503、最终不同模型reset、Claude签名/预算二次重试、取消、全池耗尽HTTP与Ops规则。
- **边界**：全池配额耗尽将走503/502而非旧429原body透传，属于可见变化；不放宽已有模型容量、ForceCacheBilling、固定配额或独立成本。

### S06 传输不可达与代理认证分开冷却（#9034）

- **依据**：ReachabilityCooldown 实际记录约10分钟而非30秒；ProxyAuthCooldownControl仍10分钟且通过。
- **最小前置与实际消费者**：现有三条传输错误helper和SQLite仓库/本地runtime block存在；来源改共享分类、只缩短OpenAI不可达冷却。
- **Patch sites**：backend/internal/service/openai_upstream_transport_error.go；gateway_upstream_transport_error.go；gemini_upstream_transport_error.go；本地运行态冷却协调。
- **行为**：OpenAI路径的明确DNS/TCP/路由不可达 SHALL 使用短有界冷却；代理凭据拒绝 SHALL 保持较长冷却及原故障转移。
- **验收**：类型错误/字符串fallback、timeout/取消、407/SOCKS认证、DB失败/成功、runtime清理和恢复、真实SQLite/outbox/selector、共享Anthropic/Gemini原冷却控制。
- **边界**：来源默认仅OpenAI不可达30秒，认证10分钟；不把其它平台也改成30秒，不引入源码新增的禁用冷却开关或泄露代理凭据。

### S07 内容审核队列按需保留内存（#9080）

- **依据**：实际观察保留28000000字节；单P构造器28000800B/op，对隔离来源单文件overlay为608B/op，三次8x测量均一致；不是生产峰值或吞吐验收。
- **最小前置与实际消费者**：NewContentModerationService 无条件分配100000×280字节任务槽，现有worker、drop阈值、shutdown和record副作用合同均存在。
- **Patch sites**：backend/internal/service/content_moderation.go: 构造、enqueue/dequeue、status、worker/shutdown；既有审核队列回归。
- **行为**：空闲或禁用的既有审核服务 SHALL 不预留最大深度任务数组，并在真实任务到来后按当前配置有界分配/增长。
- **验收**：nil/零值、首次入队、64→上限增长、FIFO/无丢失、阈值动态变化/drop计数、全部workers唤醒、取消/关闭/重试、副作用一次性、race、单P冷/热分配与1C1G实际fixture。
- **边界**：最大100000、当前配置阈值/worker数/审核副作用保持；不能用新图片安全记录作为前置，不把构造器结果称作生产总内存。

### S08 Claude 桥接保留 reasoning token 明细（#9049）

- **依据**：ThinkingBreakdown 原始JSON含thinking_tokens=7/output=20，转换后OutputTokensDetails缺失。
- **最小前置与实际消费者**：现有AnthropicUsage、ClaudeUsage归并、Responses及Chat转换链完整；只增加上游已给明细的presence/传播，不重算总账。
- **Patch sites**：backend/internal/pkg/apicompat/types.go、anthropic_to_responses_response.go；backend/internal/service/gateway_service.go、gateway_forward_as_responses.go；既有Chat出口。
- **行为**：已有Anthropic桥接 SHALL 在上游提供时输出有界reasoning_tokens，并将它作为output_tokens子集而非额外收费项。
- **验收**：JSON/SSE/buffered/Chat/Responses、缺省/显式0/负数/超总数、start/delta覆盖、thinking签名及cache互斥；SQLite用户费/账号成本/dedup对照。
- **边界**：不推测缺失thinking用量，不添加新计费桶、reasoning倍率或schema；保持Fast和总output既有计费。

### S09 已有 Codex 型号的基础提示维护（#9107）

- **依据**：codex-metadata-diff.json逐字段核对；当前专用5.6/6Sol/Luna模板缺失，回落5.5。是现有型号维护，不重新开启历史生成非GPT身份任务。
- **最小前置与实际消费者**：CodexBaseInstructionsForModel、已有GPT5.6/6Sol/Luna路由及6.1/6.2冻结描述都存在。来源JSON差异仅base_instructions/instructions_template。
- **Patch sites**：backend/internal/pkg/openai/constants.go、对应已有instructions模板与codex_gpt61/62描述中的指令字段；现有模型清单入口。
- **行为**：已支持的Codex型号 SHALL 使用匹配的已冻结基础提示模板，并保持本地完整描述/别名/生成身份合同。
- **验收**：供应商前缀/日期别名、5.6/6Sol/Luna、6.1/6.2、未知回落、用户/上游instructions优先级、模板占位与实际HTTP/WS模型目录。
- **边界**：来源声称同步rust-v0.172.0，本轮只验证冻结上游文件，未独立核验OpenAI远端；不改变目录资格、价格、上下文、effort、Pro或强制Ultra Fast。

### S10 已有账号配额刷新与精度（#8860、#8244、#8254）

- **依据**：前端tier-only变化key不变、0.1234%显示0%；后端fetcher静态int截断。Claude全部快照字段/无关刷新对照在现有8项测试通过。
- **最小前置与实际消费者**：Claude刷新键已由旧移植维护；Gemini credentials的oauth_type/project_id/tier_id/base_url尚未加入；Antigravity利用率int截断且长label固定32px。
- **Patch sites**：frontend/src/utils/accountUsageRefresh.ts、AccountUsageCell.vue、UsageProgressBar.vue；backend/internal/service/account_usage_service.go、antigravity_quota_fetcher.go。
- **行为**：既有配额组件 SHALL 随Gemini实际档位变化刷新，保留Antigravity小数利用率，且长label不侵入进度条。
- **验收**：四个credential字段、无关更新不刷新、Claude已选全快照规则、openai/grok不变、真实API小数/接近0和100、桌面/移动长标签、读数不参与本地固定配额结算。
- **边界**：只改API数值精度和展示，不新增schema/付费档位/查询端点；不引入Antigravity本地统计新功能，不让未提交模型广场改动被覆盖。

### S11 现有提示浮层视口与滚动定位（#9087、#8704）

- **依据**：当前HelpTooltip定位代码与DOM布局静态可达；现有2项组件基线通过，本轮未做浏览器视觉验收。
- **最小前置与实际消费者**：HelpTooltip使用fixed却叠加scrollX/Y；UsageTable/StatsCards、账号/分组当前提示已存在；复用最小定位helper，来源Groups大段改版不是前置。
- **Patch sites**：frontend/src/components/common/HelpTooltip.vue、utils/floatingPanel.ts、admin/usage/UsageTable.vue及UsageStatsCards.vue；账号/分组实际提示调用点。
- **行为**：已存在的fixed提示浮层 SHALL 在滚动、窄屏和视口边缘保持可见并与触发元素对齐。
- **验收**：真实桌面/移动Chrome、四边/滚动/resize、长内容、Teleport/关闭/卸载监听、键盘与dark；合并当前UsageTable未提交改动后回归。
- **边界**：不整段替换分组页面或带入新字段；宽于视口的提示还需max-width/内容约束，来源坐标clamp本身不能保证任意尺寸可见。

### S12 第三方首次建号的邮箱验证码（#9126）

- **依据**：全局false的挂载探针找不到验证码输入；后端VerifyOAuthEmailCode对空验证码无条件ErrEmailVerifyRequired。
- **最小前置与实际消费者**：VerifyOAuthEmailCode及pending发码端点有意独立全局email_verify_enabled；现有表单却按该开关隐藏入口并清空提交值。
- **Patch sites**：frontend/src/components/auth/PendingOAuthCreateAccountForm.vue；已有pending第三方建号/绑定API合同。
- **行为**：第三方首次建号表单 SHALL 始终提供本地邮箱验证码入口并传递验证码，与后端已有验证合同一致。
- **验收**：全局true/false、发码/提交/验证错误、Turnstile/Tencent/Aliyun独立proof、邀请码、切换/卸载不回写、多个现有OAuth入口、真实浏览器。
- **边界**：不削弱邮箱验证、不扩展注册授权，不引入新OAuth平台、支付购买或新注册策略；保留既有会话归属。

### S13 已有 Ops 错误详情的请求者展示（#8995）

- **依据**：纠正为实际分支条件的前端probe显示provider-account但缺requester@example.test；初始phase=request观察另存，不能把它算此源缺陷。
- **最小前置与实际消费者**：当前请求详情可有phase=upstream,error_owner=provider且同时带user/account；单个卡片按isUpstreamError二选一，隐藏请求者。
- **Patch sites**：frontend/src/views/admin/ops/components/OpsErrorDetailModal.vue: 用户/账号信息卡及现有errorType边界。
- **行为**：请求错误详情带请求者和上游账号时 SHALL 同时展示二者，并保持独立上游详情的现有数据可见范围。
- **验收**：request/upstream两种入口、phase/owner组合、email/id缺省、账号名称/id、无用户字段、现有payload去重/返回列表与移动浏览器。
- **边界**：不增加查询或修改Ops schema，不暴露纯上游记录没有的用户字段；不新增账号错误统计或风险中心能力。

## 5. 按需、排除与旧轮遗留

### 5.1 本版未选内容

| 范围 | 当前判断与成本 |
|---|---|
| #9099渠道实际响应模型、#9094人工图片能力、#9093 raw reasoning_content | 第三档；新增显式合同/覆盖层/开关，现有桥接修复不依赖。显示模型与计费模型须分开核验，并协调当前未提交模型广场代码。 |
| #8355 K3.1 Pro | 第三档新型号/路由/参考价；使用已有Kimi映射不自动授权新型号和计价。来源价卡不是本轮独立官方价格验证。 |
| #9076思考摘要、#9064账号错误趋势、#8245 Antigravity本地统计 | 第三档；前者配置默认不变，后两者新增展示。#9064的ANY/pq.Array/TO_CHAR需SQLite适配和读取成本测量，不能因Ops已存在而照抄PG。 |
| #9069/#9118代理账号数、#9088出口IP/检测时间、#9042用户名列/导出 | 第三档新展示；读取归属/失败保留旧计数服务于该新功能，不是现有修复所需前置。 |
| #9117上游图片安全拒绝留证 | 第三档新风险证据类型，仅留证/不封禁/不发邮件；与F04已有URL图片审核提取独立。 |
| #9005/#8596/#8756/#8839/#8843测试夹具维护 | 第三档；子进程alloc、Grok私有缓存/并发、TTFT/keepalive/deadline确定性。现有对应测试独立列出并执行；其结果不等于新产品修复，必要最小fixture另行评估。 |
| #9046原生智谱、#9084 CommandCode、#9027 MCP授权页 | 第四档，源码实际消费者缺失。普通OpenAI API Key自定义地址不等于本地拥有这些原生平台/授权页。 |
| #9085 OpenCode规范UA、#8705大请求优化 | 第四档，逐函数缺基座：本地同名OpenCode文件仅转发调用者session header；没有来源UA规范化、body缓存/JSON hint、requestmodel候选扫描或压缩重排。不能导入未选框架制造优化对象。 |
| #7672与9494105c7 | 第四档来源已撤销，tag与前版更新器源码净diff=0。不能把Release写成已强制checksum；本地原可选校验合同也没有因本轮改变。 |
| 支付与上游VERSION | 支付/充值/退款/付费订阅购买续费及专属依赖/迁移始终排除；不做无关删除。fork保留自身1.1.x版本。 |

### 5.2 历史遗留的当前状态

以下按当前消费者重述；历史报告的未实施/缺基座措辞保留其当时时点，不能覆盖后续实际完成状态。

| 旧范围 | 当前状态与仍保留的边界 |
|---|---|
| 历史backlog #7001/#6929 | 89060f532已完成11任务，Token全模型/平台与native Gemini200错误Ops/SLA已有；F06仅修后续空metadata用量，不重开旧工作。 |
| 历史followup | cf02799e8完成27任务、21份最终源/测试哈希本轮全匹配；非GPT生成身份、S3密文沿用、属性清空/字符串、编辑/step-up/FileReader/模板会话归属已有。S09是新来源的已有GPT模板维护。 |
| v0.2.25两档 | 9fe9ef3d6完成17任务并随v1.1.28发布；凭据/host脱敏、标准字段/原body规则、compact防重/有序及Gorilla已在。F09不得恢复来源固定序号；Gorilla历史CONNECT fixture失败/归因保留。 |
| #9052身份变量、#9008名称备注同步 | 仍第三档：静态头覆写不等于新增身份变量/WS分桶；名称同步需SQLite CAS/outbox。小基座已实测不代表选择该能力，来源仅服务新写入者的文本校验不单开缺陷。 |
| v0.2.24两档 | 25簇89任务已完成；全入口重复字段/WS、旋转token保存、映射选号、管理编辑、schema/快照、加权TPS等不重开。S02/S03为其后续并发/请求归属缺口。 |
| v0.2.24按需尾项 | #8794 compaction5m策略、#8801 Exa、#8803来源块、#8804完整ToolSearch、#8900费用估算、#8902刷新提示、#8976复制模型ID、Grok3→5图仍按用途。F02只兼容已有历史对象arguments，不授权完整ToolSearch。 |
| v0.2.23两档、GPT6.2、#8748/#6188 | 70/76/12/12任务已完成，SQLite230/requested与effective effort/Fast在基线。Pro200/500放行、分组强制/渠道Ultra Fast仍按需；S09不改变已冻结价卡或倍率时间。 |
| v0.2.22–23模型/缓存 | Fable/Mythos完整目录、Carbon/Hydrogen/Qwen、Vertex us/eu、ping=0仍按用途；30m/12h独立缓存桶需要schema。已有Fable读数/冷却局部消费者不等于已选目录。 |
| v0.2.22–23性能 | #8816账务lane/PGbatch、#8833合并加载/last_used/stale grace需SQLite原子性、dedup和真实负载收益；#8693 PG rollup无消费者。S07仅已存在的审核队列，不带入上述架构。 |
| v0.2.21/v0.2.20/Fast/TPS/Terra/Grok | 已选两档、覆盖索引、auth21、完整Fast与窗口TPS/Grok诊断/Terra都已完成。#7129序号合同已核销，不重复Fast/TPS/Grok诊断；#8389 MCP、#8319/#8476受限admin Key、#8504邮箱黑名单仍按需。 |
| v0.2.20图片/额度/导出/性能 | #8462尺寸路由、#8557 Image2.6、#8543/#8521新冷却策略、#8522 quota-summary、#8380/#8495导出默认按需；完整ojson/COW、transcript/Voice/cache CRUD和原生Kimi仍不整包采用。保留64MiB，拒绝动态最低1GiB预算。 |
| v0.2.19/v0.2.18维护与个人能力 | 两档、Terra及已选个人功能已完成；#8319、#8323真实图片张数、#8348 50MiB上传、#8287同号重试配置、#8395更广目录仍按需。#8269轻量quota读取/#8251完整COW仍需实际收益，不能重复沿用未量化缺基座标签。 |
| v0.2.16/0.2.12/0.2.11 | 主体与已选补充完成；Haiku5.5、group i18n、TypeSafe、原生Claude重置管理/风控白名单/Key新限制按需或缺平台。Ultrafast已完成，不能继续列未实施。 |
| v0.2.9/0.2.5 | 已选两档及SQLite227/固定窗口已完成；完整model_allowlist/pinned/live、原生OpenCode/CommandCode/Kimi、plugins/视频/多实例备份、#6960/#7049抢占/exec_scope/queue-wake仍按用途；WS倍率1.0保留已批准选择。 |
| v0.2.4/0.2.0与更早 | 主体及128项尾项已完成；动态长上下文档位、独立effort倍率、usage compaction、峰谷/重置锚点仍按需或需schema；Grok429/Realtime/抢占按用途，单节点不需要跨节点Redis租约。 |

本轮没有将这些旧按需项静默升档。新增缺口均追到当前实际消费者；来源小helper或已有字段不等于授权整套能力。旧19份活动变更/494已完成任务、冻结来源/历史基线及原Fast诊断保持。

## 6. 已具备、缺基座与来源反例

- #9125的透传message_start用量本地已经正确，只有通用parser失败；不能因整文件CLEAN/CONFLICT就宣称两条路径都缺失。
- #8217本地已有更完整防重/共享序号，但缺model且还缺来源原已存在created_at；F09明确限定最小必填时间前置，不还原旧序号。
- #8705的三个优化消费者逐个缺失；S07审核队列却确有100000×280字节预分配，不能把两种“省内存”按标题一起采用或一起排除。
- #8355是新型号与参考价选择；F10修的是已存在DeepSeek映射默认effort，无需引入新平台。#9132也只服务已能配置的AI Studio Chat端点，共用出站点无需原生Gemini新平台。
- #9107只改已支持型号的指令字段；[JSON差异](./evidence-0.2.26/codex-metadata-diff.json)没有价格/上下文/effort字段变更，不覆盖本地额外模型资格与历史非GPT身份补齐。
- #7672被最终直接revert，完整PR在历史中存在不代表该功能留在Release。tag后main也只同步VERSION，不能把它再列成产品批次。

## 7. 建议落地顺序

1. F01–F05、F08/F09/F12：现有Codex/Claude工具历史、并行流/截断、URL图片、原生部分用量与额度采样。先保留失败与正常对照，确认事件名/部分输出计费这两个可见变化。
2. S03/S04/S02：纯心跳多号重试、模型能力本地失败换号、成功尾写粘性CAS；串真实HTTP/SSE/WS与Redis/miniredis及并发归属，确保不重算用量。
3. F07/F11与S05/S06：既有Antigravity/Gemini客户端、最终reset/配额耗尽和不可达恢复；按账号/模型/请求作用域分别验证，记录全池耗尽从429到503/502的可见边界。
4. F06/F10、S08/S09：已有模型/usage明细/模板维护；保留价格、requested/effective effort、Fast、cache互斥和用户费/账号成本独立性。
5. S07独立资源批次，再做S10–S13日常界面/首次登录维护；现有工作区模型广场代码先确认归属，逐处适配。完成两档组合门禁后才勾任务、填实际SHA/哈希；发布/归档/部署不在评估内。

## 8. 本轮实际验证及局限

| 检查 | 实际结果与边界 |
|---|---|
| 官方来源/Git | latest与最近Release列表确认v0.2.26；main API与Git相同；57整PR+2直接候选严格覆盖78非merge，257条先反后正。 |
| 当前backend基线 | 6包`go test -list`后定向执行，**1798顶层 / 3625含子例通过，0跳过**；含既有SQLite/Ent/配额/dedup/成本控制。不是全仓unit/race验收。 |
| 当前frontend基线 | **6文件65测试通过**，包含当前未提交UsageTable；保留pnpm11提示、现有Browserslist提示。 |
| 首组及最终backend探针 | 四包仅增加虚拟测试，最终**21个目标顶层失败 / 11个控制或观察顶层通过**，含子例26失败/12通过；无编译失败或panic。首组源码/log另存。 |
| AI Studio补充 | 实际共用出站点捕获合成HTTP请求；**1个目标顶层失败 / 2个控制顶层通过**（含子例1失败/4通过），无真实Google请求。 |
| frontend探针 | **4个目标失败**，31项被`-t`过滤而未执行，不是产品skip；源码与删除清单保存。Ops首组phase=request与目标源分支不同，修正为phase=upstream/provider后再次失败，原始观察另存。 |
| 审核队列成本 | GOMAXPROCS=1，nil-repo构造器三轮8x：当前**28000800B/op / 6allocs**，隔离来源单文件候选**608B/op / 5allocs**；只证明空闲预分配收益，不是吞吐、worker关停/race或1C1G生产容量。 |
| 旧实施状态 | 历史followup21份最终文件哈希匹配；旧19活动change/494任务保持。本轮产品保护按初始工作区SHA256，不能要求用户已修改的计费文件等于更旧验收版本。 |
| 文档与保护 | 两份新批次完整、41/44任务全未勾、实施槽为空；最终严格OpenSpec、链接、source-baseline/patch哈希、HEAD/index与9666原tracked/4初始untracked保护见document-validation.json。 |

五组仅测试PR当前**98顶层/213含子例通过、0跳过**，另有[选择清单](./evidence-0.2.26/fixture-test-selection.json)、真实test-list与[执行结果](./evidence-0.2.26/fixture-controls.json)，与上述基线可能重叠，不能简单相加计总数。

本轮没有新的全量backend/frontend门禁、race、embed、typecheck/lint/build、浏览器/真实供应商/业务实例或全仓漏洞审计。S01/S02/S05/S11等仍有静态可达证据和未来验收要求，不能把其它探针的失败数量当每一簇的完整动态复现。所有新增提案均未实施；隔离source候选的编译与benchmark不等于移植完成。

## 9. 本轮通用教训

- first-parent标题的`Revert "Merge pull request..."`不能用未锚定正则当成PR；必须保留直接revert并按最终tag核销净内容。
- baseline要冻结实际dirty工作区；已有未提交定价与UI代码既要参与本轮测试，又不能被冒认为本轮产品实施。
- 同名文件不证明同名消费者存在；requestmodel、压缩重排和OpenCode body hint须逐函数核验，审核队列则按真实对象大小量测。
- 流式工具的id/index/序号、终态事件名、跨实例心跳累计和部分用量是不同合同；单个快乐路径测试通过不能互相替代。
- 源码局部已修不等于整簇缺陷消失，整簇缺失也不等于所有路径都缺：本地透传输出用量、compact防重/序号均需保留更完整实现。
- 先验证fixture分支条件再引用失败；请求详情phase=request的观察不能证明phase=upstream/provider的源缺陷。
- 空闲构造器少28MB不代表完整生产省28MB；worker增长、FIFO、阈值、关闭/race和1C1G负载仍需分开验收。

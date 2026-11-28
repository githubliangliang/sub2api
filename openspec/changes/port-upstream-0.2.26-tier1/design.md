# Context

实际评估HEAD `04aa2cb7c704ad16a7b8c7232812e043ae7fc133`已有19活动变更/494完成任务和未提交模型广场工作。当前提案未实施；新41项任务全未完成，实际实施起点另填verification。

# Decisions

## F01 Codex 独立终端上下文

独立 agent terminal_info 输出 SHALL 转为保留原文的非可信 user 上下文，再执行工具结果校验。

复用本地命名及已实现的严格 JSON 门禁，不放宽未知 function_call_output，不改变 developer/system 权限。

## F02 Responses 历史参数与 assistant commentary

既有 Responses 转换 SHALL 接受对象或字符串形式的 arguments，并将同一工具轮紧邻的 assistant commentary 合并到对应 assistant 工具消息。

不添加 ToolSearch 发现/执行能力；不能用纯文本拼接丢掉已有图片等多模态内容，必要时按内容块合并。

## F03 无 index 并行工具与截断终态

Chat 流缺失 index 时 SHALL 区分并行工具调用；length 截断 SHALL 以 response.incomplete 收尾且事件名与 response.status 一致。

截断事件名属于可见协议变化；保留标准有 index 流和已实现的终态/usage 语义，不改变模型/计价。

## F04 Anthropic URL 图片转换及审核提取

Anthropic URL 图片 SHALL 在既有协议转换中保留，并纳入当前用户轮的既有图片审核输入。

仅传递既有 URL，不在网关新增远程抓取或绕过 URL 安全策略；不引入图片安全拒绝留证新功能。

## F05 原生 Claude 起始输出用量

通用 Anthropic 流解析 SHALL 保留 message_start 已观测的正 output_tokens，后续累计 message_delta 覆盖而非累加。

有实际计费影响：此前漏记的已上报输出将被结算；不估算未上报 token，不重写已正确的透传解析器。

## F06 Gemini 空 metadata 不抹除用量

没有任何实际计数的 Gemini metadata SHALL 不替换此前已观测的用量；显式零计数仍属于有效读数。

不新增 Gemini 思考摘要开关，不重开已完成的 Gemini200带内错误 Ops/SLA 归因。

## F07 Antigravity 既有 Claude 转换完整性

Antigravity Claude 转换 SHALL 识别无版本身份开头、尊重当前分组 MCPXMLInject，并让并行工具结果连续位于提示与媒体之前。

不新增 MCP/提示注入功能，不导入来源平台策略；Go1.27.4 已在本地，不重复工具链升级。

## F08 Claude OAuth 两个桥接入口的额度采样

Claude OAuth/setup-token 经 Chat 或 Responses 成功转发 SHALL 采样已有5h/7d额度响应头。

不把被动读数升级为新限流或改变固定用户配额，不增加上游查询、刷新或支付策略。

## F09 compact 失败事件的模型与必填时间

compact 失败事件 SHALL 包含面向客户端的请求模型及有效 created_at，并保持既有单次有序终态。

不恢复来源 sequence_number=0；保留本地 NextOpenAIResponsesSequence、防重、脱敏与结构化错误字段合同。

## F10 已有 DeepSeek 映射的默认 effort

Anthropic 桥接在最终映射目标为已有 DeepSeek 型号且未显式选择 effort 时 SHALL 使用已有合法默认 high。

不引入新平台或 Kimi、新型号/价卡；不能覆盖客户端明确选择或改变 GPT-6.1/6.2 effort/Fast 规则。

## F11 旧 Gemini JavaScript 客户端心跳兼容

已识别的 js-genai<1.32 客户端 SHALL 不收到会破坏其解析的 SSE 注释心跳；新版本继续当前心跳。

版本阈值使用冻结来源合同，不声称本轮重新验证Google SDK发行；不关闭其它客户端的正常保活。

## F12 AI Studio 历史工具调用的 thought signature

发往官方AI Studio兼容Chat端点的既有工具历史 SHALL 对缺失thought_signature补齐既有合法占位值，保留已有签名。

不引入Gemini新平台或thought签名持久化框架，不导入来源另一个缺失的DeepSeek占位helper；不同Google后端的call-id签名不能直接回用。

# Resource and Data Boundaries

保持SQLite-only/miniredis/simple、固定quota与usage dedup、独立用户费/账号成本、Fast和requested/effective effort。保留64MiB请求内存、40MiB SSE行、8MiB暂存、120s idle及现有资源阈值；不引入来源更大动态预算。新增状态应明确请求/账号/模型/会话归属。

# Source Adaptation

当前本地有更完整的严格JSON入口、签名thinking、透传用量及compact防重/共享序号。逐行为适配，不能整文件覆盖；不能把缺平台的新helper作为现有修复前置。来源未选字段/开关/平台不跟随引入。

# Verification

实施前重放目标失败与正常对照；实施后按簇场景执行真实协议/SQLite/miniredis/并发或浏览器验证，保存初始失败、修正失败、通过及最终源码哈希。当前intake数据不是实施验收，函数benchmark不是生产容量。只有实际完成后才勾任务；历史来源和基线保持。

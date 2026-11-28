# Source Feature Map

只选择下述行为；来源冻结，实施过程不得回写来源版本或整PR哈希。

| 簇 / 完整PR | 选定行为 | 边界与未选内容 | 验收合同 |
|---|---|---|---|
| F01 / #8994 | 独立 agent terminal_info 输出 SHALL 转为保留原文的非可信 user 上下文，再执行工具结果校验。 | 复用本地命名及已实现的严格 JSON 门禁，不放宽未知 function_call_output，不改变 developer/system 权限。 | 独立终端/混合首轮/历史回放、HTTP 与 WS；真实 call_id、空白、错误 namespace、重复字段和大整数保持现有边界。 |
| F02 / #9129、#9130 | 既有 Responses 转换 SHALL 接受对象或字符串形式的 arguments，并将同一工具轮紧邻的 assistant commentary 合并到对应 assistant 工具消息。 | 不添加 ToolSearch 发现/执行能力；不能用纯文本拼接丢掉已有图片等多模态内容，必要时按内容块合并。 | 对象/字符串/null 与无 tools 历史、连续与并行工具轮、reasoning、commentary 前后组合、工具输出媒体；保持顺序和全部内容。 |
| F03 / #9131、#9124 | Chat 流缺失 index 时 SHALL 区分并行工具调用；length 截断 SHALL 以 response.incomplete 收尾且事件名与 response.status 一致。 | 截断事件名属于可见协议变化；保留标准有 index 流和已实现的终态/usage 语义，不改变模型/计价。 | 缺 index 的不同/相同/空 id、显式 index 交错、工具参数合法性、output_index/序号、length/stop/tool_calls、单次终态与既有 usage。 |
| F04 / #8312、#9121 | Anthropic URL 图片 SHALL 在既有协议转换中保留，并纳入当前用户轮的既有图片审核输入。 | 仅传递既有 URL，不在网关新增远程抓取或绕过 URL 安全策略；不引入图片安全拒绝留证新功能。 | 直接图片/工具结果图片、URL/base64/空 source、多图/去重、当前用户轮/历史工具边界；本地 HTTP 转换与审核入口。 |
| F05 / #9125 | 通用 Anthropic 流解析 SHALL 保留 message_start 已观测的正 output_tokens，后续累计 message_delta 覆盖而非累加。 | 有实际计费影响：此前漏记的已上报输出将被结算；不估算未上报 token，不重写已正确的透传解析器。 | start 后断流/取消、delta 覆盖、缺省/零/负值、输入/cache5m/1h/Fast、实际 HTTP→SQLite 部分结算、dedup 与独立账号成本。 |
| F06 / #9060 | 没有任何实际计数的 Gemini metadata SHALL 不替换此前已观测的用量；显式零计数仍属于有效读数。 | 不新增 Gemini 思考摘要开关，不重开已完成的 Gemini200带内错误 Ops/SLA 归因。 | 缺失/null/空/非对象、实际零、IMAGE 明细、thinking/cache 扣除、先有用量后空帧的 JSON/SSE/聚合；SQLite 计费与已选 Ops 归因。 |
| F07 / #9079、#9105、#8246 | Antigravity Claude 转换 SHALL 识别无版本身份开头、尊重当前分组 MCPXMLInject，并让并行工具结果连续位于提示与媒体之前。 | 不新增 MCP/提示注入功能，不导入来源平台策略；Go1.27.4 已在本地，不重复工具链升级。 | 行首/普通提及/正文保留，分组 absent/typed nil/true/false，跨真实 Claude 转换；多工具/图片/提示顺序、签名与模型映射。 |
| F08 / #9115 | Claude OAuth/setup-token 经 Chat 或 Responses 成功转发 SHALL 采样已有5h/7d额度响应头。 | 不把被动读数升级为新限流或改变固定用户配额，不增加上游查询、刷新或支付策略。 | 两入口×stream/buffered、OAuth/setup-token/API Key、非2xx、缺头、采样失效/取消、独立7d/5h读数、真实SQLite持久化与调度。 |
| F09 / #8217 | compact 失败事件 SHALL 包含面向客户端的请求模型及有效 created_at，并保持既有单次有序终态。 | 不恢复来源 sequence_number=0；保留本地 NextOpenAIResponsesSequence、防重、脱敏与结构化错误字段合同。 | 原始/映射/Composite 模型、请求为空、防重、created_at 整数、递增序号、心跳已提交与未提交、真实 HTTP 严格 SSE 解码。 |
| F10 / #9095 | Anthropic 桥接在最终映射目标为已有 DeepSeek 型号且未显式选择 effort 时 SHALL 使用已有合法默认 high。 | 不引入新平台或 Kimi、新型号/价卡；不能覆盖客户端明确选择或改变 GPT-6.1/6.2 effort/Fast 规则。 | 映射后型号、无配置/空配置、显式 low/high/max/disabled、非DeepSeek、真实出站 JSON 与 requested/effective 日志。 |
| F11 / #9001 | 已识别的 js-genai<1.32 客户端 SHALL 不收到会破坏其解析的 SSE 注释心跳；新版本继续当前心跳。 | 版本阈值使用冻结来源合同，不声称本轮重新验证Google SDK发行；不关闭其它客户端的正常保活。 | UA/X-Goog-Api-Client 两来源、1.30/1.31/1.32/2.x、非法版本、现有Go/Python、取消/空闲、真实TCP SSE保活与终态。 |
| F12 / #9132 | 发往官方AI Studio兼容Chat端点的既有工具历史 SHALL 对缺失thought_signature补齐既有合法占位值，保留已有签名。 | 不引入Gemini新平台或thought签名持久化框架，不导入来源另一个缺失的DeepSeek占位helper；不同Google后端的call-id签名不能直接回用。 | 精确hostname/大小写/端口/恶意后缀、已有签名/缺省/空值、多个assistant及并行调用、call_id与原始body所有权、原生Chat/Responses/Anthropic回退实际出站JSON；其它来源字节不变。 |

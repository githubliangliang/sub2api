# Tasks（实施记录）

## 1. 冻结真实实施起点

- [x] 1.1 核对真实HEAD/dirty工作区、来源与旧任务/历史保护，保存实施初始哈希；不回写source-baseline。

## 2. F01 Codex 独立终端上下文

- [x] 2.1 在实际实施基线重放目标与正常对照，确认本地消费者及当前行为。
- [x] 2.2 实现本簇行为并守住source-feature-map边界：独立 agent terminal_info 输出 SHALL 转为保留原文的非可信 user 上下文，再执行工具结果校验。
- [x] 2.3 完成场景验收并保存真实失败/通过证据：独立终端/混合首轮/历史回放、HTTP 与 WS；真实 call_id、空白、错误 namespace、重复字段和大整数保持现有边界。

## 3. F02 Responses 历史参数与 assistant commentary

- [x] 3.1 在实际实施基线重放目标与正常对照，确认本地消费者及当前行为。
- [x] 3.2 实现本簇行为并守住source-feature-map边界：既有 Responses 转换 SHALL 接受对象或字符串形式的 arguments，并将同一工具轮紧邻的 assistant commentary 合并到对应 assistant 工具消息。
- [x] 3.3 完成场景验收并保存真实失败/通过证据：对象/字符串/null 与无 tools 历史、连续与并行工具轮、reasoning、commentary 前后组合、工具输出媒体；保持顺序和全部内容。

## 4. F03 无 index 并行工具与截断终态

- [x] 4.1 在实际实施基线重放目标与正常对照，确认本地消费者及当前行为。
- [x] 4.2 实现本簇行为并守住source-feature-map边界：Chat 流缺失 index 时 SHALL 区分并行工具调用；length 截断 SHALL 以 response.incomplete 收尾且事件名与 response.status 一致。
- [x] 4.3 完成场景验收并保存真实失败/通过证据：缺 index 的不同/相同/空 id、显式 index 交错、工具参数合法性、output_index/序号、length/stop/tool_calls、单次终态与既有 usage。

## 5. F04 Anthropic URL 图片转换及审核提取

- [x] 5.1 在实际实施基线重放目标与正常对照，确认本地消费者及当前行为。
- [x] 5.2 实现本簇行为并守住source-feature-map边界：Anthropic URL 图片 SHALL 在既有协议转换中保留，并纳入当前用户轮的既有图片审核输入。
- [x] 5.3 完成场景验收并保存真实失败/通过证据：直接图片/工具结果图片、URL/base64/空 source、多图/去重、当前用户轮/历史工具边界；本地 HTTP 转换与审核入口。

## 6. F05 原生 Claude 起始输出用量

- [x] 6.1 在实际实施基线重放目标与正常对照，确认本地消费者及当前行为。
- [x] 6.2 实现本簇行为并守住source-feature-map边界：通用 Anthropic 流解析 SHALL 保留 message_start 已观测的正 output_tokens，后续累计 message_delta 覆盖而非累加。
- [x] 6.3 完成场景验收并保存真实失败/通过证据：start 后断流/取消、delta 覆盖、缺省/零/负值、输入/cache5m/1h/Fast、实际 HTTP→SQLite 部分结算、dedup 与独立账号成本。

## 7. F06 Gemini 空 metadata 不抹除用量

- [x] 7.1 在实际实施基线重放目标与正常对照，确认本地消费者及当前行为。
- [x] 7.2 实现本簇行为并守住source-feature-map边界：没有任何实际计数的 Gemini metadata SHALL 不替换此前已观测的用量；显式零计数仍属于有效读数。
- [x] 7.3 完成场景验收并保存真实失败/通过证据：缺失/null/空/非对象、实际零、IMAGE 明细、thinking/cache 扣除、先有用量后空帧的 JSON/SSE/聚合；SQLite 计费与已选 Ops 归因。

## 8. F07 Antigravity 既有 Claude 转换完整性

- [x] 8.1 在实际实施基线重放目标与正常对照，确认本地消费者及当前行为。
- [x] 8.2 实现本簇行为并守住source-feature-map边界：Antigravity Claude 转换 SHALL 识别无版本身份开头、尊重当前分组 MCPXMLInject，并让并行工具结果连续位于提示与媒体之前。
- [x] 8.3 完成场景验收并保存真实失败/通过证据：行首/普通提及/正文保留，分组 absent/typed nil/true/false，跨真实 Claude 转换；多工具/图片/提示顺序、签名与模型映射。

## 9. F08 Claude OAuth 两个桥接入口的额度采样

- [x] 9.1 在实际实施基线重放目标与正常对照，确认本地消费者及当前行为。
- [x] 9.2 实现本簇行为并守住source-feature-map边界：Claude OAuth/setup-token 经 Chat 或 Responses 成功转发 SHALL 采样已有5h/7d额度响应头。
- [x] 9.3 完成场景验收并保存真实失败/通过证据：两入口×stream/buffered、OAuth/setup-token/API Key、非2xx、缺头、采样失效/取消、独立7d/5h读数、真实SQLite持久化与调度。

## 10. F09 compact 失败事件的模型与必填时间

- [x] 10.1 在实际实施基线重放目标与正常对照，确认本地消费者及当前行为。
- [x] 10.2 实现本簇行为并守住source-feature-map边界：compact 失败事件 SHALL 包含面向客户端的请求模型及有效 created_at，并保持既有单次有序终态。
- [x] 10.3 完成场景验收并保存真实失败/通过证据：原始/映射/Composite 模型、请求为空、防重、created_at 整数、递增序号、心跳已提交与未提交、真实 HTTP 严格 SSE 解码。

## 11. F10 已有 DeepSeek 映射的默认 effort

- [x] 11.1 在实际实施基线重放目标与正常对照，确认本地消费者及当前行为。
- [x] 11.2 实现本簇行为并守住source-feature-map边界：Anthropic 桥接在最终映射目标为已有 DeepSeek 型号且未显式选择 effort 时 SHALL 使用已有合法默认 high。
- [x] 11.3 完成场景验收并保存真实失败/通过证据：映射后型号、无配置/空配置、显式 low/high/max/disabled、非DeepSeek、真实出站 JSON 与 requested/effective 日志。

## 12. F11 旧 Gemini JavaScript 客户端心跳兼容

- [x] 12.1 在实际实施基线重放目标与正常对照，确认本地消费者及当前行为。
- [x] 12.2 实现本簇行为并守住source-feature-map边界：已识别的 js-genai<1.32 客户端 SHALL 不收到会破坏其解析的 SSE 注释心跳；新版本继续当前心跳。
- [x] 12.3 完成场景验收并保存真实失败/通过证据：UA/X-Goog-Api-Client 两来源、1.30/1.31/1.32/2.x、非法版本、现有Go/Python、取消/空闲、真实TCP SSE保活与终态。

## 13. F12 AI Studio 历史工具调用的 thought signature

- [x] 13.1 在实际实施基线重放目标与正常对照，确认本地消费者及当前行为。
- [x] 13.2 实现本簇行为并守住source-feature-map边界：发往官方AI Studio兼容Chat端点的既有工具历史 SHALL 对缺失thought_signature补齐既有合法占位值，保留已有签名。
- [x] 13.3 完成场景验收并保存真实失败/通过证据：精确hostname/大小写/端口/恶意后缀、已有签名/缺省/空值、多个assistant及并行调用、call_id与原始body所有权、原生Chat/Responses/Anthropic回退实际出站JSON；其它来源字节不变。

## 14. 组合验收与记录

- [x] 14.1 完成backend unit/build/lint、相关race、实际HTTP/SSE/WS、SQLite/miniredis及固定quota/dedup/独立成本组合控制。
- [x] 14.2 按前端实际影响完成unit/typecheck/lint:check/build及桌面/移动浏览器；记录明确N/A依据。
- [x] 14.3 核对VERSION/依赖/schema/Ent/Wire/资源默认及旧19变更494任务/冻结历史/初始用户修改保护。
- [x] 14.4 完成严格OpenSpec、verification中的真实实施SHA/命令/计数/失败边界与最终文件哈希，仅在工作实际完成后勾选。

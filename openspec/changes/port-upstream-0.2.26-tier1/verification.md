# Verification（产品已实施）

通过 41/41 项。本轮详细命令、原始输出和边界见[实施记录](../../../docs/upstream-sync/implementation-0.2.26/README.md)。

| 字段 | 实际证据 |
|---|---|
| 实际实施起点 HEAD 与工作区 | `04aa2cb7c704ad16a7b8c7232812e043ae7fc133`，22 个已修改文件、255 个未跟踪文件。[状态](../../../docs/upstream-sync/implementation-0.2.26/initial-status.txt) · [哈希](../../../docs/upstream-sync/implementation-0.2.26/initial-hashes.json.gz) |
| 最终源与测试哈希 | 组合验收源与测试快照。[文件 SHA-256](../../../docs/upstream-sync/implementation-0.2.26/implementation-files.sha256) |
| 后端 unit/build/lint/race | 全量 55 个测试包，10885 顶层/22774 含子项，16 个既有跳过。embed 构建及 lint 通过。收尾变更和网络测试另有定向 race。[命令和日志](../../../docs/upstream-sync/implementation-0.2.26/README.md) |
| 实际 HTTP/SSE/WS/SQLite/miniredis | [场景和边界](../../../docs/upstream-sync/implementation-0.2.26/README.md) · [协议与 SQLite](../../../docs/upstream-sync/implementation-0.2.26/protocol.md) · [Claude 桥接额度](../../../docs/upstream-sync/implementation-0.2.26/F08.md) |
| 固定 quota、dedup、独立用户费和账号成本 | 合成账单使用真实 SQLite 的固定窗口、dedup 与用户和账号的独立成本控制通过。[结算场景](../../../docs/upstream-sync/implementation-0.2.26/protocol.md) |
| 前端与浏览器 | 2350 通过、2 跳过。typecheck、lint 和 build 通过。桌面 1440×900 与移动 390×700 Chrome 通过。[结果与范围](../../../docs/upstream-sync/implementation-0.2.26/README.md) |
| 版本、依赖、生成代码、旧 OpenSpec 与初始工作区 | 1.1.28、Go 1.27.4、SQLite 230、auth 21、Ent/Wire、资源默认及旧 19 个变更/494 项任务保留。模型广场现有修改仍在。[保护核对](../../../docs/upstream-sync/implementation-0.2.26/validation.json) |
| 原始失败、过程失败和最终通过 | [实际启动重放和修复过程](../../../docs/upstream-sync/implementation-0.2.26/README.md) |

| 簇 | 实际验收与证据 |
|---|---|
| F01 Codex 独立终端上下文 | 实际 TCP HTTP 及 WS passthrough/context pool 两轮通过，保留原始 terminal_info 文本与工具匹配规则。 |
| F02 Responses 历史参数与 assistant commentary | 对象/字符串/null 历史参数、相邻 commentary 与多模态内容、reasoning 和工具轮回归通过。 |
| F03 无 index 并行工具与截断终态 | 显式和缺省 index、并行顺序、终态和 usage 等协议回归通过。 |
| F04 Anthropic URL 图片转换及审核提取 | 实际 TCP 分别经 Chat 和 Responses 出站并接受审核请求，只提取当前用户轮。 |
| F05 原生 Claude 起始输出用量 | 断流及取消后的真实 SQLite 部分结算按观测量写入，dedup 和独立成本控制通过。 |
| F06 Gemini 空 metadata 不抹除用量 | 显式 0、空 metadata、SSE 聚合、SQLite 记账和既有 Ops 归因控制通过。 |
| F07 Antigravity 既有 Claude 转换完整性 | MCP 分组覆盖、身份行首变体、并行工具结果和图片顺序回归通过。 |
| F08 Claude OAuth 两个桥接入口的额度采样 | 实际 TCP、SQLite、miniredis 的两入口 24 子用例通过，含独立 7d/5h 与取消。 |
| F09 compact 失败事件的模型与必填时间 | TCP 严格 SSE 解码、模型、日期、序号及单次终态通过。 |
| F10 已有 DeepSeek 映射的默认 effort | 映射后出站 JSON、默认及已有显式 effort 策略均覆盖。 |
| F11 旧 Gemini JavaScript 客户端心跳兼容 | 实际 TCP 验证 UA 与 X-Goog-Api-Client 兼容、空闲心跳、最终用量与终态。 |
| F12 AI Studio 历史工具调用的 thought signature | 三个转发入口的实际出站构造验证签名、call_id、原 body 及其它来源。 |

# F01–F07 / S08 实施与验收

实施前用实际工作区运行冻结 overlay，见 `baseline.jsonl`。本组 13 个目标顶层用例失败，6 个正常对照通过。F05 的 `passthrough` 子用例也通过，失败来自标准解析器。首次单独无 `-tags unit` 的尝试漏跑 service overlay。随后尝试局部回置基线源码时撞到 S06 并行签名改动，最终以全组实际起点的 tagged 结果为准。

| 簇 | 改动与已验收路径 | 验收范围边界 |
|---|---|---|
| F01 | 扩展现有 raw-message 正规化。HTTP 原有唯一字段检查后执行，WS 首帧在 gate 后、连续帧在两种 ingress 处理中执行。原文保留为 user 文本，真实 call_id、namespace、空白、重复字段、escaped name 和大整数沿原有门禁。实际 TCP HTTP 混合首轮，以及实际 TCP/WS passthrough、context pool 两轮与历史调用配对通过。 | WS 改动只启用 terminal_info。 |
| F02 | typed Anthropic 历史与 Chat 历史均接受对象、字符串、null。工具轮前后相邻 commentary 按内容块归并，保持文字、图像、reasoning、参数大整数、并行/后续调用、工具媒体与结果顺序。无工具声明的 Chat、Anthropic 直接转换以及冻结探针。 | 验收走协议转换函数和现有套件，未新增独立 TCP 历史用例。 |
| F03 | 显式 index 与无 index 的 ID/匿名延续使用独立槽位。流式项和最终序号/ID 对齐，length 产生单次 response.incomplete 并保留 usage。已测相同、不同、空 ID，显式 index 交错及后补，JSON 参数、length/stop/tool_calls、重复 finalize。 | 流转换、SSE 序列与现有回归覆盖，未新增独立 TCP 截断用例。 |
| F04 | 现有 Anthropic→Responses/Chat 转换保留直接和工具结果 URL/inline 图片，审核收集当前直接用户图并保留去重和历史/工具循环边界。通过真实 TCP 调用 Messages，分别走 Responses 和 Chat 的实际出站 HTTP。真实审核 HTTP 只收到一个当前图，模型 HTTP 同时收到当前、历史和工具图。 | 网关、模型和审核三个 fixture 均绑定本地，图片 URL 只传字符串。 |
| F05 | 标准解析器保留正数起始 output_tokens，后续正累计覆盖；已有 passthrough 不改。断流标准 OAuth Forward 同时保留 5m/1h 与 Fast 读数。实际 native Messages TCP→SQLite，以及 Chat、Responses HTTP handler→SQLite，在断流、取消及重放下校验输出、余额、账号 quota 和 dedup。 | 上游使用可控 pipe 注入断流和取消；Chat/Responses 入站使用 Gin recorder。 |
| F06 | numeric Gemini counter，包括显式零和 IMAGE detail，才更新累计读数。JSON parser 正常对照、SSE 聚合空/null/非对象/实际零、既有 Ops 逐帧控制。Gemini Messages/Chat/native handler 的真实 SQLite 余额和 dedup 回归使用 usage 之后的空 metadata 帧，保持既有取消后记账。 | 聚合和 SQLite handler 分别跑，区分聚合 DTO 与实际落库读数。 |
| F07 | 只改匹配行首版本无关的 Codex 句。真实转换覆盖 Claude/Gemini 型号、Responses/Chat/Messages 与系统数组、普通提及和正文。MCP 分组 absent/typed nil/true/false 通过 transformer 实际请求体。并行工具结果连续，原提示及两图保留。 | 签名由既有 Antigravity 包回归覆盖。 |
| S08 | 在 JSON、Chat/Responses streaming/buffered 暴露上游 thinking 明细，显式零保留，负值不出现在输出，超总数截断为 output_tokens。起始/delta presence、cache 控制。共享真实 SQLite 部分结算 fixture 包含 thinking 明细，按总 output 检查用户余额、账号 quota 和重放。去除 thinking 明细后重放，用户与账号计费命令的成本完全相同。 | 计费仍读取总 output；明细仅用于协议输出。 |

验证日志：

- `protocol-focused.jsonl` 无失败，service 42 顶层 / 181 含子项，handler 21 顶层 / 69 含子项。
- 全量 apicompat/antigravity 为 627 顶层 / 1014 含子项（附加 F07 对照前的轮次）。日志 `/tmp/sub2api-026-protocol-apicompat-final.jsonl`。
- `protocol-probes-final.jsonl` 复跑本组全部冻结探针以及最后补的 F06 聚合和 F07 普通文本/工具图片对照，23 顶层 / 39 含子项通过。命令为 `go test -json -tags unit -overlay ../docs/upstream-sync/evidence-0.2.26/probes-overlay.json ./internal/pkg/apicompat ./internal/pkg/antigravity ./internal/service ./internal/handler -count=1 -run <组内用例与对照>`。
- `protocol-http.jsonl` 通过 4 顶层 / 23 含子项，覆盖最终 F04 本地三端 HTTP、F05 TCP→SQLite、F06 空 metadata SQLite、F01 两轮 WS，以及 S08 SQLite 比对。命令为 `go test -json -tags unit ./internal/handler -count=1 -run '^(TestAnthropicURLImagesReachModerationAndModelViaHTTP|TestCompatibilityPartialUsageSettlesDeletedKeyOnceSQLite|TestGeminiStreamAbortUsageQueueSettlesOnceSQLite|TestCodexTerminalContextRealWebSocketTurns)$'`。
- 中间测试编译检查发现辅助函数名和已有测试 helper 冲突，已重命名。空 reasoning 的兼容空 message 用例曾失败，保留旧空 message fallback 后全量 apicompat 通过。

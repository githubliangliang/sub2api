# Verification（产品已实施）

通过 44/44 项。本轮详细命令、原始输出和边界见[实施记录](../../../docs/upstream-sync/implementation-0.2.26/README.md)。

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
| S01 跨流片段恢复真实工具名 | 三条 SSE 出口的实际 TCP、25 个切分点、并行索引、转义、终止和有界缓存通过。 |
| S02 粘性会话终值原子写回 | 实际 TCP Messages、miniredis Lua、利润门跨重试重置、并发改绑、分组、TTL、取消和 5 秒尾写验证通过。 |
| S03 跨 failover 的请求级心跳计数 | 真实 TCP 三次 Responses 尝试和紧随心跳的 compact 终态通过。请求级计数与嵌套边界覆盖。 |
| S04 Sol/Terra 工具能力不匹配时换号 | 实际 Responses 调度、全池 400、只尝试有能力的上游及直接单账号 400 通过。 |
| S05 Antigravity 最终 reset 与配额耗尽换号 | 积分、最终 reset、Claude 修正、Gemini Responses 及双账号 TCP 全池耗尽通过。SQLite 验证两次 429、冷却、自定义 Ops 规则及零计费。 |
| S06 传输不可达与代理认证分开冷却 | TCP 不可达发生时产生 SQLite/outbox 短冷却，实测 selector 换号和恢复。认证及其它平台对照通过。 |
| S07 内容审核队列按需保留内存 | 单 P 冷/热测量、1 核/1 GiB 限制、扩容与并发消费、保留任务和一次性副作用回归通过。 |
| S08 Claude 桥接保留 reasoning token 明细 | JSON、SSE、缓冲桥接和 SQLite 对照确认 reasoning_tokens 是输出子集。 |
| S09 已有 Codex 型号的基础提示维护 | 冻结模板、型号别名、HTTP/WS、外部指令、生成身份覆盖。 |
| S10 已有账号配额刷新与精度 | 档位刷新与真实 admin HTTP 小数精度，浏览器长标签和本地结算控制通过。 |
| S11 现有提示浮层视口与滚动定位 | 桌面/移动 Chrome，四边、滚动/resize、长内容、键盘、dark 和卸载通过。 |
| S12 第三方首次建号的邮箱验证码 | 独立验证码、证明和邀请场景覆盖，LinuxDo/OIDC 桌面及移动回调页完成本地验证。 |
| S13 已有 Ops 错误详情的请求者展示 | 请求者与上游账号在请求详情同时展示，独立上游、迟到响应、payload 去重与返回覆盖。 |

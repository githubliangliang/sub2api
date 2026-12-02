# Verification（产品已实施）

通过 41/41 项。详细命令、原始日志、过程修复与边界见[实施记录](../../../docs/upstream-sync/implementation-0.2.27/README.md)。

| 字段 | 实际证据 |
|---|---|
| 实际实施起点 HEAD 与工作区 | `2957b1d670c0d8fbe323fd90e6b685d5b685449f`（VERSION `1.1.29`），由两个隔离 worktree Codex agent 并行开发并零冲突 3-way 合并。[状态](../../../docs/upstream-sync/implementation-0.2.27/initial-status.txt) · [起点事实](../../../docs/upstream-sync/implementation-0.2.27/initial-facts.json) |
| 最终源与测试哈希 | 组合验收 100 份源与测试文件快照（51 源 + 49 测试）。[文件 SHA-256](../../../docs/upstream-sync/implementation-0.2.27/implementation-files.sha256) |
| 后端 unit/build/lint/race | 全量 55 个测试包 **10,982 顶层 / 22,989 含子例通过**（16 既有跳过、0 失败）；8 包定向 `-race` **1,323 顶层 / 2,411 含子例通过**；`golangci-lint` **0 issues**；`embed` 单二进制构建通过（121,946,272 B，输出 `Sub2API 1.1.29`）。[全量日志](../../../docs/upstream-sync/implementation-0.2.27/backend-full-unit.json) · [竞态汇总](../../../docs/upstream-sync/implementation-0.2.27/race-final-summary.json) · [lint 日志](../../../docs/upstream-sync/implementation-0.2.27/golangci-lint-final.log) |
| 实际 HTTP/SSE/WS/SQLite/miniredis | 实际本地 HTTP/SSE/WS 与 TLS HTTP/2、SQLite、miniredis 场景全部通过。[实施记录](../../../docs/upstream-sync/implementation-0.2.27/README.md) |
| 固定 quota、dedup、独立用户费和账号成本 | 真实 SQLite `UsageBillingDedup`/`FixedWindow`/`QuotaWindow` 与独立账号成本控制在全量 unit 与 `-race` 下均通过。[竞态汇总](../../../docs/upstream-sync/implementation-0.2.27/race-final-summary.json) |
| 前端与浏览器 | `typecheck` / `lint:check` / `build` 0 错；全量 Vitest **302 文件 2,360 通过 / 2 既有跳过**；critical **179 通过 / 2 既有跳过**；桌面（1440×900）与移动（390×700）真实 Chrome 验证实际 `dist` 产物 F10/F11/F12 通过，0 `pageerror`。[前端门禁](../../../docs/upstream-sync/implementation-0.2.27/frontend-checks.json) · [浏览器验收](../../../docs/upstream-sync/implementation-0.2.27/browser-acceptance.json) |
| 依赖与 1C1G 资源核验 | 本批不改任何依赖；与第二档组合时 MVS 仅 S09 升级 `golang.org/x/image v0.45.0`，64MiB/40MiB/8MiB/120s 默认不变。[依赖核验](../../../docs/upstream-sync/implementation-0.2.27/deps-and-lint.json) |
| 版本、schema、生成代码与旧 OpenSpec 保护 | VERSION `1.1.29`、Go `1.27.4`、SQLite `230`、auth `21`、Ent/Wire、冻结 `source-baseline.md`/`source-feature-map.md`/`evidence-0.2.27/` 及旧 21 活动变更 / 579 完成任务全部保持。[范围校验](../../../docs/upstream-sync/implementation-0.2.27/validation.json) |
| 原始失败、过程失败和最终通过 | 保留合并签名衔接、旧测试断言适配与 F01 `\u` 门禁加固完整过程。[实施记录 §2](../../../docs/upstream-sync/implementation-0.2.27/README.md#2-独立验收发现与修复过程保留原始失败) |
| 严格 OpenSpec 与最终提交/范围复验 | `openspec validate port-upstream-0.2.27-tier1 --strict` 退出 0；经用户授权随本次本地提交保存，未执行 push/release/archive。[范围校验](../../../docs/upstream-sync/implementation-0.2.27/validation.json) |

| 簇 | 实际验收与证据 |
|---|---|
| F01 Codex 任意 agent 命名空间独立上下文归一化 | `openai_page_context_test.go`、`openai_page_context_024_test.go`、`openai_page_context_http_test.go` 与 HTTP/WS 入口验证 `browser_tabs`、任意合法/非法标签名、`\u` 转义键、已知 9 类格式与真实 `call_id` 保留，unit + `-race` 通过。 |
| F02 Codex WS 入站字符串 input 归一化为列表 | `openai_ws_string_input_test.go` 与 `openai_ws_forwarder_ingress.go` 验证非空/空白字符串、数组/null、Codex OAuth vs API Key 及客户端原载荷保真，unit + `-race` 通过。 |
| F03 Responses 转 Anthropic 时确保 max_tokens 大于 thinking 预算 | `responses_to_anthropic_thinking_budget_test.go` 验证 `high`/`max`/`xhigh` 自动抬高至 `budget+1000`、`medium`/显式足够大值及 `claude-opus-5-5` adaptive 模型不变，unit + `-race` 通过。 |
| F04 客户端可见 failed/error 事件剥离 misalignment 安全审查详情 | `openai_gateway_failed_event_sanitize_test.go` 与 `openai_ws_failed_event_safety_review_test.go` 覆盖 SSE、非流式 JSON、透传聚合、WS ingress/v2/bridge/passthrough 全路径与零分配快路径，unit + `-race` 通过。 |
| F05 Grok OAuth 调度元数据投影保留 subscription_tier | `scheduler_cache_unit_test.go` 验证 live JWT 优先、存储兜底、非 Grok/API Key 不污染、绝不复制 `access_token`/`refresh_token` 及本地媒体准入分类，unit + `-race` 通过。 |
| F06 Codex 独立搜索 alpha/search 的 API Key 400 换号 | `internal/handler/openai_alpha_search_test.go` 与 `internal/service/openai_alpha_search_test.go` 验证 API Key 端点 400 换号不罚健康、全耗尽透传、`cyber_policy`/上下文超限与既有 `server_is_overloaded` 优先级，unit + `-race` 通过。 |
| F07 联网搜索模拟 Tavily Bearer 鉴权与管理端测试错误透传 | `tavily_test.go`、`manager_testsearch_test.go`、`setting_handler_websearch_emulation_test.go` 验证 Bearer 头、无 body `api_key`、多源失败聚合与管理端 HTTP 400 错误原因返回，unit + `-race` 通过。 |
| F08 Gemini Vertex 工具参数 Schema 白名单与约束降级 | `gemini_messages_tool_schema_test.go` 与 `gemini_messages_compat_service_test.go` 验证 Vertex 白名单字段/format、`oneOf→anyOf`/`const→enum`、确定性 `[Constraint: ...]` 描述与源对象零变异，unit + `-race` 通过。 |
| F09 Antigravity 渠道定价同步补齐映射 Gemini 模型 | `pricing_service_test.go` 与 `channel_handler.go` 验证 `antigravity` 含 `anthropic` + `DefaultAntigravityModelMapping` 的 `gemini-*`（排序去重）且不引入缺失平台/未选型号，unit + `-race` 通过。 |
| F10 生成的 Codex config.toml 移除上游已废弃配置项 | `UseKeyModal.spec.ts`（25/25）及桌面/移动真实 Chrome 验证 OpenAI HTTP/WS/Grok/路由模板无废弃键并输出 `[sandbox_workspace_write]\nnetwork_access = true`。 |
| F11 Antigravity Refresh Token 批量导入保留已有额外选项 | `CreateAccountModal.spec.ts`（28/28）及桌面/移动真实 Chrome 验证 `/admin/accounts` 勾选 `Use in /v1/messages` 后 RT 导入 POST 携带 `extra.mixed_scheduling === true`。 |
| F12 管理端用量 Excel 导出补齐图片费用明细并保持数值类型 | `admin/__tests__/UsageView.spec.ts`（20/20）及桌面/移动真实 Chrome 实际下载解析 `.xlsx` 确认含 `Image Input Cost`/`Image Output Cost` 列且 6 项费用均为 `number` 类型。 |

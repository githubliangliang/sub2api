# Tasks（实施记录，41/41 完成）

## 1. 冻结真实实施起点

- [x] 1.1 核对真实 HEAD/工作区、来源与旧任务/历史保护，保存实施初始哈希；不回写 source-baseline。

## 2. F01 Codex 任意 agent 命名空间独立上下文归一化

- [x] 2.1 在实际实施基线重放目标与正常对照，确认本地消费者及当前行为。
- [x] 2.2 实现本簇行为并守住 source-feature-map 边界：任意无 call_id 的 agent 命名空间独立 function_call_output 上下文 SHALL 转为保留原文的非可信 user 上下文消息，已知名称保留原有格式校验，未知名称仅在匹配安全标签正则时嵌入标签名否则回落 agent_context。
- [x] 2.3 完成场景验收并保存真实失败/通过证据：browser_tabs、任意未知合法/非法标签名、转义键/值、已知 9 类名称格式校验、HTTP 与 WS 入站首轮及历史回放；真实 call_id、非 agent 命名空间、重复 JSON 字段与大整数保持现有边界。

## 3. F02 Codex WS 入站字符串 input 归一化为列表

- [x] 3.1 在实际实施基线重放目标与正常对照，确认本地消费者及当前行为。
- [x] 3.2 实现本簇行为并守住 source-feature-map 边界：发往 Codex 原生上游 WS 的 response.create 载荷若 input 为字符串 SHALL 仅对上游副本转为与 HTTP 路径一致的列表形式（非空字符串转单条 user message，空白转 []），会话内保留的原始客户端载荷不变。
- [x] 3.3 完成场景验收并保存真实失败/通过证据：非空字符串、空白字符串、数组/缺失/null input、Codex OAuth vs OpenAI API Key 账号、跨轮前缀比对与 HTTP bridge 路径原载荷保真、真实 WS 本地联调。

## 4. F03 Responses 转 Anthropic 时确保 max_tokens 大于 thinking 预算

- [x] 4.1 在实际实施基线重放目标与正常对照，确认本地消费者及当前行为。
- [x] 4.2 实现本簇行为并守住 source-feature-map 边界：Responses 转 Anthropic 在 thinking.type 为 enabled 且 max_tokens 不大于 positive budget_tokens 时 SHALL 自动抬高 max_tokens 至 budget_tokens + 1000。
- [x] 4.3 完成场景验收并保存真实失败/通过证据：缺省 max_output_tokens 的 low/medium/high/max/xhigh、显式较小与足够大的 max_output_tokens、adaptive 思考模型（如 claude-opus-5-5）、无 thinking 请求、以及客户端原始请求不越界。

## 5. F04 客户端可见 failed/error 事件剥离 misalignment 安全审查详情

- [x] 5.1 在实际实施基线重放目标与正常对照，确认本地消费者及当前行为。
- [x] 5.2 实现本簇行为并守住 source-feature-map 边界：面向客户端的 response.failed、error 事件及非流式 failed Responses JSON SHALL 剥离 error.misalignment 与 response.error.misalignment，保留稳定的 status/code/message；不含关键字时零分配原样返回。
- [x] 5.3 完成场景验收并保存真实失败/通过证据：SSE（含 data 无 type 仅由 event 行指定）、非流式 JSON、WS ingress、WS v2、WS HTTP bridge、WS v2 passthrough 全 6 条出口；双路径嵌套、保留其它字段、非 failed 事件原样透传、容量降载脱敏与现有错误规则回归。

## 6. F05 Grok OAuth 调度元数据投影保留 subscription_tier

- [x] 6.1 在实际实施基线重放目标与正常对照，确认本地消费者及当前行为。
- [x] 6.2 实现本簇行为并守住 source-feature-map 边界：Grok OAuth 账号写入调度元数据投影时 SHALL 保留按 live JWT 优先、credentials.subscription_tier 兜底解析出的 subscription_tier，同时绝不复制 access_token 等敏感凭据。
- [x] 6.3 完成场景验收并保存真实失败/通过证据：JWT 数值/字符串 tier 优先于存储 tier、无 JWT 回退存储 tier、空值不污染 Credentials、非 Grok/API Key 不受影响、access_token 绝不进入元数据、Grok 媒体准入与 free 软门控端到端验证。

## 7. F06 Codex 独立搜索 alpha/search 的 API Key 400 换号

- [x] 7.1 在实际实施基线重放目标与正常对照，确认本地消费者及当前行为。
- [x] 7.2 实现本簇行为并守住 source-feature-map 边界：API Key 账号访问独立 alpha/search 返回非请求级（非 cyber_policy 且非上下文超限）HTTP 400 时 SHALL 触发换号且不惩罚账号健康，全部耗尽时透传最后一次上游响应且不计费。
- [x] 7.3 完成场景验收并保存真实失败/通过证据：API Key 一般 400 换号成功、多号全 400 透传最后响应体/头、cyber_policy 与 context_length 400 不换号直接透传、OAuth 账号原行为不变、不写账号失败调度结果、真实 HTTP 与 SQLite 零计费验证。

## 8. F07 联网搜索模拟 Tavily Bearer 鉴权与管理端测试错误透传

- [x] 8.1 在实际实施基线重放目标与正常对照，确认本地消费者及当前行为。
- [x] 8.2 实现本簇行为并守住 source-feature-map 边界：Tavily 联网搜索 SHALL 使用 Authorization: Bearer 鉴权头且不在 JSON body 中发送 api_key；管理端 TestSearch 与测试端点在提供商失败时 SHALL 返回具体失败原因而非吞错。
- [x] 8.3 完成场景验收并保存真实失败/通过证据：Tavily 请求头与请求体字段断言、多提供商依次失败聚合错误、前失败后成功降级通过、空查询/无可用提供商边界、管理端 HTTP 400 响应不泄露敏感密钥、现有 websearch 取消回归。

## 9. F08 Gemini Vertex 工具参数 Schema 白名单与约束降级

- [x] 9.1 在实际实施基线重放目标与正常对照，确认本地消费者及当前行为。
- [x] 9.2 实现本簇行为并守住 source-feature-map 边界：Gemini/Vertex 工具声明清洗 SHALL 仅保留 Vertex AI v1 Schema 白名单字段与按类型合法的 format，将无 anyOf 的 oneOf 折叠为 anyOf、const 折算为 enum，并把被移除的非 $ 约束确定性追加到 description。
- [x] 9.3 完成场景验收并保存真实失败/通过证据：propertyNames/additionalItems/unevaluatedProperties/const/oneOf/allOf/defs/非法与合法 format、嵌套 properties/items/anyOf、description 排序确定性（稳定缓存前缀）、既有 Gemini/Claude 工具转换回归。

## 10. F09 Antigravity 渠道定价同步补齐映射 Gemini 模型

- [x] 10.1 在实际实施基线重放目标与正常对照，确认本地消费者及当前行为。
- [x] 10.2 实现本簇行为并守住 source-feature-map 边界：Antigravity 渠道同步定价模型列表 SHALL 同时包含 litellm_provider 为 anthropic 的条目及定价目录中受 DefaultAntigravityModelMapping 支持的 gemini-* 条目，结果排序且去重。
- [x] 10.3 完成场景验收并保存真实失败/通过证据：antigravity 含 claude-* 与已映射 gemini-*、排除未映射 gemini-*、anthropic/openai/gemini/grok 平台行为不变、非法/空 platform 400、既有渠道定价 API 与模型广场人工价回归。

## 11. F10 生成的 Codex config.toml 移除上游已废弃配置项

- [x] 11.1 在实际实施基线重放目标与正常对照，确认本地消费者及当前行为。
- [x] 11.2 实现本簇行为并守住 source-feature-map 边界：前端为 API Key 生成的 Codex config.toml 模板 SHALL 不再输出已被 Codex 移除的顶层键（disable_response_storage、windows_wsl_setup_acknowledged、network_access = "enabled"），并在 OpenAI HTTP/WS 模板中输出 [sandbox_workspace_write] network_access = true。
- [x] 11.3 完成场景验收并保存真实失败/通过证据：OpenAI HTTP、OpenAI WS、Grok 及 DeepSeek/路由 Codex 模板全部断言通过，保留已有 reasoningEffortLine、codexLocalCatalogToml、base_url 与 OpenCode 配置回归，桌面/移动弹窗验证。

## 12. F11 Antigravity Refresh Token 批量导入保留已有额外选项

- [x] 12.1 在实际实施基线重放目标与正常对照，确认本地消费者及当前行为。
- [x] 12.2 实现本簇行为并守住 source-feature-map 边界：Antigravity 通过单个或多个 Refresh Token 导入创建账号时 SHALL 通过 buildAntigravityExtra() 保留用户勾选的 mixed_scheduling / allow_overages 等额外选项。
- [x] 12.3 完成场景验收并保存真实失败/通过证据：单条与批量 refresh token 导入勾选/未勾选 mixed_scheduling 与 allow_overages、部分失败汇总与其余字段（notes/proxy/groups/concurrency/priority/rate_multiplier/expires_at）保真，真实表单交互验证。

## 13. F12 管理端用量 Excel 导出补齐图片费用明细并保持数值类型

- [x] 13.1 在实际实施基线重放目标与正常对照，确认本地消费者及当前行为。
- [x] 13.2 实现本簇行为并守住 source-feature-map 边界：管理端用量 Excel 导出 SHALL 包含图片输入费用与图片输出费用列，并将输入/输出/图片输入/图片输出/缓存读取/缓存写入费用以数值类型导出。
- [x] 13.3 完成场景验收并保存真实失败/通过证据：含图片费用与纯文本记录导出列对齐、数值类型校验（typeof === 'number'）、缺省值默认 0、既有分页/重试/取消/文件名与筛选参数回归、真实浏览器导出触发。

## 14. 组合验收与记录

- [x] 14.1 完成 backend unit/build/lint、相关 `-race`、实际 HTTP/SSE/WS、SQLite/miniredis 及固定 quota/dedup/独立成本组合控制。
- [x] 14.2 按前端实际影响完成 unit/typecheck/lint:check/build 及桌面/移动浏览器；若无前端改动则记录明确 N/A 依据。
- [x] 14.3 核对 VERSION/依赖/schema/Ent/Wire/资源默认及旧 21 变更 579 任务/冻结历史保护。
- [x] 14.4 完成严格 OpenSpec、verification 中的真实实施 SHA/命令/计数/失败边界与最终文件哈希，仅在工作实际完成后勾选。

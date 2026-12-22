## ADDED Requirements

### Requirement: F01 Codex 默认回退版本基线与自动同步下限

Codex 默认回退客户端版本 SHALL 达到内嵌模型最低版本基线（0.177.3），自动同步版本低于基线时 SHALL 忽略并回退，同时保留管理员手动覆写。

#### Scenario: F01 acceptance 1

- **WHEN** 执行验收条件「默认回退版本不低于已内嵌 GPT-6.3 Astra 最低版本要求」
- **THEN** 系统满足该条件并保存独立验收证据

#### Scenario: F01 acceptance 2

- **WHEN** 执行验收条件「低于基线的自动同步版本被忽略，人工显式配置覆写保持生效」
- **THEN** 系统满足该条件并保存独立验收证据

### Requirement: F02 Responses SSE 空 data 心跳事件过滤

Responses SSE JSON 文档扫描器 SHALL 在解码前丢弃空 data: 与 keepalive 心跳帧，保留后续有效事件与终态。

#### Scenario: F02 acceptance 1

- **WHEN** 执行验收条件「包含空 data: 与 event: keepalive 的 SSE 流不产生空事件或解码错误」
- **THEN** 系统满足该条件并保存独立验收证据

#### Scenario: F02 acceptance 2

- **WHEN** 执行验收条件「正常多行 data JSON 事件与 response.completed 终态保持不变」
- **THEN** 系统满足该条件并保存独立验收证据

### Requirement: F03 OpenAI token 计数转发接入响应体大小上限

OpenAI `/responses/input_tokens` 与兼容 Anthropic count_tokens 转发 SHALL 使用有界响应体读取，超出上限返回对应平台过长错误而非无界读入内存。

#### Scenario: F03 acceptance 1

- **WHEN** 执行验收条件「正常大小的 token 计数响应保持原样返回」
- **THEN** 系统满足该条件并保存独立验收证据

#### Scenario: F03 acceptance 2

- **WHEN** 执行验收条件「超限上游响应体在两种计数入口均被截断并映射为对应过长错误」
- **THEN** 系统满足该条件并保存独立验收证据

### Requirement: F04 官方 OpenAI Platform API Key 连通性测试走标准 Responses 请求

官方 api.openai.com OpenAI API Key 账号连通性测试 SHALL 发送标准 Responses 请求，不附带 Codex 专用 instructions 与探针头；OAuth 与第三方中转保持原探测方式。

#### Scenario: F04 acceptance 1

- **WHEN** 执行验收条件「官方 OpenAI API Key 测试请求不携带 Codex instructions 与探针头」
- **THEN** 系统满足该条件并保存独立验收证据

#### Scenario: F04 acceptance 2

- **WHEN** 执行验收条件「OpenAI OAuth 与自定义中转地址账号维持既有探测行为」
- **THEN** 系统满足该条件并保存独立验收证据

### Requirement: F05 Grok 异步视频任务超时与队列溢出计费归属修复

Grok 异步视频完成态记账 SHALL 使用强制用量任务队列并在写入失败时以脱离父取消的短超时上下文释放计费认领，避免超时或满队永久锁死计费。

#### Scenario: F05 acceptance 1

- **WHEN** 执行验收条件「记录用量超时后仍使用独立短超时上下文释放 Grok 视频计费认领」
- **THEN** 系统满足该条件并保存独立验收证据

#### Scenario: F05 acceptance 2

- **WHEN** 执行验收条件「异步视频完成态用量通过强制队列提交，不因普通队列满静默丢弃」
- **THEN** 系统满足该条件并保存独立验收证据

### Requirement: F06 Anthropic 服务端内置工具过滤（Chat Completions 与 Responses）

Anthropic 转 Chat Completions 与转 Responses SHALL 过滤 code_execution、web_fetch、advisor、tool_search 等服务端内置工具，并同步清理失效 tool_choice；不引入缺失的本地 tool_search 框架。

#### Scenario: F06 acceptance 1

- **WHEN** 执行验收条件「服务端内置工具不再以客户端 function 形式透传至 Chat Completions 或 Responses」
- **THEN** 系统满足该条件并保存独立验收证据

#### Scenario: F06 acceptance 2

- **WHEN** 执行验收条件「自定义函数工具保持原样，全部工具被过滤或命名指向服务端工具时正确清理 tool_choice」
- **THEN** 系统满足该条件并保存独立验收证据

### Requirement: F07 Anthropic 兼容路径对话中途 system/developer 原位保留

Responses 转 Anthropic 请求 SHALL 将对话中途出现的 system/developer 消息保留在原位并转为 `<system-reminder>`，仅聚合开篇系统消息到顶层 system。

#### Scenario: F07 acceptance 1

- **WHEN** 执行验收条件「开篇 system/developer 仍归入顶层 system 字段」
- **THEN** 系统满足该条件并保存独立验收证据

#### Scenario: F07 acceptance 2

- **WHEN** 执行验收条件「对话中途 system/developer 不再改写顶层 system，原位保留以保护提示词缓存」
- **THEN** 系统满足该条件并保存独立验收证据

### Requirement: F08 Anthropic Vertex 服务账号 count_tokens 前置返回 404

Anthropic Vertex 服务账号收到 `/v1/messages/count_tokens` 时 SHALL 在发往上游前直接返回 404，避免向 api.anthropic.com 发送 Google 令牌触发 401 停号。

#### Scenario: F08 acceptance 1

- **WHEN** 执行验收条件「Vertex 服务账号调用 count_tokens 不产生外部上游请求且直接返回 404」
- **THEN** 系统满足该条件并保存独立验收证据

#### Scenario: F08 acceptance 2

- **WHEN** 执行验收条件「普通 Anthropic API Key/OAuth 账号 count_tokens 与 Bedrock 保护行为保持不变」
- **THEN** 系统满足该条件并保存独立验收证据

### Requirement: F09 OpenAI 兼容 Messages 流式出字后中断发送 SSE error

OpenAI 兼容 `/v1/messages` 流式响应在已输出部分内容后遇读错或缺失终态事件时 SHALL 向客户端发送 SSE `event: error` 并记录 Ops 错误。

#### Scenario: F09 acceptance 1

- **WHEN** 执行验收条件「出字后上游中断或缺失终态时客户端收到合法 SSE error 事件并落盘 Ops 诊断」
- **THEN** 系统满足该条件并保存独立验收证据

#### Scenario: F09 acceptance 2

- **WHEN** 执行验收条件「正常完成流与出字前可切号错误保持原有语义」
- **THEN** 系统满足该条件并保存独立验收证据

### Requirement: F10 Chat Completions 转 Responses 保留 refusal 与 content_filter

Chat Completions 转 Responses SHALL 在流式与非流式路径保留 refusal 内容与 content_filter 原因，且拒绝/过滤场景不再将 reasoning 回退合成为正文。

#### Scenario: F10 acceptance 1

- **WHEN** 执行验收条件「非流式与流式 refusal 完整输出对应 refusal 内容项与事件序列」
- **THEN** 系统满足该条件并保存独立验收证据

#### Scenario: F10 acceptance 2

- **WHEN** 执行验收条件「finish_reason 为 content_filter 时保留拒绝状态且不误把 reasoning 当普通输出」
- **THEN** 系统满足该条件并保存独立验收证据

### Requirement: F11 粘性会话 failover 回到原绑定账号不强制按缓存计费

粘性会话触发 failover 后若最终仍由原绑定账号完成服务，网关 SHALL 不再启用 ForceCacheBilling 强制将 input_tokens 改计为缓存读。

#### Scenario: F11 acceptance 1

- **WHEN** 执行验收条件「failover 切换至非原绑定账号时仍按既有策略处理 ForceCacheBilling」
- **THEN** 系统满足该条件并保存独立验收证据

#### Scenario: F11 acceptance 2

- **WHEN** 执行验收条件「failover 回到原绑定账号服务时按真实上游用量计费，不强制改写缓存计费」
- **THEN** 系统满足该条件并保存独立验收证据

### Requirement: F12 低余额通知基于数据库 8 位量化扣费精确判定跨阈值

低余额通知 SHALL 基于数据库实际 8 位量化扣费后的余额变更判定是否跨越阈值，消除 float64 精度误差导致的漏发或误发。

#### Scenario: F12 acceptance 1

- **WHEN** 执行验收条件「临界扣费恰好跨过阈值时可靠触发一次通知，恰好停在阈值之上不误发」
- **THEN** 系统满足该条件并保存独立验收证据

#### Scenario: F12 acceptance 2

- **WHEN** 执行验收条件「与既有扣费事件去重及 SQLite 量化扣费口径保持一致」
- **THEN** 系统满足该条件并保存独立验收证据

### Requirement: F13 Web 搜索淘汰关闭空闲连接与风控 error 过滤排除 cyber_policy

Web 搜索客户端缓存淘汰 SHALL 调用 CloseIdleConnections 释放底层空闲连接；既有内容审查日志 SQLite `error` 筛选 SHALL 排除 `cyber_policy` 动作记录（不引入 #9562 其余风控新功能）。

#### Scenario: F13 acceptance 1

- **WHEN** 执行验收条件「WebSearch 客户端缓存淘汰旧映射时关闭空闲 HTTP 连接」
- **THEN** 系统满足该条件并保存独立验收证据

#### Scenario: F13 acceptance 2

- **WHEN** 执行验收条件「风控日志按 error 筛选不再返回 action='cyber_policy' 的记录，hit/blocked/pass 筛选保持不变」
- **THEN** 系统满足该条件并保存独立验收证据

### Requirement: F14 Gemini 与 Antigravity 既有轻量正确性修复

直连 Gemini/Antigravity 兼容请求 SHALL 剥离首行 `x-anthropic-billing-header`；Antigravity schema `allOf` required SHALL 按确定顺序输出；Gemini/Antigravity OAuth 重试等待 SHALL 响应 context 取消；Antigravity SHALL 识别 `g1-plus-tier` 为付费套餐。

#### Scenario: F14 acceptance 1

- **WHEN** 执行验收条件「直连 Gemini 兼容请求不再向 systemInstruction 泄露计费标记行」
- **THEN** 系统满足该条件并保存独立验收证据

#### Scenario: F14 acceptance 2

- **WHEN** 执行验收条件「allOf required 合并结果确定性稳定，OAuth 重试等待遇 ctx 取消立即退出」
- **THEN** 系统满足该条件并保存独立验收证据

#### Scenario: F14 acceptance 3

- **WHEN** 执行验收条件「Antigravity 将 g1-plus-tier 映射为 Plus 付费套餐并保留既有档位」
- **THEN** 系统满足该条件并保存独立验收证据

### Requirement: F15 异步生图终态幂等 CAS 与订阅进度快照归一化

异步生图任务终态写入与上传认领 SHALL 通过 Redis CAS 保证幂等，避免晚到失败覆盖已完成状态或重复上传；用户订阅进度 SHALL 基于归一化过期窗口快照计算且消除 N+1 查询。

#### Scenario: F15 acceptance 1

- **WHEN** 执行验收条件「已完成异步生图任务不被晚到失败覆写，并发上传仅单一认领方成功」
- **THEN** 系统满足该条件并保存独立验收证据

#### Scenario: F15 acceptance 2

- **WHEN** 执行验收条件「过期订阅窗口在进度查询中正确清零显示，无多余逐条数据库查询且前端类型兼容」
- **THEN** 系统满足该条件并保存独立验收证据

### Requirement: F16 管理后台设置/描述清空与前端生命周期及 PWA 修复

管理后台旧设置页 SHALL 仅提交已修改的安全开关且后端省略 totp_enabled 时保留原值用于审计；渠道/透传规则/TLS 配置编辑 SHALL 允许清空描述；API Key 用量页卸载 SHALL 停止环形动画；前端 SHALL 提供 manifest.webmanifest 修复 iOS PWA 独立窗口跳转。

#### Scenario: F16 acceptance 1

- **WHEN** 执行验收条件「设置页保存非安全项时不覆写未改安全开关，后端省略 totp_enabled 不误记关闭审计」
- **THEN** 系统满足该条件并保存独立验收证据

#### Scenario: F16 acceptance 2

- **WHEN** 执行验收条件「三处管理弹窗清空 description 可持久化清空；KeyUsageView 卸载后不再触发动画回调」
- **THEN** 系统满足该条件并保存独立验收证据

#### Scenario: F16 acceptance 3

- **WHEN** 执行验收条件「前端输出有效 manifest.webmanifest 且 index.html 正确引用」
- **THEN** 系统满足该条件并保存独立验收证据

### Requirement: F17 Redis 集成测试夹具显式就绪等待

通用 `//go:build integration` 的限流中间件 Redis 集成测试 SHALL 显式等待就绪日志与监听端口，避免容器未就绪导致的偶发失败，且不升级依赖版本。

#### Scenario: F17 acceptance 1

- **WHEN** 执行验收条件「rate_limiter_integration_test.go 使用显式 Redis 就绪等待策略并可编译通过」
- **THEN** 系统满足该条件并保存独立验收证据

#### Scenario: F17 acceptance 2

- **WHEN** 执行验收条件「仅将已有 testcontainers-go 依赖转为直接声明，无模块版本变更」
- **THEN** 系统满足该条件并保存独立验收证据

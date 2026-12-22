# Why

上游 v0.2.30 与 v0.2.31 包含一批高价值 Claude Code OAuth 防风控、Anthropic 透传切号、Codex OAuth/WS 协议与缓存修复、Grok reasoning、粘性会话回滚、流内错误与确定性 400 归类、账号缓存竞态、OpenAI 吊销令牌停调、Gemini 协议/用量及计费/管理 UI 修复，因本地结构差异或 SQLite/简易模式边界需手工适配。

# What Changes

| 簇 | 来源 | 行为 |
|---|---|---|
| S01 | #9573 | Claude OAuth 禁止透传与持久化 claude-desktop-3p 标识 |
| S02 | #9522 | Anthropic 透传流式带内 SSE 错误触发错误策略与首字前切号 |
| S03 | #8527, #9596 | 官方 Anthropic API Key 标准连通性测试与 BetaPolicy 评估 |
| S04 | #9465 | GPT-6.2/6.3 Codex OAuth system 转 developer 与可缓存默认前缀 |
| S05 | #9604 | Codex OAuth 保留 max_output_tokens 与兼容路径 400 剥离重试 |
| S06 | #9572 | Codex OAuth 与 400 重试剥离 prompt_cache_breakpoint |
| S07 | #9503 | OpenAI WebSocket 帧保留 additional_tools 与 item_reference 原生 UUID |
| S08 | #9541 | OpenAI OAuth Responses 从显式会话头派生稳定 prompt_cache_key |
| S09 | #9445 | Responses 含 WS 与 Chat 回退按分组策略准确记录实际转发推理强度 |
| S10 | #9499, #9537 | WS 候选拒绝隔离与网关转发失败回滚试探性粘性会话绑定 |
| S11 | #9471, #9384 | OpenAI 流内失败临时不可调度规则与确定性客户端错误 400 归类 |
| S12 | #9470 | Chat Completions 原始透传与 CC 回退流式接入空闲超时 |
| S13 | #9523 | Grok Responses reasoning 补齐 summary 并在去密文重试后丢弃空推理项 |
| S14 | #9553, #9371 | 账号映射/请求头缓存并发竞态修复与 Anthropic 分组 Codex 图片输入声明 |
| S15 | #9557 | OpenAI 额度刷新遇已吊销令牌标错停调与前端 401 隔离（SQLite 适配） |
| S16 | #9419, #9420, #9437, #9594 | Gemini 与 Antigravity 发现/思考档位/亚秒重试/累计用量修复 |
| S17 | #9597, #9322, #9406, #9432, #9598, #9595 | 独立生图倍率/GLM-5.4 兜底价与管理后台兼容修复 |

# Impact

沿用 SQLite-only/miniredis/simple mode、固定配额窗口、usage dedup 与 1C1G 资源默认。含 3 项破坏性语义变更（S11 确定性客户端错误 502→400；S17 独立生图倍率与 glm-5.4 兜底价）；S15 须改用 SQLite 语法；S17 #9598 不引入本地不存在的 `/monitor` 死链。评估阶段不修改产品、VERSION、schema、依赖或生成代码。

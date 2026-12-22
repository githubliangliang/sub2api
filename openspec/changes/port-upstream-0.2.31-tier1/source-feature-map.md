# 来源与行为映射

| 簇 | 来源 | 行为 |
|---|---|---|
| F01 | #9469 | Codex 默认回退版本基线与自动同步下限 |
| F02 | #9601 | Responses SSE 空 data 心跳事件过滤 |
| F03 | #9580 | OpenAI token 计数转发接入响应体大小上限 |
| F04 | #9477 | 官方 OpenAI Platform API Key 连通性测试走标准 Responses 请求 |
| F05 | #9600 | Grok 异步视频任务超时与队列溢出计费归属修复 |
| F06 | #9493, #9574 | Anthropic 服务端内置工具过滤（Chat Completions 与 Responses） |
| F07 | #9336 | Anthropic 兼容路径对话中途 system/developer 原位保留 |
| F08 | #9504 | Anthropic Vertex 服务账号 count_tokens 前置返回 404 |
| F09 | #9440 | OpenAI 兼容 Messages 流式出字后中断发送 SSE error |
| F10 | #9411 | Chat Completions 转 Responses 保留 refusal 与 content_filter |
| F11 | #9473 | 粘性会话 failover 回到原绑定账号不强制按缓存计费 |
| F12 | #9468 | 低余额通知基于数据库 8 位量化扣费精确判定跨阈值 |
| F13 | #9581, #9562 | Web 搜索淘汰关闭空闲连接与风控 error 过滤排除 cyber_policy |
| F14 | #9439, #9435, #9583, #9586 | Gemini 与 Antigravity 既有轻量正确性修复 |
| F15 | #9554, #9602 | 异步生图终态幂等 CAS 与订阅进度快照归一化 |
| F16 | #9556, #9513, #9491, #9430 | 管理后台设置/描述清空与前端生命周期及 PWA 修复 |
| F17 | #9442 | Redis 集成测试夹具显式就绪等待 |

F06 舍弃 #9574 本地缺失的 `anthropic_tool_search.go` hunks；F13 仅从 #9562 切片 1 行既有 SQLite `cyber_policy` 过滤缺陷，不携带 #9562 其余风控新功能；F17 仅将已有 `testcontainers-go` 从 indirect 转为直接声明，无版本变更。

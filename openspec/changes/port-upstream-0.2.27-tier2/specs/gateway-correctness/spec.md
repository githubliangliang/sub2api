## ADDED Requirements

### Requirement: v0.2.27 S04 429/503 限流与号池冷却响应返回有上限 Retry-After

显式非 capacity-shed 上游 429 及全池持久化冷却导致的 429/503/529 响应 SHALL 下发向上取整并受 gateway.retry_after_max_seconds（默认 300 秒）封顶的整数 Retry-After；存在未冷却候选（受运行态配额/RPM 过滤）、404 model_not_found、capacity-shed 或通用 5xx 时 SHALL 省略该头。

#### Scenario: S04 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** 显式非 capacity-shed 上游 429 及全池持久化冷却导致的 429/503/529 响应 SHALL 下发向上取整并受 gateway.retry_after_max_seconds（默认 300 秒）封顶的整数 Retry-After；存在未冷却候选（受运行态配额/RPM 过滤）、404 model_not_found、capacity-shed 或通用 5xx 时 SHALL 省略该头。

#### Scenario: S04 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** Retry-After/Retry-After-Ms 头与 JSON body 解析、HTTP-date、封顶与最小 1s、capacity_shed 与 5xx 抑制、多号最早恢复与存在未冷却候选省略、404 绝不带头、OpenAI/Anthropic/Chat/Responses 全入口真实 HTTP 测试。
- **AND** 新增配置仅限 gateway.retry_after_max_seconds（零/负值回落 300），不改动既有错误码映射、固定用户配额语义或 64MiB/40MiB/8MiB/120s 资源默认。

## ADDED Requirements

### Requirement: v0.2.27 F05 Grok OAuth 调度元数据投影保留 subscription_tier

Grok OAuth 账号写入调度元数据投影时 SHALL 保留按 live JWT 优先、credentials.subscription_tier 兜底解析出的 subscription_tier，同时绝不复制 access_token 等敏感凭据。

#### Scenario: F05 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** Grok OAuth 账号写入调度元数据投影时 SHALL 保留按 live JWT 优先、credentials.subscription_tier 兜底解析出的 subscription_tier，同时绝不复制 access_token 等敏感凭据。

#### Scenario: F05 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** JWT 数值/字符串 tier 优先于存储 tier、无 JWT 回退存储 tier、空值不污染 Credentials、非 Grok/API Key 不受影响、access_token 绝不进入元数据、Grok 媒体准入与 free 软门控端到端验证。
- **AND** 保留 v0.2.24 S13 的调度投影边界（省略 Group 关联对象与敏感凭据），不改变 Grok 定价或计费口径。

## ADDED Requirements

### Requirement: v0.2.26 F08 Claude OAuth 两个桥接入口的额度采样

Claude OAuth/setup-token 经 Chat 或 Responses 成功转发 SHALL 采样已有5h/7d额度响应头。

#### Scenario: F08 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** Claude OAuth/setup-token 经 Chat 或 Responses 成功转发 SHALL 采样已有5h/7d额度响应头。

#### Scenario: F08 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** 两入口×stream/buffered、OAuth/setup-token/API Key、非2xx、缺头、采样失效/取消、独立7d/5h读数、真实SQLite持久化与调度。
- **AND** 不把被动读数升级为新限流或改变固定用户配额，不增加上游查询、刷新或支付策略。

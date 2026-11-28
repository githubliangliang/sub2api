## ADDED Requirements

### Requirement: v0.2.26 S03 跨 failover 的请求级心跳计数

同一请求跨重试/嵌套心跳器 SHALL 共享累计注释字节，纯心跳不阻止安全 failover，真实语义字节仍阻止重试。

#### Scenario: S03 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** 同一请求跨重试/嵌套心跳器 SHALL 共享累计注释字节，纯心跳不阻止安全 failover，真实语义字节仍阻止重试。

#### Scenario: S03 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** 两次/多次尝试、嵌套writer、旧实例停拍/未停拍、已提交头、语义输出、compact失败、取消、HTTP/SSE真实writer与race。
- **AND** 原子计数不代表gin.Context任意并发安全；保持启动归属和writer互斥，保留64MiB/40MiB/8MiB/120s默认。

### Requirement: v0.2.26 S06 传输不可达与代理认证分开冷却

OpenAI路径的明确DNS/TCP/路由不可达 SHALL 使用短有界冷却；代理凭据拒绝 SHALL 保持较长冷却及原故障转移。

#### Scenario: S06 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** OpenAI路径的明确DNS/TCP/路由不可达 SHALL 使用短有界冷却；代理凭据拒绝 SHALL 保持较长冷却及原故障转移。

#### Scenario: S06 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** 类型错误/字符串fallback、timeout/取消、407/SOCKS认证、DB失败/成功、runtime清理和恢复、真实SQLite/outbox/selector、共享Anthropic/Gemini原冷却控制。
- **AND** 来源默认仅OpenAI不可达30秒，认证10分钟；不把其它平台也改成30秒，不引入源码新增的禁用冷却开关或泄露代理凭据。

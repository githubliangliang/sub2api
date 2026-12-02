## ADDED Requirements

### Requirement: v0.2.27 S01 OpenAI 上游出字前 HTTP/2 连接重置同账号重试一次

OpenAI 上游已建连后的连接重置/EOF/GOAWAY 若发生在向客户端输出任何有效语义字节之前（纯心跳注释不计入）且请求体可重放、客户端未断开，SHALL 在同一账号上至多自动重试一次且不计入 failover/账号故障。

#### Scenario: S01 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** OpenAI 上游已建连后的连接重置/EOF/GOAWAY 若发生在向客户端输出任何有效语义字节之前（纯心跳注释不计入）且请求体可重放、客户端未断开，SHALL 在同一账号上至多自动重试一次且不计入 failover/账号故障。

#### Scenario: S01 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** 建连后重置/流首字节前重置单次重试成功、二次重置终止并走既有 failover、纯心跳后允许重试、已输出语义字节或已提交响应头禁止重试、dial/DNS/proxy/timeout/client-cancel 严禁重试、无 GetBody 禁止重试、真实本地 TCP/HTTP2 重置与 -race 验证。
- **AND** 存在上游侧重复计费风险（若首次请求已达上游），必须严格限制每请求至多 1 次、仅限出字前、仅限已建连重置；不引入 PluginTransportError。

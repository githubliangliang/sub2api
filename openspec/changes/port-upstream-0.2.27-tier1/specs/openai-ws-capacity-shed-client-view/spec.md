## ADDED Requirements

### Requirement: v0.2.27 F04 客户端可见 failed/error 事件剥离 misalignment 安全审查详情

面向客户端的 response.failed、error 事件及非流式 failed Responses JSON SHALL 剥离 error.misalignment 与 response.error.misalignment，保留稳定的 status/code/message；不含关键字时零分配原样返回。

#### Scenario: F04 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** 面向客户端的 response.failed、error 事件及非流式 failed Responses JSON SHALL 剥离 error.misalignment 与 response.error.misalignment，保留稳定的 status/code/message；不含关键字时零分配原样返回。

#### Scenario: F04 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** SSE（含 data 无 type 仅由 event 行指定）、非流式 JSON、WS ingress、WS v2、WS HTTP bridge、WS v2 passthrough 全 6 条出口；双路径嵌套、保留其它字段、非 failed 事件原样透传、容量降载脱敏与现有错误规则回归。
- **AND** 仅剥离 misalignment 安全审查详情，不改变上游审计/风控内部日志、现有凭据/host 脱敏或管理员错误透传规则边界。

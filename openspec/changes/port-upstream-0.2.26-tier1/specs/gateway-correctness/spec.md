## ADDED Requirements

### Requirement: v0.2.26 F09 compact 失败事件的模型与必填时间

compact 失败事件 SHALL 包含面向客户端的请求模型及有效 created_at，并保持既有单次有序终态。

#### Scenario: F09 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** compact 失败事件 SHALL 包含面向客户端的请求模型及有效 created_at，并保持既有单次有序终态。

#### Scenario: F09 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** 原始/映射/Composite 模型、请求为空、防重、created_at 整数、递增序号、心跳已提交与未提交、真实 HTTP 严格 SSE 解码。
- **AND** 不恢复来源 sequence_number=0；保留本地 NextOpenAIResponsesSequence、防重、脱敏与结构化错误字段合同。

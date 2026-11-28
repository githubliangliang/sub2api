## ADDED Requirements

### Requirement: v0.2.26 S08 Claude 桥接保留 reasoning token 明细

已有Anthropic桥接 SHALL 在上游提供时输出有界reasoning_tokens，并将它作为output_tokens子集而非额外收费项。

#### Scenario: S08 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** 已有Anthropic桥接 SHALL 在上游提供时输出有界reasoning_tokens，并将它作为output_tokens子集而非额外收费项。

#### Scenario: S08 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** JSON/SSE/buffered/Chat/Responses、缺省/显式0/负数/超总数、start/delta覆盖、thinking签名及cache互斥；SQLite用户费/账号成本/dedup对照。
- **AND** 不推测缺失thinking用量，不添加新计费桶、reasoning倍率或schema；保持Fast和总output既有计费。

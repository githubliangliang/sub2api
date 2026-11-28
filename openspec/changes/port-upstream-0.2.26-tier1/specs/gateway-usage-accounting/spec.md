## ADDED Requirements

### Requirement: v0.2.26 F05 原生 Claude 起始输出用量

通用 Anthropic 流解析 SHALL 保留 message_start 已观测的正 output_tokens，后续累计 message_delta 覆盖而非累加。

#### Scenario: F05 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** 通用 Anthropic 流解析 SHALL 保留 message_start 已观测的正 output_tokens，后续累计 message_delta 覆盖而非累加。

#### Scenario: F05 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** start 后断流/取消、delta 覆盖、缺省/零/负值、输入/cache5m/1h/Fast、实际 HTTP→SQLite 部分结算、dedup 与独立账号成本。
- **AND** 有实际计费影响：此前漏记的已上报输出将被结算；不估算未上报 token，不重写已正确的透传解析器。

### Requirement: v0.2.26 F06 Gemini 空 metadata 不抹除用量

没有任何实际计数的 Gemini metadata SHALL 不替换此前已观测的用量；显式零计数仍属于有效读数。

#### Scenario: F06 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** 没有任何实际计数的 Gemini metadata SHALL 不替换此前已观测的用量；显式零计数仍属于有效读数。

#### Scenario: F06 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** 缺失/null/空/非对象、实际零、IMAGE 明细、thinking/cache 扣除、先有用量后空帧的 JSON/SSE/聚合；SQLite 计费与已选 Ops 归因。
- **AND** 不新增 Gemini 思考摘要开关，不重开已完成的 Gemini200带内错误 Ops/SLA 归因。

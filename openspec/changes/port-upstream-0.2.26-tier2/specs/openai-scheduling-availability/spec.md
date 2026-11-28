## ADDED Requirements

### Requirement: v0.2.26 S04 Sol/Terra 工具能力不匹配时换号

既有Sol/Terra工具请求选到仅Chat账号时 SHALL 在出站/提交响应前进入现有换号机制，并保持本地能力错误归因。

#### Scenario: S04 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** 既有Sol/Terra工具请求选到仅Chat账号时 SHALL 在出站/提交响应前进入现有换号机制，并保持本地能力错误归因。

#### Scenario: S04 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** Sol/Terra及有效工具来源、最终映射型号、非法effort优先、selector真实多号/单号、全部不支持400、无上游健康惩罚/无计费；实际HTTP及配额控制。
- **AND** 不新增ToolSearch能力或平台；单账号直接调用仍400，不把本地验证错误当上游故障或造成无限换号。

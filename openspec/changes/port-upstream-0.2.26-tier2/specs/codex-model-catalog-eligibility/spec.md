## ADDED Requirements

### Requirement: v0.2.26 S09 已有 Codex 型号的基础提示维护

已支持的Codex型号 SHALL 使用匹配的已冻结基础提示模板，并保持本地完整描述/别名/生成身份合同。

#### Scenario: S09 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** 已支持的Codex型号 SHALL 使用匹配的已冻结基础提示模板，并保持本地完整描述/别名/生成身份合同。

#### Scenario: S09 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** 供应商前缀/日期别名、5.6/6Sol/Luna、6.1/6.2、未知回落、用户/上游instructions优先级、模板占位与实际HTTP/WS模型目录。
- **AND** 来源声称同步rust-v0.172.0，本轮只验证冻结上游文件，未独立核验OpenAI远端；不改变目录资格、价格、上下文、effort、Pro或强制Ultra Fast。

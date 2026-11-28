## ADDED Requirements

### Requirement: v0.2.26 F07 Antigravity 既有 Claude 转换完整性

Antigravity Claude 转换 SHALL 识别无版本身份开头、尊重当前分组 MCPXMLInject，并让并行工具结果连续位于提示与媒体之前。

#### Scenario: F07 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** Antigravity Claude 转换 SHALL 识别无版本身份开头、尊重当前分组 MCPXMLInject，并让并行工具结果连续位于提示与媒体之前。

#### Scenario: F07 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** 行首/普通提及/正文保留，分组 absent/typed nil/true/false，跨真实 Claude 转换；多工具/图片/提示顺序、签名与模型映射。
- **AND** 不新增 MCP/提示注入功能，不导入来源平台策略；Go1.27.4 已在本地，不重复工具链升级。

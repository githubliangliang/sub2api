## ADDED Requirements

### Requirement: v0.2.26 S01 跨流片段恢复真实工具名

实际工具名跨上游片段拆分时 SHALL 在既有三条流出口正确还原，且不提前发出假名残片。

#### Scenario: S01 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** 实际工具名跨上游片段拆分时 SHALL 在既有三条流出口正确还原，且不提前发出假名残片。

#### Scenario: S01 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** 静态/动态映射、每个拆分点、UTF8/JSON转义、嵌套/并行index、消息终止/EOF/错误/取消、buffer上界、三入口真实HTTP/SSE与race。
- **AND** 保持本地签名thinking、usage/TTFT、预输出failover与已输出错误处理；不导入新协议状态机或无限缓冲。

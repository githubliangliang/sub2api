## ADDED Requirements

### Requirement: v0.2.27 F02 Codex WS 入站字符串 input 归一化为列表

发往 Codex 原生上游 WS 的 response.create 载荷若 input 为字符串 SHALL 仅对上游副本转为与 HTTP 路径一致的列表形式（非空字符串转单条 user message，空白转 []），会话内保留的原始客户端载荷不变。

#### Scenario: F02 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** 发往 Codex 原生上游 WS 的 response.create 载荷若 input 为字符串 SHALL 仅对上游副本转为与 HTTP 路径一致的列表形式（非空字符串转单条 user message，空白转 []），会话内保留的原始客户端载荷不变。

#### Scenario: F02 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** 非空字符串、空白字符串、数组/缺失/null input、Codex OAuth vs OpenAI API Key 账号、跨轮前缀比对与 HTTP bridge 路径原载荷保真、真实 WS 本地联调。
- **AND** 仅改发往 Codex 上游的载荷副本，不得破坏客户端历史前缀匹配、stripMappedGPT55LiteMetadata 或重复字段校验。

## ADDED Requirements

### Requirement: v0.2.27 F07 联网搜索模拟 Tavily Bearer 鉴权与管理端测试错误透传

Tavily 联网搜索 SHALL 使用 Authorization: Bearer 鉴权头且不在 JSON body 中发送 api_key；管理端 TestSearch 与测试端点在提供商失败时 SHALL 返回具体失败原因而非吞错。

#### Scenario: F07 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** Tavily 联网搜索 SHALL 使用 Authorization: Bearer 鉴权头且不在 JSON body 中发送 api_key；管理端 TestSearch 与测试端点在提供商失败时 SHALL 返回具体失败原因而非吞错。

#### Scenario: F07 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** Tavily 请求头与请求体字段断言、多提供商依次失败聚合错误、前失败后成功降级通过、空查询/无可用提供商边界、管理端 HTTP 400 响应不泄露敏感密钥、现有 websearch 取消回归。
- **AND** 仅修复已启用的联网搜索模拟鉴权与测试诊断，不新增 Exa/其它搜索提供商配置或计费项。

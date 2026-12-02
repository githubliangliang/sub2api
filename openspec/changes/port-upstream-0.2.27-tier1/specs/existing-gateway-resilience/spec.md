## ADDED Requirements

### Requirement: v0.2.27 F06 Codex 独立搜索 alpha/search 的 API Key 400 换号

API Key 账号访问独立 alpha/search 返回非请求级（非 cyber_policy 且非上下文超限）HTTP 400 时 SHALL 触发换号且不惩罚账号健康，全部耗尽时透传最后一次上游响应且不计费。

#### Scenario: F06 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** API Key 账号访问独立 alpha/search 返回非请求级（非 cyber_policy 且非上下文超限）HTTP 400 时 SHALL 触发换号且不惩罚账号健康，全部耗尽时透传最后一次上游响应且不计费。

#### Scenario: F06 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** API Key 一般 400 换号成功、多号全 400 透传最后响应体/头、cyber_policy 与 context_length 400 不换号直接透传、OAuth 账号原行为不变、不写账号失败调度结果、真实 HTTP 与 SQLite 零计费验证。
- **AND** 不扩大到普通 Responses/Chat 400 全局换号，不改变 gateway.failover_on_400 默认值，不引入新搜索能力。

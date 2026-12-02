## ADDED Requirements

### Requirement: v0.2.27 F11 Antigravity Refresh Token 批量导入保留已有额外选项

Antigravity 通过单个或多个 Refresh Token 导入创建账号时 SHALL 通过 buildAntigravityExtra() 保留用户勾选的 mixed_scheduling / allow_overages 等额外选项。

#### Scenario: F11 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** Antigravity 通过单个或多个 Refresh Token 导入创建账号时 SHALL 通过 buildAntigravityExtra() 保留用户勾选的 mixed_scheduling / allow_overages 等额外选项。

#### Scenario: F11 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** 单条与批量 refresh token 导入勾选/未勾选 mixed_scheduling 与 allow_overages、部分失败汇总与其余字段（notes/proxy/groups/concurrency/priority/rate_multiplier/expires_at）保真，真实表单交互验证。
- **AND** 不引入来源未选的 withUpstreamRequestIdHeader 字段；不改变 OAuth 授权码流程或后端账号创建 API 合同。

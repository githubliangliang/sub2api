## ADDED Requirements

### Requirement: v0.2.26 S05 Antigravity 最终 reset 与配额耗尽换号

明确配额耗尽 SHALL 在必要credits尝试后立即冷却并换号；最终重试同模型的新reset SHALL 决定后续模型冷却。

#### Scenario: S05 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** 明确配额耗尽 SHALL 在必要credits尝试后立即冷却并换号；最终重试同模型的新reset SHALL 决定后续模型冷却。

#### Scenario: S05 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** 带reset/仅message配额耗尽、credits成功/失败、裸429同请求只冷却一号、真实RATE_LIMIT/容量503、最终不同模型reset、Claude签名/预算二次重试、取消、全池耗尽HTTP与Ops规则。
- **AND** 全池配额耗尽将走503/502而非旧429原body透传，属于可见变化；不放宽已有模型容量、ForceCacheBilling、固定配额或独立成本。

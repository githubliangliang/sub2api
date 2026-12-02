## ADDED Requirements

### Requirement: v0.2.27 S06 OpenAI 手动重置额度优先消耗最早到期重置卡

OpenAI 手动重置额度 SHALL 先查询当前可用重置卡并在全部可用卡均有可解析 RFC3339 过期时间且数量完整时指定最早到期的 credit_id；查询失败、数量不全或时间不可解析时 SHALL 降级回原有无 credit_id 请求。

#### Scenario: S06 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** OpenAI 手动重置额度 SHALL 先查询当前可用重置卡并在全部可用卡均有可解析 RFC3339 过期时间且数量完整时指定最早到期的 credit_id；查询失败、数量不全或时间不可解析时 SHALL 降级回原有无 credit_id 请求。

#### Scenario: S06 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** 多张卡选最早到期、过滤非 codex_rate_limits 或非 available 卡、available_count 大于候选数/缺少 expires_at/非法时间/查询失败均安全降级无 credit_id、shadow 账号仍 409 拒绝、卡 ID 绝不泄露到管理端 API DTO/extra/日志、本地 HTTP 联调。
- **AND** 严禁借此引入自动额度重置后台任务或把上游卡 ID 暴露到 DTO/日志；保持 409 shadow 防护与既有缓存刷新语义。

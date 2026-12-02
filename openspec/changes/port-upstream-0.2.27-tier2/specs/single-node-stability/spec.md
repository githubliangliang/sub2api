## ADDED Requirements

### Requirement: v0.2.27 S07 内容审核后台 Worker 优雅退出 Stop()

ContentModerationService SHALL 提供幂等、可安全在 nil 或未启动 worker 实例上调用的 Stop() 方法，关闭后台 worker 与 cleanupWorker 并等待当前在途任务与运行时快照刷新完成，无 goroutine 泄漏。

#### Scenario: S07 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** ContentModerationService SHALL 提供幂等、可安全在 nil 或未启动 worker 实例上调用的 Stop() 方法，关闭后台 worker 与 cleanupWorker 并等待当前在途任务与运行时快照刷新完成，无 goroutine 泄漏。

#### Scenario: S07 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** 并发多次调用 Stop()、nil/无 repo 实例调用、正在处理任务时完成当前任务后退出、空闲等待 dequeue/cleanup 及时退出、在途 runtime refresh 同步等待、与 v0.2.26 S07 惰性队列内存预算和 -race 全量回归。
- **AND** 不引入 PR9191 的排除账户或 fastpath 改动，不改动最大队列 100000 合同或同步拦截语义，不触碰缺失的 image_safety/cyber_policy_allowlist 测试文件。

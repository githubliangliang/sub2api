## ADDED Requirements

### Requirement: v0.2.27 S08 用户端 Keys/Usage 页面用量与错误列表竞态及不可用态修复

用户端 API Keys 列表与用量页在切换条件或重载时 SHALL 清空旧用量统计、在统计失败时展示不可用态（— / statsUnavailable）而非伪造 $0.0000，且错误请求列表 SHALL 忽略过期响应并在切 tab 或卸载后不回写加载态。

#### Scenario: S08 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** 用户端 API Keys 列表与用量页在切换条件或重载时 SHALL 清空旧用量统计、在统计失败时展示不可用态（— / statsUnavailable）而非伪造 $0.0000，且错误请求列表 SHALL 忽略过期响应并在切 tab 或卸载后不回写加载态。

#### Scenario: S08 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** KeysView 加载中/成功含 $0.0000/失败显示 —/刷新恢复与再次失败、UsageView 切换 key 清空汇总/失败占位/刷新恢复、loadErrors 乱序 resolve/reject/切 tab/卸载竞态、Vitest 与桌面/移动 Chrome 验证。
- **AND** 不修改后端用量接口、导出逻辑或管理端 UsageView；保持现有 AbortController 与列显隐持久化合同。

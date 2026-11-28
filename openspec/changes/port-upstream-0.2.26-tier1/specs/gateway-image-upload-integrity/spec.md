## ADDED Requirements

### Requirement: v0.2.26 F04 Anthropic URL 图片转换及审核提取

Anthropic URL 图片 SHALL 在既有协议转换中保留，并纳入当前用户轮的既有图片审核输入。

#### Scenario: F04 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** Anthropic URL 图片 SHALL 在既有协议转换中保留，并纳入当前用户轮的既有图片审核输入。

#### Scenario: F04 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** 直接图片/工具结果图片、URL/base64/空 source、多图/去重、当前用户轮/历史工具边界；本地 HTTP 转换与审核入口。
- **AND** 仅传递既有 URL，不在网关新增远程抓取或绕过 URL 安全策略；不引入图片安全拒绝留证新功能。

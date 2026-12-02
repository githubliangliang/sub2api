## ADDED Requirements

### Requirement: v0.2.27 F09 Antigravity 渠道定价同步补齐映射 Gemini 模型

Antigravity 渠道同步定价模型列表 SHALL 同时包含 litellm_provider 为 anthropic 的条目及定价目录中受 DefaultAntigravityModelMapping 支持的 gemini-* 条目，结果排序且去重。

#### Scenario: F09 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** Antigravity 渠道同步定价模型列表 SHALL 同时包含 litellm_provider 为 anthropic 的条目及定价目录中受 DefaultAntigravityModelMapping 支持的 gemini-* 条目，结果排序且去重。

#### Scenario: F09 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** antigravity 含 claude-* 与已映射 gemini-*、排除未映射 gemini-*、anthropic/openai/gemini/grok 平台行为不变、非法/空 platform 400、既有渠道定价 API 与模型广场人工价回归。
- **AND** 不引入来源 domain.LookupPlatform 平台注册表，不引入未选的 gemini-4-carbon 定价条目，不改动已有模型广场计费逻辑。

## ADDED Requirements

### Requirement: v0.2.27 F10 生成的 Codex config.toml 移除上游已废弃配置项

前端为 API Key 生成的 Codex config.toml 模板 SHALL 不再输出已被 Codex 移除的顶层键（disable_response_storage、windows_wsl_setup_acknowledged、network_access = "enabled"），并在 OpenAI HTTP/WS 模板中输出 [sandbox_workspace_write] network_access = true。

#### Scenario: F10 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** 前端为 API Key 生成的 Codex config.toml 模板 SHALL 不再输出已被 Codex 移除的顶层键（disable_response_storage、windows_wsl_setup_acknowledged、network_access = "enabled"），并在 OpenAI HTTP/WS 模板中输出 [sandbox_workspace_write] network_access = true。

#### Scenario: F10 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** OpenAI HTTP、OpenAI WS、Grok 及 DeepSeek/路由 Codex 模板全部断言通过，保留已有 reasoningEffortLine、codexLocalCatalogToml、base_url 与 OpenCode 配置回归，桌面/移动弹窗验证。
- **AND** 可见模板变更；不改动模型白名单、GPT-6.1/6.2 目录或复制权限逻辑。

### Requirement: v0.2.27 F12 管理端用量 Excel 导出补齐图片费用明细并保持数值类型

管理端用量 Excel 导出 SHALL 包含图片输入费用与图片输出费用列，并将输入/输出/图片输入/图片输出/缓存读取/缓存写入费用以数值类型导出。

#### Scenario: F12 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** 管理端用量 Excel 导出 SHALL 包含图片输入费用与图片输出费用列，并将输入/输出/图片输入/图片输出/缓存读取/缓存写入费用以数值类型导出。

#### Scenario: F12 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** 含图片费用与纯文本记录导出列对齐、数值类型校验（typeof === 'number'）、缺省值默认 0、既有分页/重试/取消/文件名与筛选参数回归、真实浏览器导出触发。
- **AND** 仅修复已有明细导出列与类型，不修改后端用量查询接口、schema 或总计/倍率列既有格式。

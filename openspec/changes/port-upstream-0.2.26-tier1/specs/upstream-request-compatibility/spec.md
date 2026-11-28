## ADDED Requirements

### Requirement: v0.2.26 F01 Codex 独立终端上下文

独立 agent terminal_info 输出 SHALL 转为保留原文的非可信 user 上下文，再执行工具结果校验。

#### Scenario: F01 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** 独立 agent terminal_info 输出 SHALL 转为保留原文的非可信 user 上下文，再执行工具结果校验。

#### Scenario: F01 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** 独立终端/混合首轮/历史回放、HTTP 与 WS；真实 call_id、空白、错误 namespace、重复字段和大整数保持现有边界。
- **AND** 复用本地命名及已实现的严格 JSON 门禁，不放宽未知 function_call_output，不改变 developer/system 权限。

### Requirement: v0.2.26 F02 Responses 历史参数与 assistant commentary

既有 Responses 转换 SHALL 接受对象或字符串形式的 arguments，并将同一工具轮紧邻的 assistant commentary 合并到对应 assistant 工具消息。

#### Scenario: F02 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** 既有 Responses 转换 SHALL 接受对象或字符串形式的 arguments，并将同一工具轮紧邻的 assistant commentary 合并到对应 assistant 工具消息。

#### Scenario: F02 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** 对象/字符串/null 与无 tools 历史、连续与并行工具轮、reasoning、commentary 前后组合、工具输出媒体；保持顺序和全部内容。
- **AND** 不添加 ToolSearch 发现/执行能力；不能用纯文本拼接丢掉已有图片等多模态内容，必要时按内容块合并。

### Requirement: v0.2.26 F10 已有 DeepSeek 映射的默认 effort

Anthropic 桥接在最终映射目标为已有 DeepSeek 型号且未显式选择 effort 时 SHALL 使用已有合法默认 high。

#### Scenario: F10 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** Anthropic 桥接在最终映射目标为已有 DeepSeek 型号且未显式选择 effort 时 SHALL 使用已有合法默认 high。

#### Scenario: F10 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** 映射后型号、无配置/空配置、显式 low/high/max/disabled、非DeepSeek、真实出站 JSON 与 requested/effective 日志。
- **AND** 不引入新平台或 Kimi、新型号/价卡；不能覆盖客户端明确选择或改变 GPT-6.1/6.2 effort/Fast 规则。

### Requirement: v0.2.26 F12 AI Studio 历史工具调用的 thought signature

发往官方AI Studio兼容Chat端点的既有工具历史 SHALL 对缺失thought_signature补齐既有合法占位值，保留已有签名。

#### Scenario: F12 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** 发往官方AI Studio兼容Chat端点的既有工具历史 SHALL 对缺失thought_signature补齐既有合法占位值，保留已有签名。

#### Scenario: F12 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** 精确hostname/大小写/端口/恶意后缀、已有签名/缺省/空值、多个assistant及并行调用、call_id与原始body所有权、原生Chat/Responses/Anthropic回退实际出站JSON；其它来源字节不变。
- **AND** 不引入Gemini新平台或thought签名持久化框架，不导入来源另一个缺失的DeepSeek占位helper；不同Google后端的call-id签名不能直接回用。

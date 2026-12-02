## ADDED Requirements

### Requirement: v0.2.27 F03 Responses 转 Anthropic 时确保 max_tokens 大于 thinking 预算

Responses 转 Anthropic 在 thinking.type 为 enabled 且 max_tokens 不大于 positive budget_tokens 时 SHALL 自动抬高 max_tokens 至 budget_tokens + 1000。

#### Scenario: F03 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** Responses 转 Anthropic 在 thinking.type 为 enabled 且 max_tokens 不大于 positive budget_tokens 时 SHALL 自动抬高 max_tokens 至 budget_tokens + 1000。

#### Scenario: F03 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** 缺省 max_output_tokens 的 low/medium/high/max/xhigh、显式较小与足够大的 max_output_tokens、adaptive 思考模型（如 claude-opus-5-5）、无 thinking 请求、以及客户端原始请求不越界。
- **AND** 可见行为变更：未指定 max_output_tokens 且启用高预算 thinking 时 max_tokens 自动抬高；不改变 adaptive 思考模型或已有 min_output_tokens 策略。

### Requirement: v0.2.27 F08 Gemini Vertex 工具参数 Schema 白名单与约束降级

Gemini/Vertex 工具声明清洗 SHALL 仅保留 Vertex AI v1 Schema 白名单字段与按类型合法的 format，将无 anyOf 的 oneOf 折叠为 anyOf、const 折算为 enum，并把被移除的非 $ 约束确定性追加到 description。

#### Scenario: F08 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** Gemini/Vertex 工具声明清洗 SHALL 仅保留 Vertex AI v1 Schema 白名单字段与按类型合法的 format，将无 anyOf 的 oneOf 折叠为 anyOf、const 折算为 enum，并把被移除的非 $ 约束确定性追加到 description。

#### Scenario: F08 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** propertyNames/additionalItems/unevaluatedProperties/const/oneOf/allOf/defs/非法与合法 format、嵌套 properties/items/anyOf、description 排序确定性（稳定缓存前缀）、既有 Gemini/Claude 工具转换回归。
- **AND** 仅收窄工具 Schema 清洗合同，不改变 Gemini 路由、模型目录或已完成的 Gemini 200 带内错误 Ops 归因。

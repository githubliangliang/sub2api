## ADDED Requirements

### Requirement: F01 WS → HTTP 桥接拒绝未知父响应

服务 MUST 满足以下行为。只接受连接内可回放的已完成响应、已有映射且 store 开启的同账号 API Key 首轮，以及现有 Grok 例外。历史超限优先返回 1013，其他未解析父响应返回 1008。

#### Scenario: F01 当前路径的目标行为

- **WHEN** HTTP 桥接收到无法解析的父响应标识，且仍有历史存储空间
- **THEN** 网关返回 1008 并保持当前请求未发送到上游；已超限的历史优先返回 1013。

### Requirement: F02 Responses 识别仅推理的空输出

服务 MUST 满足以下行为。只有 reasoning 项的 completed 进入空响应处理，空 error 不掩盖有意义的终止错误。

#### Scenario: F02 当前路径的目标行为

- **WHEN** 上游仅用 reasoning 项结束 Responses 轮次
- **THEN** 客户端收到空输出检查所产生的结果；有效文本和工具调用仍作为可见输出。

### Requirement: F03 误标 SSE 的非流式 JSON 用量

服务 MUST 满足以下行为。Content-Type 误标为 SSE 而正文为合法 JSON 时，仍按 JSON 记录用量，保留真实 SSE 成帧和 usage 提取。

#### Scenario: F03 当前路径的目标行为

- **WHEN** 上游返回标为 SSE 的合法非流式 JSON 且包含 usage
- **THEN** 返回仍为 JSON，使用对应的 token 数扣费一次。

### Requirement: F04 Codex 模型目录下载

服务 MUST 满足以下行为。生成下载地址时使用 format=codex，显式 client_version 继续用于目录探测。目录来自本地已配置模型。

#### Scenario: F04 当前路径的目标行为

- **WHEN** 客户端显式请求 format=codex 而省略版本
- **THEN** 模型路由提供 Codex 格式目录；显式 client_version 的既有调用仍兼容。

### Requirement: F05 Grok 输入超长错误兼容

服务 MUST 满足以下行为。识别 Grok 特定错误，按 context_length_exceeded 返回并保留已验证的上下文窗口提示。

#### Scenario: F05 当前路径的目标行为

- **WHEN** Grok 400 明确表明输入超过上下文窗口
- **THEN** 客户端收到标准上下文超长错误及已知窗口，其他 400 保留原有合同。

### Requirement: F06 Claude 缓存断点计数

服务 MUST 满足以下行为。修剪已有 cache_control 时计入顶层断点，保留总数及本地保留顺序。

#### Scenario: F06 当前路径的目标行为

- **WHEN** Claude 请求包含顶层断点及超额的内嵌断点
- **THEN** 网关按既有顺序修剪内嵌断点，合计满足上游最大数。

### Requirement: F07 自定义 API Key 创建统一失败响应

服务 MUST 满足以下行为。对不可使用的自定义值统一返回 HTTP 400 API_KEY_UNAVAILABLE，保留限频和唯一约束处理。

#### Scenario: F07 当前路径的目标行为

- **WHEN** 自定义 API Key 创建请求命中不可用条件
- **THEN** 公开响应为 HTTP 400 API_KEY_UNAVAILABLE，合法值可正常创建。

### Requirement: F08 内容审查排除内联图片原始编码

服务 MUST 满足以下行为。审查快照省略图片的原始 base64，保留正文与正常媒体描述。

#### Scenario: F08 当前路径的目标行为

- **WHEN** 审查快照含有已验证图片的内联数据和正文
- **THEN** 快照包含正文和媒体描述；上游请求保留全部原始内容。

### Requirement: F09 兼容端点共用上游错误策略

服务 MUST 满足以下行为。现有 Chat Completions 与 Responses 转发记录脱敏 Ops 错误并使用配置的错误规则；默认仅保留受支持的客户端请求错误。

#### Scenario: F09 当前路径的目标行为

- **WHEN** 兼容端点收到无需切换账号的上游错误
- **THEN** 客户端看到配置规则或安全缺省响应，内部记录相应状态。

### Requirement: F10 池模式保持账号可调度

服务 MUST 满足以下行为。在池模式的 model_not_found 与传输不可达路径保持池策略，普通账号继续适用原有冷却判定。

#### Scenario: F10 当前路径的目标行为

- **WHEN** 池模式账号遇到模型不可用或传输不可达
- **THEN** 账号仍按池策略选择；非池账号继续受既有冷却限制。

### Requirement: F11 Gemini 模型列表分页

服务 MUST 满足以下行为。AI Studio 模型列表调用只透传 pageSize 和 pageToken，列表之外的请求保留自身参数约定。

#### Scenario: F11 当前路径的目标行为

- **WHEN** AI Studio 模型列表请求携带 pageSize、pageToken 和其他参数
- **THEN** 仅两项分页参数照常编码后发送给模型列表上游。

### Requirement: F12 已存在的 OpenAI GLM 推理映射

服务 MUST 满足以下行为。GLM-5.4、GLM-5.3-Flash 保留显式 low，其他模型保持当前归一化。

#### Scenario: F12 当前路径的目标行为

- **WHEN** GLM-5.4 或 GLM-5.3-Flash 收到显式 low
- **THEN** 上游接收到 low，其他模型继续按自身规则归一化。

### Requirement: F13 管理端用户页移动布局

服务 MUST 满足以下行为。窄屏可访问用户操作、分页和平台用量明细，支持触屏展开与语义状态。

#### Scenario: F13 当前路径的目标行为

- **WHEN** 管理员在 390px 屏幕上打开用户页并展开平台用量
- **THEN** 主页面宽度适配屏幕，触控按钮能展开和关闭明细，常用操作可达。

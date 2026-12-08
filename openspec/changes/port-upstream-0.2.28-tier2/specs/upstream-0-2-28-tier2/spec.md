## ADDED Requirements

### Requirement: S01 Codex WS 父响应亲和与完整回放

服务 MUST 满足以下行为。已有 OpenAI 父响应维持账号亲和。无法完整恢复时以明确错误结束会话。裸 previous_response_not_found 尽快结束当前轮。

#### Scenario: S01 当前路径的目标行为

- **WHEN** OpenAI 客户端请求续接消息且映射失效，历史也不完整
- **THEN** WS 返回明确的 previous_response_not_found，释放该轮占用的槽位。

### Requirement: S02 Codex 单独命名委派与窗口滚动

服务 MUST 满足以下行为。无 call_id 的命名委派保留独立含义。WS/HTTP 桥接将后续轮次的窗口继承及更新映射到相应上游请求。

#### Scenario: S02 当前路径的目标行为

- **WHEN** 后续 WS 轮更改 window_id 并携带无 call_id 的命名输出
- **THEN** 上游收到新的窗口，命名输出保持独立结构。

### Requirement: S03 Codex heartbeat 与 ExternalMessage

服务 MUST 满足以下行为。识别有效 heartbeat 指令中的常见文本分隔符，保留外部消息标识的原生语义及其他 session 命名空间。

#### Scenario: S03 当前路径的目标行为

- **WHEN** Codex 转发 heartbeat 指令或 ExternalMessage 引用
- **THEN** 有效 heartbeat 继续通过，外部消息标识的原义与实际 tool call 关联各自保留。

### Requirement: S04 OpenAI 容量不足响应与退避

服务 MUST 满足以下行为。容量信号要求的等待超过预算时跳过同账号重试，客户端错误去掉会触发过长等待的字段，保留正常限流语义及 WS 瞬态重试。

#### Scenario: S04 当前路径的目标行为

- **WHEN** OpenAI 容量错误附带超过当前重试预算的等待时间
- **THEN** 网关跳过当前账号重试，后续换号和客户端错误保持有限等待。

### Requirement: S05 WS 消息阈值与代理读体约定

服务 MUST 满足以下行为。有效上游 WS 消息大小提示参与桥接判定，服务端配置作为独立边界；维护本地 32/128 MiB 回放上限。补充 Nginx 与已发布读体超时的运维说明。

#### Scenario: S05 当前路径的目标行为

- **WHEN** 上游报告有效 WS 大小阈值且后续连接的首个请求正文超过阈值
- **THEN** 网关按本地策略选择桥接，已有回放资源上限仍适用。

### Requirement: S06 Codex WS 并发等待

服务 MUST 满足以下行为。用户并发槽忙时使用已有有界等待策略，排队超时与取消释放对应状态，多轮继续遵守各自槽生命周期。

#### Scenario: S06 当前路径的目标行为

- **WHEN** WS 轮次到来时用户并发槽暂时占满
- **THEN** 该轮能在设定时间内排队，有名额时继续，取消或超时后释放等待计数。

### Requirement: S07 Codex 模型目录本地回退

服务 MUST 满足以下行为。已存在的目录中继不支持上游 /models 时回退到同一身份与组配置的本地目录，保留显式身份、原生错误和 ETag 同步边界。

#### Scenario: S07 当前路径的目标行为

- **WHEN** Codex 模型请求选中的中继不支持模型列表
- **THEN** 客户端收到同一组配置的本地 Codex 目录。

### Requirement: S08 账号与代理的流熔断及诊断

服务 MUST 满足以下行为。熔断以账号与代理组合为键，重复的不可选账号诊断共享有界、短期结果，调度结果按现有业务规则执行。

#### Scenario: S08 当前路径的目标行为

- **WHEN** 账号 A 多次流失败，而账号 B 使用同一个代理
- **THEN** 该流熔断仅影响 A，立即重复的无可用账号诊断共享有界结果。

### Requirement: S09 SSE 已出字失败归因与读线程保护

服务 MUST 满足以下行为。已出字后失败写入内部诊断且避免重复客户端输出和重放；读 goroutine 的 panic 进入现有错误生命周期。

#### Scenario: S09 当前路径的目标行为

- **WHEN** 有效 SSE 内容后发生失败或读服务异常退出
- **THEN** 服务记录终止诊断，结束当轮并保持已发送内容不重放。

### Requirement: S10 Vertex Claude 工具、PDF 和流协议

服务 MUST 满足以下行为。在已有 Vertex Claude 路径保留工具顺序、错误、PDF、思考签名和缓存用量，按终止原因区分拒绝与无内容失败。

#### Scenario: S10 当前路径的目标行为

- **WHEN** Vertex Claude 处理 PDF 工具结果并接收模型终止事件
- **THEN** 工具媒体和顺序得以保留，终止原因与用量按 Claude 格式呈现。

### Requirement: S11 Antigravity 授权状态与 Retry-After

服务 MUST 满足以下行为。区分访问 token 到期和需要重新授权，只有确认恢复时才清除可恢复状态。上游 429 进入本地有界退避，合适时保留客户端等待提示。

#### Scenario: S11 当前路径的目标行为

- **WHEN** Antigravity 配额读取遇到 token 到期或已有授权需要恢复
- **THEN** 页面呈现与状态匹配的提示，并且只有确认恢复时才清除已有状态。

### Requirement: S12 SQLite 用户用量排序和代理搜索

服务 MUST 满足以下行为。先按完整筛选结果进行用量排序再分页，保持用量口径、缺省值及稳定并列顺序；代理列表支持按名称或 host 查找。

#### Scenario: S12 当前路径的目标行为

- **WHEN** 管理员在多个 SQLite 结果页中按用量排序或按代理 host 搜索
- **THEN** 排序覆盖整组筛选结果再分页，代理搜索返回符合名称或 host 的记录。

### Requirement: S13 按扣费事件去重低余额通知

服务 MUST 满足以下行为。独立成功扣费可再次触发阈值事件，同一扣费的重复处理保持去重，既有 Simple 模式等控制继续执行。

#### Scenario: S13 当前路径的目标行为

- **WHEN** 同一低余额扣费被重新处理，之后又有独立扣费跨过阈值
- **THEN** 重放不产生第二条通知，独立扣费可以产生新通知。

### Requirement: S14 前端依赖安全维护

服务 MUST 满足以下行为。更新 DOMPurify 和 vue-i18n 及必要的锁文件闭包，保留 fork Vue、xlsx 和其他无关锁定。

#### Scenario: S14 当前路径的目标行为

- **WHEN** 按锁文件构建前端并使用已有消毒与 i18n 功能
- **THEN** 安装解析至维护版本，生产构建与两类现有功能测试通过。

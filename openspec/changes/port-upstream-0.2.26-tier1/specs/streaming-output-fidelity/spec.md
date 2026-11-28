## ADDED Requirements

### Requirement: v0.2.26 F03 无 index 并行工具与截断终态

Chat 流缺失 index 时 SHALL 区分并行工具调用；length 截断 SHALL 以 response.incomplete 收尾且事件名与 response.status 一致。

#### Scenario: F03 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** Chat 流缺失 index 时 SHALL 区分并行工具调用；length 截断 SHALL 以 response.incomplete 收尾且事件名与 response.status 一致。

#### Scenario: F03 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** 缺 index 的不同/相同/空 id、显式 index 交错、工具参数合法性、output_index/序号、length/stop/tool_calls、单次终态与既有 usage。
- **AND** 截断事件名属于可见协议变化；保留标准有 index 流和已实现的终态/usage 语义，不改变模型/计价。

### Requirement: v0.2.26 F11 旧 Gemini JavaScript 客户端心跳兼容

已识别的 js-genai<1.32 客户端 SHALL 不收到会破坏其解析的 SSE 注释心跳；新版本继续当前心跳。

#### Scenario: F11 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** 已识别的 js-genai<1.32 客户端 SHALL 不收到会破坏其解析的 SSE 注释心跳；新版本继续当前心跳。

#### Scenario: F11 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** UA/X-Goog-Api-Client 两来源、1.30/1.31/1.32/2.x、非法版本、现有Go/Python、取消/空闲、真实TCP SSE保活与终态。
- **AND** 版本阈值使用冻结来源合同，不声称本轮重新验证Google SDK发行；不关闭其它客户端的正常保活。

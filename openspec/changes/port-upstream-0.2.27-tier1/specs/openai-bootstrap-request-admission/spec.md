## ADDED Requirements

### Requirement: v0.2.27 F01 Codex 任意 agent 命名空间独立上下文归一化

任意无 call_id 的 agent 命名空间独立 function_call_output 上下文 SHALL 转为保留原文的非可信 user 上下文消息，已知名称保留原有格式校验，未知名称仅在匹配安全标签正则时嵌入标签名否则回落 agent_context。

#### Scenario: F01 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** 任意无 call_id 的 agent 命名空间独立 function_call_output 上下文 SHALL 转为保留原文的非可信 user 上下文消息，已知名称保留原有格式校验，未知名称仅在匹配安全标签正则时嵌入标签名否则回落 agent_context。

#### Scenario: F01 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** browser_tabs、任意未知合法/非法标签名、转义键/值、已知 9 类名称格式校验、HTTP 与 WS 入站首轮及历史回放；真实 call_id、非 agent 命名空间、重复 JSON 字段与大整数保持现有边界。
- **AND** 不引入来源 openai_call_output_probe.go 整套零拷贝基础；不放宽普通未知 function_call_output 校验，不改变 developer/system 权限边界。

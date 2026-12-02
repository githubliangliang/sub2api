## ADDED Requirements

### Requirement: v0.2.27 S05 Antigravity 会话中途 system 通知保留原位以提升前缀缓存命中

Antigravity Claude→Gemini 转换中首条 model 消息之前的 system 消息 SHALL 继续进入 systemInstruction；首条 model 消息之后的 system 通知 SHALL 包裹为 <system-reminder> 留在原会话位置的 user turn，且紧跟 functionCall 之后时延后至下一个 user turn 以维持 functionCall→functionResponse 相邻合同。

#### Scenario: S05 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** Antigravity Claude→Gemini 转换中首条 model 消息之前的 system 消息 SHALL 继续进入 systemInstruction；首条 model 消息之后的 system 通知 SHALL 包裹为 <system-reminder> 留在原会话位置的 user turn，且紧跟 functionCall 之后时延后至下一个 user turn 以维持 functionCall→functionResponse 相邻合同。

#### Scenario: S05 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** 首轮/多轮 system 字符串与带 cache_control 文本块规范化一致、工具调用后 system 通知不插队到 functionCall 与 functionResponse 之间、连续 model 间与尾部悬空通知正确落盘、与 v0.2.26 F07 并行工具媒体排序及思考签名兼容、SQLite cache_read 计费回归。
- **AND** 可见协议与计费构成变化：cache_read 占比提升；不得破坏 Gemini 工具调用相邻约束、thinking signature 或已有身份中性化逻辑。

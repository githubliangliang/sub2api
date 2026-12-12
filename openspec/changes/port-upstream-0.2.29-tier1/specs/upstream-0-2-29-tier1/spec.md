## ADDED Requirements

### Requirement: F01 新模型与自定义模型保留 max

新模型与自定义模型显式 max SHALL 原样转发和记录。仅明确的 GPT-5 至 GPT-5.5 旧型号及已知后缀继续归一化为 xhigh。

#### Scenario: F01 acceptance 1

- **WHEN** 执行验收条件「未知型号 max 不被降级，已支持的 GPT-6.2/5.6 保持 max」
- **THEN** 系统满足该条件并保存独立验收证据

#### Scenario: F01 acceptance 2

- **WHEN** 执行验收条件「旧型号、日期/effort/compact 后缀及相似但不相等名称分别验证」
- **THEN** 系统满足该条件并保存独立验收证据

#### Scenario: F01 acceptance 3

- **WHEN** 执行验收条件「Anthropic 转换、原生 Responses、Chat 和用量 requested/effective 结果一致」
- **THEN** 系统满足该条件并保存独立验收证据

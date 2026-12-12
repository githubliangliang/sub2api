## ADDED Requirements

### Requirement: S01 GPT-6.3 Astra 全链路支持

系统 SHALL 支持 gpt-6.3-astra、日期快照和受支持的 effort 后缀，提供正确的目录、请求处理、分组策略和计价。

#### Scenario: S01 acceptance 1

- **WHEN** 执行验收条件「模型白名单、默认映射、OpenCode 配置、Codex 下载/中继/本地回退均可发现 Astra；日期快照转发保留日期，不误当 effort」
- **THEN** 系统满足该条件并保存独立验收证据

#### Scenario: S01 acceptance 2

- **WHEN** 执行验收条件「冻结 Codex rust-v0.177.3 元数据与提示词；仅替换空或精确旧默认模板，保留管理员自定义模板和显式上游能力」
- **THEN** 系统满足该条件并保存独立验收证据

#### Scenario: S01 acceptance 3

- **WHEN** 执行验收条件「HTTP、透传、WS 首轮/后续轮及 Claude/Chat 转换在解析最终映射模型后拒绝 none/minimal，清理不兼容采样和 logprobs」
- **THEN** 系统满足该条件并保存独立验收证据

#### Scenario: S01 acceptance 4

- **WHEN** 执行验收条件「持久推理 disabled 与 reasoning.experimental.persistent 遵守上限；只处理最新有效 configuration_update，历史记录不污染前缀；映射后和组合组重验，避免重复映射」
- **THEN** 系统满足该条件并保存独立验收证据

#### Scenario: S01 acceptance 5

- **WHEN** 执行验收条件「拒绝时输出一次明确错误，已提交 SSE 使用合法失败事件；不选号重试、不重复写 JSON/SSE，释放槽」
- **THEN** 系统满足该条件并保存独立验收证据

#### Scenario: S01 acceptance 6

- **WHEN** 执行验收条件「短上下文每百万输入/输出/缓存写/读为 $8/$40/$10/$0.4；Fast 2×，不宣告 Ultrafast；12h 缓存写 $20」
- **THEN** 系统满足该条件并保存独立验收证据

#### Scenario: S01 acceptance 7

- **WHEN** 执行验收条件「272000 与 272001 全输入含缓存边界验证输入/缓存 2×、输出 1.5×；订阅默认豁免及显式账号配置按现有政策；资源价和两层 fallback 一致」
- **THEN** 系统满足该条件并保存独立验收证据

#### Scenario: S01 acceptance 8

- **WHEN** 执行验收条件「API 1050000/922000/128000 与 Codex 272000/872000 窗口分开；订阅和官方 API 支持音频，自定义中转按实测能力声明」
- **THEN** 系统满足该条件并保存独立验收证据

#### Scenario: S01 acceptance 9

- **WHEN** 执行验收条件「实际本地 HTTP/SSE/WS、SQLite 用量/去重/固定 quota、独立账号成本及前端构建和桌面/移动验证通过；既有 GPT-6.2 不回归」
- **THEN** 系统满足该条件并保存独立验收证据

### Requirement: S02 按实际转发模型执行冷却

系统 SHALL 使冷却写入和后续调度使用同一最终转发模型，兼容原有映射键且隔离其他模型。

#### Scenario: S02 acceptance 1

- **WHEN** 执行验收条件「OAuth 前缀别名和 API Key 透传的 HTTP 503、SSE 错误与缓冲错误后，下次选择跳过冷却账号」
- **THEN** 系统满足该条件并保存独立验收证据

#### Scenario: S02 acceptance 2

- **WHEN** 执行验收条件「对齐现有实际转发解析：普通映射、raw Chat 优先、透传忽略普通映射、compact 专用映射；保留旧键兼容」
- **THEN** 系统满足该条件并保存独立验收证据

#### Scenario: S02 acceptance 3

- **WHEN** 执行验收条件「仅纳入必要的模型解析前置，不引入未选调度框架；真实本地 HTTP/SQLite 快照重载和竞态验证」
- **THEN** 系统满足该条件并保存独立验收证据

#### Scenario: S02 acceptance 4

- **WHEN** 执行验收条件「冷却过期恢复、无冷却、未受限其他模型、Grok/Claude 既有行为保持」
- **THEN** 系统满足该条件并保存独立验收证据

### Requirement: S03 Go 与 HTTP/2 安全维护

构建与运行依赖 SHALL 使用修复 GO-2026-7052 的 Go 和 x/net，且本 fork 的 SQLite、生成代码与发布流程保持兼容。

#### Scenario: S03 acceptance 1

- **WHEN** 执行验收条件「核对官方公告受影响版本/调用路径，区分受影响依赖与已证实生产利用」
- **THEN** 系统满足该条件并保存独立验收证据

#### Scenario: S03 acceptance 2

- **WHEN** 执行验收条件「按本地 MVS 实测 Go 1.27.5 与 x/net v0.64.0 的必要依赖闭包，保留无关直接锁定」
- **THEN** 系统满足该条件并保存独立验收证据

#### Scenario: S03 acceptance 3

- **WHEN** 执行验收条件「同步本 fork CI/Release/安全扫描/容器及文档的 Go 断言，验证 Ent/Wire 可生成并审查差异」
- **THEN** 系统满足该条件并保存独立验收证据

#### Scenario: S03 acceptance 4

- **WHEN** 执行验收条件「全量 Go unit/integration、定向 HTTP/2/代理/race、lint、CGO_ENABLED=0 embed 与版本输出通过」
- **THEN** 系统满足该条件并保存独立验收证据

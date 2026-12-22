# 行为设计与验收条件

## S01 Claude OAuth 禁止透传与持久化 claude-desktop-3p 标识

Claude OAuth 账号指纹生成、用量查询、计费头与转发请求 SHALL 拒绝并清理 `claude-desktop-3p` 标识、将 `cc_entrypoint` 归一化为 `cli`，以本 fork 既有头与 sjson 边界适配。

- 带 claude-desktop-3p 的客户端请求不会将该标识写入 OAuth 指纹或转发至上游
- OAuth 用量拉取、count_tokens 与正常 Claude Code CLI 请求行为保持兼容

## S02 Anthropic 透传流式带内 SSE 错误触发错误策略与首字前切号

Anthropic API Key 透传流式路径 SHALL 在首字输出前缓冲判定 HTTP 200 带内 SSE 错误与空流，触发既有错误策略、账号冷却、Ops 记错与首字前切号。

- 首字前遇 SSE error 或空流可触发换号并记录上游错误与冷却状态
- 已向客户端输出内容后保持不重放并记录流内错误，正常 SSE 透传与用量不回归

## S03 官方 Anthropic API Key 标准连通性测试与 BetaPolicy 评估

官方 api.anthropic.com API Key 账号连通性测试 SHALL 使用标准 Messages 探测而不强制附带 Claude Code 伪装头/提示；全部 Claude 连通性测试 SHALL 经 BetaPolicy 评估过滤或拦截。

- 官方 Anthropic API Key 探测走标准 Messages 请求，OAuth 与第三方中转保持原探测方式
- 配置的 BetaPolicy 过滤/阻断规则在 Claude 连通性测试中生效

## S04 GPT-6.2/6.3 Codex OAuth system 转 developer 与可缓存默认前缀

GPT-6.2/6.3 经 Codex OAuth 转发时 SHALL 将 input 中的 system 原地转为 developer 而不镜像进顶层 instructions，并在缺失 instructions 时把合成默认提示注入为可缓存 developer 前缀（保持靠前 additional_tools 与 configuration_update 顺序）。

- GPT-6.2/6.3 Codex OAuth 将 system 转 developer 且顶层 instructions 保持为空字符串
- 缺失 instructions 时合成默认提示注入在 additional_tools 与 configuration_update 之后、对话之前；旧型号与 compact 行为不变

## S05 Codex OAuth 保留 max_output_tokens 与兼容路径 400 剥离重试

Codex OAuth 路径 SHALL 默认保留非空 max_output_tokens（compact 除外），并在 Responses/Chat/Messages 兼容路径支持遇上游 400 拒绝字段时有界剥离重试；舍弃本地不存在的注释文件 hunk。

- Codex OAuth 转发保留显式 max_output_tokens，compact 与 null 值按边界处理
- 上游 400 明确拒绝 max_output_tokens 时 Responses/Chat/Messages 兼容路径单次剥离重试成功

## S06 Codex OAuth 与 400 重试剥离 prompt_cache_breakpoint

Codex OAuth 规范化与 API Key 400 拒绝字段重试 SHALL 剥离顶层、`input[N]` 及 `input[N].content[M]` 中的 `prompt_cache_breakpoint`，以本地独立实现完成而不引入整份 #9558。

- Codex OAuth 请求中三处位置的 prompt_cache_breakpoint 均被剥离且保留其余字段
- OpenAI API Key 遇 400 拒绝 prompt_cache_breakpoint 时触发单次剥离重试

## S07 OpenAI WebSocket 帧保留 additional_tools 与 item_reference 原生 UUID

OpenAI WebSocket 帧 SHALL 保留 Codex `additional_tools` 及其对应 `item_reference` 的原生连字符 UUID 避免预热后首轮 1011 断连，同时在 HTTP 与 HTTP 桥接路径维持既有压缩兼容。

- WS 直连帧保留 additional_tools 与 item_reference 原生 UUID
- HTTP 与 WS→HTTP 桥接路径仍执行兼容 ID 压缩且不破坏续链

## S08 OpenAI OAuth Responses 从显式会话头派生稳定 prompt_cache_key

OpenAI OAuth `/v1/responses` 请求缺失 `prompt_cache_key` 但携带显式会话头时 SHALL 派生稳定的 UUID 缓存键，提升提示词缓存命中率。

- 显式传入 prompt_cache_key 时原样保留不被覆盖
- 缺失 prompt_cache_key 且携带显式会话头时同会话派生一致的稳定缓存键

## S09 Responses 含 WS 与 Chat 回退按分组策略准确记录实际转发推理强度

分组推理策略生效后，Responses、WS 及 Chat 回退路径的用量记录 SHALL 准确反映 `input[].configuration_update` 与序列化后实际转发给上游的推理强度。

- 含 configuration_update 的 Responses/WS 请求记录最终实际转发 effort
- Responses→Chat 回退路径从序列化后的 Chat 请求体提取有效 effort 并保留 requested/effective 字段

## S10 WS 候选拒绝隔离与网关转发失败回滚试探性粘性会话绑定

OpenAI 旧调度路径在 WS 探测失败或快照变更时 SHALL 不覆写既有 HTTP 粘性绑定；网关所有试探性粘性会话绑定在转发未送达失败时 SHALL 回滚，且仅在成功服务后刷新 TTL。

- 所有候选不支持 WS 或槽位获取期间快照变更时原有 HTTP 粘性绑定保持完整
- 转发在未送达阶段失败退出时回滚新试探性粘性绑定，已有绑定不被误删，成功后正确续期 TTL

## S11 OpenAI 流内失败临时不可调度规则与确定性客户端错误 400 归类

OpenAI HTTP 200 流内确定性客户端错误 SHALL 由 502 改为返回 HTTP 400 `invalid_request_error` 且不触发换号、冷却或计入账号错误率（破坏性状态码变更）；其余可恢复流内失败事件 SHALL 按规则评估账号自定义临时不可调度规则。

- 非流式/流式确定性客户端错误返回 400 invalid_request_error 且隔离账号健康度与错误率
- 非确定性流内失败（response.failed/error）触发账号自定义 temp_unschedulable_rules 并记录 Ops 诊断

## S12 Chat Completions 原始透传与 CC 回退流式接入空闲超时

Chat Completions 原始透传与 CC 回退流式读取 SHALL 接入 `gateway.stream_data_interval_timeout` 空闲超时，超时后及时终止并上报流超时处理以防 1C1G 挂死占槽。

- 两条流式路径在超过 stream_data_interval_timeout 无数据时主动中止并释放槽位
- 配置为 0 或正常持续输出时不误中断流式响应

## S13 Grok Responses reasoning 补齐 summary 并在去密文重试后丢弃空推理项

Grok Responses 输入净化 SHALL 为缺失 `summary` 的 `reasoning` 项补齐 `summary: []`，且在因无效 `encrypted_content` 剥离重试时丢弃残留空推理壳。

- 缺失 summary 的 Grok reasoning 输入项补齐 summary: [] 且保留原字段
- 剥离 encrypted_content 后无剩余内容的空 reasoning 项在重试体中被剔除，非空推理项保留

## S14 账号映射/请求头缓存并发竞态修复与 Anthropic 分组 Codex 图片输入声明

共享 `*Account` 的 `GetModelMapping` 与 `GetHeaderOverrides` SHALL 使用无竞态快照与分片锁避免并发数据竞态；Anthropic 分组的 Codex 模型目录 SHALL 为 Claude 模型（含 Bedrock 跨区 ID）声明图片输入能力而不误标第三方非 Claude 模型。

- 高并发读写 GetModelMapping 与 GetHeaderOverrides 通过 go test -race 零竞态
- Anthropic 分组 Codex 目录对 Claude/Bedrock Claude 声明 image 输入，第三方非 Claude 模型不误声明

## S15 OpenAI 额度刷新遇已吊销令牌标错停调与前端 401 隔离（SQLite 适配）

OpenAI 额度查询/刷新遇已吊销 OAuth 令牌时 SHALL 以 SQLite 条件更新标记账号异常停调并驱逐令牌缓存（使用本 fork SQLite `json()`/`IS` 语法，不引入 PG 语法或受限 admin Key）；前端 SHALL 不因上游 401 误刷管理员会话，并优先展示账号错误状态。

- 真实 SQLite 上吊销 OAuth 令牌的额度刷新在凭据未变时标错停调，凭据已更新时 CAS 不误覆盖
- 前端收到 OPENAI_QUOTA_UPSTREAM_ERROR 401 不触发管理员 JWT 刷新/登出，状态徽标优先展示错误

## S16 Gemini 与 Antigravity 发现/思考档位/亚秒重试/累计用量修复

Gemini 模型发现 SHALL 跳过带 `model_mapping` 的账号；Antigravity/Gemini 思考档位后缀识别与用量审计 SHALL 兼容 `-xhigh`/`-minimal`/`-max` 基础模型响应；AI Studio API Key 亚秒级 429 SHALL 按提示短退避而非冷却至午夜（同时修正 0s 遮蔽）；Gemini/Antigravity 流式 SHALL 按字段累计 usageMetadata 并兼容 snake_case 与缺失生图 token 提示。

- 带 model_mapping 的高优 Gemini 账号不再主导上游模型发现
- Gemini 思考档位后缀返回基础模型不再误判模型不一致，历史用量表展示一致
- 亚秒级 Retry-After 提示与 retryDelay 0s 组合不再误冷却至午夜；流式部分帧不覆写已累计 usage

## S17 独立生图倍率/GLM-5.4 兜底价与管理后台兼容修复

启用独立生图倍率的分组在按 token 计费生图时 SHALL 仅对图片 token 应用生图倍率（破坏性计费修正）；兜底价 SHALL 补齐 `glm-5.4` 与 `glm-5.3-flashx`（破坏性兜底价修正）；用量清理弹窗 SHALL 仅保留支持筛选项并预览清理范围；简易模式侧边栏 SHALL 仅按本地已有路由（`/available-channels`、`/admin/channels/monitor`）开放渠道开关且不引入不存在的 `/monitor` 死链；重启健康检查 SHALL 指向网关基址并在卸载时取消轮询。

- token 计费生图请求中图片 token 与文本/缓存 token 分别按独立倍率与基础倍率结算，SQLite 去重与固定配额保持一致
- glm-5.4 与 glm-5.3-flashx 命中官方兜底价而非 glm-5 旧价；用量清理弹窗展示准确预览范围
- 简易模式侧边栏按开关展示本地有效渠道入口（不含死链 /monitor）并保留 /dashboard 与 /admin/menu；VersionBadge 轮询使用网关基址并在卸载清理定时器

不得将评估探针的预期失败或既有基线通过计作实施验收。保持 SQLite-only/miniredis/simple mode、固定配额窗口、usage dedup、64MiB/40MiB/8MiB/120s 及 32MiB/128MiB WS 回放边界。

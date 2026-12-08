# 上游 v0.2.28 适配评估

## 1. 来源与分档

Fork `b3e43bbc7f9a79dc33d35fa0be9bf48deb4e1dcc`，VERSION 1.1.30，Go 1.27.4，SQLite 230 / auth 21。上游 [v0.2.28](https://github.com/Wei-Shaw/sub2api/releases/tag/v0.2.28) 发布于 2026-12-07 09:49:17 UTC，tag commit `aa5d53fe81509314f371d53e3b3aa6495ac88b00`，复核时官方 main 指向同一提交。比较起点 v0.2.27 `4f41f253f4422753ce7ba16f7ad7ab5d0bdf05e5`。

完整窗口 166 个非 merge 提交，48 个整 PR 和 2 个直接提交。选定 27 簇、35 个 PR 来源。第一档 13 簇，第二档 14 簇。逐候选 SHA、分档和切片见[完整决策](evidence-0.2.28/decisions.md)。

## 2. 方法

复用 Claude 会话中的冻结证据。以首父差异冻结整 PR，逐文件先反向后正向 `git apply --check`，582 个候选文件态为 A1/C269/X254/N58。结合本地代码入口、缺失符号、支持的配置和用户场景判定；可应用不保证可编译。

## 3. 第一档

| 簇 | 来源 | 行为 |
|---|---|---|
| F01 | #8302, #9256 | WS → HTTP 桥接拒绝未知父响应 |
| F02 | #9224 | Responses 识别仅推理的空输出 |
| F03 | #9275 | 误标 SSE 的非流式 JSON 用量 |
| F04 | #9078 | Codex 模型目录下载 |
| F05 | #9255 | Grok 输入超长错误兼容 |
| F06 | #9158 | Claude 缓存断点计数 |
| F07 | #9225 | 自定义 API Key 创建统一失败响应 |
| F08 | #9218 | 内容审查排除内联图片原始编码 |
| F09 | #9219 | 兼容端点共用上游错误策略 |
| F10 | #9237 | 池模式保持账号可调度 |
| F11 | #9251 | Gemini 模型列表分页 |
| F12 | #9264 | 已存在的 OpenAI GLM 推理映射 |
| F13 | #9254 | 管理端用户页移动布局 |

### F01 WS → HTTP 桥接拒绝未知父响应

只接受连接内可回放的已完成响应、已有映射且 store 开启的同账号 API Key 首轮，以及现有 Grok 例外。历史超限优先返回 1013，其他未解析父响应返回 1008。 实际桥接帧覆盖未知父响应、成功续接与历史超限。

候选文件入口包括 `backend/internal/service/openai_ws_forwarder_ingress.go`。完整候选文件及 hunk 见[文件态](evidence-0.2.28/files.tsv)和[hunk 清单](evidence-0.2.28/hunks.tsv)。

### F02 Responses 识别仅推理的空输出

只有 reasoning 项的 completed 进入空响应处理，空 error 不掩盖有意义的终止错误。 验证可见文本、工具输出和合法终止错误，确认只在输出前换号。

候选文件入口包括 `backend/internal/service/openai_gateway_response_handling.go`, `backend/internal/service/openai_silent_refusal.go`。完整候选文件及 hunk 见[文件态](evidence-0.2.28/files.tsv)和[hunk 清单](evidence-0.2.28/hunks.tsv)。

### F03 误标 SSE 的非流式 JSON 用量

Content-Type 误标为 SSE 而正文为合法 JSON 时，仍按 JSON 记录用量，保留真实 SSE 成帧和 usage 提取。 覆盖直通与转换路径、缓存 token 和已有计费去重。

候选文件入口包括 `backend/internal/service/openai_gateway_passthrough.go`, `backend/internal/service/openai_gateway_response_handling.go`。完整候选文件及 hunk 见[文件态](evidence-0.2.28/files.tsv)和[hunk 清单](evidence-0.2.28/hunks.tsv)。

### F04 Codex 模型目录下载

生成下载地址时使用 format=codex，显式 client_version 继续用于目录探测。目录来自本地已配置模型。 验证下载、显式客户端版本、默认 OpenAI 模型列表和路由鉴权。

候选文件入口包括 `backend/internal/server/routes/gateway.go`, `frontend/src/api/codex.ts`。完整候选文件及 hunk 见[文件态](evidence-0.2.28/files.tsv)和[hunk 清单](evidence-0.2.28/hunks.tsv)。

### F05 Grok 输入超长错误兼容

识别 Grok 特定错误，按 context_length_exceeded 返回并保留已验证的上下文窗口提示。 用普通 Grok 400、非 Grok 错误和已有敏感信息脱敏作对照。

候选文件入口包括 `backend/internal/service/grok_upstream_errors.go`, `backend/internal/service/openai_gateway_upstream_errors.go`, `backend/internal/service/openai_upstream_client_error.go`。完整候选文件及 hunk 见[文件态](evidence-0.2.28/files.tsv)和[hunk 清单](evidence-0.2.28/hunks.tsv)。

### F06 Claude 缓存断点计数

修剪已有 cache_control 时计入顶层断点，保留总数及本地保留顺序。 验证有顶层四断点限制、无顶层负对照和既有 TTL。

候选文件入口包括 `backend/internal/pkg/apicompat/types.go`, `backend/internal/service/chat_completions_cache_control.go`, `backend/internal/service/gateway_claude_oauth_body.go`, `backend/internal/service/gateway_forward_as_chat_completions.go`, `backend/internal/service/openai_gateway_chat_completions_anthropic_native.go`。完整候选文件及 hunk 见[文件态](evidence-0.2.28/files.tsv)和[hunk 清单](evidence-0.2.28/hunks.tsv)。

### F07 自定义 API Key 创建统一失败响应

对不可使用的自定义值统一返回 HTTP 400 API_KEY_UNAVAILABLE，保留限频和唯一约束处理。 用服务桩检查公开错误合同和合法创建。

候选文件入口包括 `backend/internal/service/api_key_service.go`。完整候选文件及 hunk 见[文件态](evidence-0.2.28/files.tsv)和[hunk 清单](evidence-0.2.28/hunks.tsv)。

### F08 内容审查排除内联图片原始编码

审查快照省略图片的原始 base64，保留正文与正常媒体描述。 验证文本、媒体上下文和转发请求不因快照净化而改变。

候选文件入口包括 `backend/internal/securityaudit/prompt_inline_data.go`, `backend/internal/securityaudit/prompt_snapshot.go`。完整候选文件及 hunk 见[文件态](evidence-0.2.28/files.tsv)和[hunk 清单](evidence-0.2.28/hunks.tsv)。

### F09 兼容端点共用上游错误策略

现有 Chat Completions 与 Responses 转发记录脱敏 Ops 错误并使用配置的错误规则；默认仅保留受支持的客户端请求错误。 验证非换号路径、原始上游规则匹配、标准错误封装与换号保持。

候选文件入口包括 `backend/internal/service/gateway_forward_as_chat_completions.go`, `backend/internal/service/gateway_forward_as_responses.go`。完整候选文件及 hunk 见[文件态](evidence-0.2.28/files.tsv)和[hunk 清单](evidence-0.2.28/hunks.tsv)。

### F10 池模式保持账号可调度

在池模式的 model_not_found 与传输不可达路径保持池策略，普通账号继续适用原有冷却判定。 覆盖池和非池、404/401 与传输故障。

候选文件入口包括 `backend/internal/service/openai_upstream_transport_error.go`, `backend/internal/service/ratelimit_service.go`。完整候选文件及 hunk 见[文件态](evidence-0.2.28/files.tsv)和[hunk 清单](evidence-0.2.28/hunks.tsv)。

### F11 Gemini 模型列表分页

AI Studio 模型列表调用只透传 pageSize 和 pageToken，列表之外的请求保留自身参数约定。 使用本地 HTTP 上游核对两页、转义 token 与其他参数。

候选文件入口包括 `backend/internal/handler/gemini_v1beta_handler.go`, `backend/internal/service/gemini_models_endpoints.go`。完整候选文件及 hunk 见[文件态](evidence-0.2.28/files.tsv)和[hunk 清单](evidence-0.2.28/hunks.tsv)。

### F12 已存在的 OpenAI GLM 推理映射

GLM-5.4、GLM-5.3-Flash 保留显式 low，其他模型保持当前归一化。 覆盖现有 GLM 模型与默认、显式 effort，保留请求值与有效值的记录。

候选文件入口包括 `backend/internal/service/gateway_request.go`。完整候选文件及 hunk 见[文件态](evidence-0.2.28/files.tsv)和[hunk 清单](evidence-0.2.28/hunks.tsv)。

### F13 管理端用户页移动布局

窄屏可访问用户操作、分页和平台用量明细，支持触屏展开与语义状态。 用组件测试和窄屏浏览器验证主要控件及桌面布局。

候选文件入口包括 `frontend/src/components/common/DataTable.vue`, `frontend/src/components/user/PlatformUsageBreakdown.vue`, `frontend/src/components/user/UserAttributesConfigModal.vue`, `frontend/src/views/admin/UsersView.vue`。完整候选文件及 hunk 见[文件态](evidence-0.2.28/files.tsv)和[hunk 清单](evidence-0.2.28/hunks.tsv)。

## 4. 第二档

| 簇 | 来源 | 行为 |
|---|---|---|
| S01 | #9208 | Codex WS 父响应亲和与完整回放 |
| S02 | #9214 | Codex 单独命名委派与窗口滚动 |
| S03 | #9033 | Codex heartbeat 与 ExternalMessage |
| S04 | #9252, #8560 | OpenAI 容量不足响应与退避 |
| S05 | #9213, #9286 | WS 消息阈值与代理读体约定 |
| S06 | #9239 | Codex WS 并发等待 |
| S07 | #9230 | Codex 模型目录本地回退 |
| S08 | #9217 | 账号与代理的流熔断及诊断 |
| S09 | #9222, #9284 | SSE 已出字失败归因与读线程保护 |
| S10 | #9166, #9278 | Vertex Claude 工具、PDF 和流协议 |
| S11 | #9233, #9236 | Antigravity 授权状态与 Retry-After |
| S12 | #9247, #9232 | SQLite 用户用量排序和代理搜索 |
| S13 | #9146 | 按扣费事件去重低余额通知 |
| S14 | #9250, #9269 | 前端依赖安全维护 |

### S01 Codex WS 父响应亲和与完整回放

已有 OpenAI 父响应维持账号亲和。无法完整恢复时以明确错误结束会话。裸 previous_response_not_found 尽快结束当前轮。 覆盖真实 WS、跨账号、回放历史缺失、占用槽释放及桥接组合。

候选文件入口包括 `backend/internal/handler/openai_gateway_handler.go`, `backend/internal/service/openai_account_scheduler_unit.go`, `backend/internal/service/openai_gateway_service.go`, `backend/internal/service/openai_ws_forwarder_ingress.go`。完整候选文件及 hunk 见[文件态](evidence-0.2.28/files.tsv)和[hunk 清单](evidence-0.2.28/hunks.tsv)。

### S02 Codex 单独命名委派与窗口滚动

无 call_id 的命名委派保留独立含义。WS/HTTP 桥接将后续轮次的窗口继承及更新映射到相应上游请求。 覆盖命名委派与真正工具续接，以及多轮窗口切换。

候选文件入口包括 `backend/internal/service/openai_responses_input_compat.go`, `backend/internal/service/openai_tool_continuation.go`, `backend/internal/service/openai_ws_forwarder_ingress.go`, `backend/internal/service/openai_ws_forwarder_payload.go`。完整候选文件及 hunk 见[文件态](evidence-0.2.28/files.tsv)和[hunk 清单](evidence-0.2.28/hunks.tsv)。

### S03 Codex heartbeat 与 ExternalMessage

识别有效 heartbeat 指令中的常见文本分隔符，保留外部消息标识的原生语义及其他 session 命名空间。 覆盖合法 heartbeat、普通输入和真实 tool call/output。

候选文件入口包括 `backend/internal/handler/openai_gateway_handler.go`, `backend/internal/service/openai_codex_transform.go`, `backend/internal/service/openai_gateway_forward.go`, `backend/internal/service/openai_responses_namespace.go`, `backend/internal/service/openai_responses_rejected_field_retry.go`。完整候选文件及 hunk 见[文件态](evidence-0.2.28/files.tsv)和[hunk 清单](evidence-0.2.28/hunks.tsv)。

### S04 OpenAI 容量不足响应与退避

容量信号要求的等待超过预算时跳过同账号重试，客户端错误去掉会触发过长等待的字段，保留正常限流语义及 WS 瞬态重试。 核对短/长 Retry-After、容量与配额错误、输出边界以及现有 cap。

候选文件入口包括 `backend/internal/handler/failover_loop.go`, `backend/internal/handler/openai_alpha_search.go`, `backend/internal/handler/openai_chat_completions.go`, `backend/internal/handler/openai_embeddings.go`, `backend/internal/handler/openai_gateway_handler.go`, `backend/internal/handler/openai_images.go`。完整候选文件及 hunk 见[文件态](evidence-0.2.28/files.tsv)和[hunk 清单](evidence-0.2.28/hunks.tsv)。

### S05 WS 消息阈值与代理读体约定

有效上游 WS 消息大小提示参与桥接判定，服务端配置作为独立边界；维护本地 32/128 MiB 回放上限。补充 Nginx 与已发布读体超时的运维说明。 验证无提示、有效/无效提示及门限边界，核对示例和配置默认。

候选文件入口包括 `backend/internal/config/config.go`, `backend/internal/handler/openai_gateway_handler.go`, `backend/internal/service/openai_ws_forwarder_ingress.go`, `backend/internal/service/openai_ws_http_bridge.go`, `backend/internal/service/openai_ws_message_limit.go`, `backend/internal/service/openai_ws_pool.go`。完整候选文件及 hunk 见[文件态](evidence-0.2.28/files.tsv)和[hunk 清单](evidence-0.2.28/hunks.tsv)。

### S06 Codex WS 并发等待

用户并发槽忙时使用已有有界等待策略，排队超时与取消释放对应状态，多轮继续遵守各自槽生命周期。 验证获得槽、队列满、断开/超时与竞态。

候选文件入口包括 `backend/internal/handler/gateway_helper.go`, `backend/internal/handler/openai_gateway_handler.go`。完整候选文件及 hunk 见[文件态](evidence-0.2.28/files.tsv)和[hunk 清单](evidence-0.2.28/hunks.tsv)。

### S07 Codex 模型目录本地回退

已存在的目录中继不支持上游 /models 时回退到同一身份与组配置的本地目录，保留显式身份、原生错误和 ETag 同步边界。 覆盖回退、真实上游成功、原路错误、版本元数据和普通列表。

候选文件入口包括 `backend/internal/handler/openai_codex_models_handler.go`, `backend/internal/service/openai_codex_models_fallback.go`。完整候选文件及 hunk 见[文件态](evidence-0.2.28/files.tsv)和[hunk 清单](evidence-0.2.28/hunks.tsv)。

### S08 账号与代理的流熔断及诊断

熔断以账号与代理组合为键，重复的不可选账号诊断共享有界、短期结果，调度结果按现有业务规则执行。 验证共享代理隔离、缓存边界、并发合流和失效时的重新诊断。

候选文件入口包括 `backend/internal/config/config.go`, `backend/internal/service/gateway_model_availability.go`, `backend/internal/service/gateway_service.go`, `backend/internal/service/model_availability_diagnosis_cache.go`, `backend/internal/service/openai_gateway_model_availability.go`, `backend/internal/service/openai_gateway_service.go`。完整候选文件及 hunk 见[文件态](evidence-0.2.28/files.tsv)和[hunk 清单](evidence-0.2.28/hunks.tsv)。

### S09 SSE 已出字失败归因与读线程保护

已出字后失败写入内部诊断且避免重复客户端输出和重放；读 goroutine 的 panic 进入现有错误生命周期。 用普通 SSE、后置失败、裸错误及读线程失败的用例核对。

候选文件入口包括 `backend/internal/service/openai_gateway_passthrough.go`, `backend/internal/service/openai_gateway_response_handling.go`。完整候选文件及 hunk 见[文件态](evidence-0.2.28/files.tsv)和[hunk 清单](evidence-0.2.28/hunks.tsv)。

### S10 Vertex Claude 工具、PDF 和流协议

在已有 Vertex Claude 路径保留工具顺序、错误、PDF、思考签名和缓存用量，按终止原因区分拒绝与无内容失败。 验证真实 JSON/SSE 转换、PDF 工具结果、思考签名与成功/拒绝/失败。

候选文件入口包括 `backend/internal/pkg/antigravity/gemini_types.go`, `backend/internal/pkg/antigravity/response_transformer.go`, `backend/internal/pkg/antigravity/stream_transformer.go`, `backend/internal/service/antigravity_gateway_streaming.go`, `backend/internal/service/gemini_messages_compat_service.go`, `backend/internal/handler/gateway_handler_responses.go`。完整候选文件及 hunk 见[文件态](evidence-0.2.28/files.tsv)和[hunk 清单](evidence-0.2.28/hunks.tsv)。

### S11 Antigravity 授权状态与 Retry-After

区分访问 token 到期和需要重新授权，只有确认恢复时才清除可恢复状态。上游 429 进入本地有界退避，合适时保留客户端等待提示。 覆盖授权/降级界面、后台清状态、秒值与日期 Retry-After、默认上限。

候选文件入口包括 `backend/internal/service/account_usage_service.go`, `backend/internal/service/antigravity_oauth_service.go`, `backend/internal/service/antigravity_quota_fetcher.go`, `frontend/src/components/account/AccountUsageCell.vue`, `frontend/src/i18n/locales/en/admin/accounts.ts`, `frontend/src/i18n/locales/zh/admin/accounts.ts`。完整候选文件及 hunk 见[文件态](evidence-0.2.28/files.tsv)和[hunk 清单](evidence-0.2.28/hunks.tsv)。

### S12 SQLite 用户用量排序和代理搜索

先按完整筛选结果进行用量排序再分页，保持用量口径、缺省值及稳定并列顺序；代理列表支持按名称或 host 查找。 用真实 SQLite 多页数据、混合筛选、缺省用量及 Admin UI 查询参数验证。

候选文件入口包括 `backend/internal/repository/user_repo.go`, `frontend/src/i18n/locales/en/admin/overview.ts`, `frontend/src/i18n/locales/zh/admin/overview.ts`, `frontend/src/views/admin/UsersView.vue`, `backend/internal/repository/proxy_repo.go`, `frontend/src/components/common/ProxySelector.vue`。完整候选文件及 hunk 见[文件态](evidence-0.2.28/files.tsv)和[hunk 清单](evidence-0.2.28/hunks.tsv)。

### S13 按扣费事件去重低余额通知

独立成功扣费可再次触发阈值事件，同一扣费的重复处理保持去重，既有 Simple 模式等控制继续执行。 覆盖一次与重复扣费、没有跨阈值、充值后再次跨阈值。

候选文件入口包括 `backend/internal/service/balance_notify_service.go`, `backend/internal/service/gateway_usage_billing.go`。完整候选文件及 hunk 见[文件态](evidence-0.2.28/files.tsv)和[hunk 清单](evidence-0.2.28/hunks.tsv)。

### S14 前端依赖安全维护

更新 DOMPurify 和 vue-i18n 及必要的锁文件闭包，保留 fork Vue、xlsx 和其他无关锁定。 用 frozen lockfile、生产审计、实际构建和现有消毒/翻译调用测试验证。

候选文件入口包括 `frontend/package.json`, `frontend/pnpm-lock.yaml`。完整候选文件及 hunk 见[文件态](evidence-0.2.28/files.tsv)和[hunk 清单](evidence-0.2.28/hunks.tsv)。

## 5. 按需项与历史待办

新能力维持按需，包括 Simple 组隔离、请求压缩、CC-Switch 导入、MiniMax M4、复合池周边、未选的 Gemini Responses 和 Grounding。现有产品仍有上一轮的 #9191、#9190、#9200、#9135、#9195、#9204 使用场景判断；本版本没有为其补齐新消费者。需重新测量的 WS 大请求减拷贝、配置身份变量及名称同步继续保留为历史候选。历史清单和理由见[上轮报告](PORTING-0.2.27.md)和[历史待办复核](UNMERGED-REVIEW-2026-11-26.md)。

## 6. 本地不适用与既有保护

PostgreSQL 用户用量优化、无直连图片基座的 GPT Image 2.6、复合池与其专属回归、未引入的 OAuth deadline 日志、支付与上游发布文件列为第四档。#9239 唯一 A 态须以本地路径验证，反向检查可将删除缺失文件判为已应用。既有 v0.2.27 的 100 个实施文件在本轮基线上均匹配，旧 23 个活动变更共 652 项已完成任务保持历史记录。

## 7. 实施顺序

两个隔离工作树并行实施。合并时联合审查 WS ingress（F01、S01、S02、S05、S06）、OpenAI 重试与错误（F02、F03、F05、F09、F10、S04、S09）、目录（F04、S07）和用户页（F13、S12）。先合入两档产品差异，再运行独立回归、竞态、编译与浏览器验收，通过后本地提交。

## 8. 评估自测

冻结基线为后端 7 包 3,118 顶层 / 7,261 含子例通过（9 个既有跳过），前端 6 文件 88 用例通过。Go 隔离探针 16 项预期顶层失败、12 项对照通过，前端探针 4 项预期失败、2 项对照通过。保存了初始夹具问题和调整理由。独立 pnpm 可行性解析为 DOMPurify 3.5.1 和 vue-i18n 11.4.26，将生产审计的 4 项 high 降为 0，并保留 Vue 与 xlsx 锁定。详见[评估证据](evidence-0.2.28/MANIFEST.md)。

## 9. 复核要点

WS 消息阈值、父响应归属、完整回放检查分别解决不同前提，合并时需要验证先后次序。SQLite 的排序必须先应用完整筛选集和排序，再分页。pnpm 工作区的精确 override 会覆盖 package.json 的依赖范围，需同时核对 manifest、override 和锁文件。

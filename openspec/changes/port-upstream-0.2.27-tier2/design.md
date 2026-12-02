# Context

实际评估 HEAD `2957b1d670c0d8fbe323fd90e6b685d5b685449f`（v1.1.29）已有 21 份活动变更 / 579 项完成任务与干净工作区。当前提案未实施；新 32 项任务全未完成，实际实施起点另填 verification。

# Decisions

## S01 OpenAI 上游出字前 HTTP/2 连接重置同账号重试一次

OpenAI 上游已建连后的连接重置/EOF/GOAWAY 若发生在向客户端输出任何有效语义字节之前（纯心跳注释不计入）且请求体可重放、客户端未断开，SHALL 在同一账号上至多自动重试一次且不计入 failover/账号故障。

最小前置：OpenAICompactKeepaliveAdjustedWrittenSize、IsResponseCommitted、UpstreamFailoverError 与 Forward 循环均在本地存在；本地无插件系统（PluginTransportError 缺席），省略该插件分支即可。

边界约束：存在上游侧重复计费风险（若首次请求已达上游），必须严格限制每请求至多 1 次、仅限出字前、仅限已建连重置；不引入 PluginTransportError。

## S02 Codex /models ETag 与 WS codex.response.metadata 对齐

网关下发的生成/加工 Codex 清单 SHALL 使用弱 ETag（W/"..."），在有界 TTL 注册表中按分组记录上游 ETag 到下发 ETag 的映射，并在 WS codex.response.metadata 中将 x-models-etag 改写为对应下发值（无映射或本地纯生成清单时移除该头）。

最小前置：CodexModels handler、CodexModelsManifest（对应上游 OpenAIModelsResponse）、codexModelsManifestBodyETag 与两条 WS 下行写点均存在；本地无 openai_codex_models_pinned.go（NOBASE），无需引入固定账号框架，但需在 OAuth fetch 补齐 upstreamETag 记录。

边界约束：不引入未选的固定账号清单（openai_codex_models_pinned.go）或扩大缓存上限至 512；保持 10 分钟 TTL 与有界条目数以契合 1C1G 内存约束。

## S03 WS HTTP 桥接回放历史内存上限与 1013 保护

Responses WS HTTP 桥接回放历史与输出收集器 SHALL 受连接级与进程级有界内存预算控制；超出预算时释放已保留历史，并在后续需要续接历史的轮次以 WS 1013（TryAgainLater）优雅关闭且不惩罚账号健康。

最小前置：OpenAIWSIngressHooks、ProxyResponsesWebSocketFromClient、proxyOpenAIWSHTTPBridgeTurn、openAIWSToolCallReplayCollector 与 shouldReportOpenAIWSProxyAccountFailure 均在本地存在。

边界约束：关键 1C1G 适配点：来源硬编码进程级上限 512 MiB / 单连接 64 MiB，实施时须评估与现有 64MiB 请求体/40MiB SSE/8MiB staging 默认协调的 1C1G 进程预算（或可配置保守默认），不得未经量测直接宣称 1C1G 安全。

## S04 429/503 限流与号池冷却响应返回有上限 Retry-After

显式非 capacity-shed 上游 429 及全池持久化冷却导致的 429/503/529 响应 SHALL 下发向上取整并受 gateway.retry_after_max_seconds（默认 300 秒）封顶的整数 Retry-After；存在未冷却候选（受运行态配额/RPM 过滤）、404 model_not_found、capacity-shed 或通用 5xx 时 SHALL 省略该头。

最小前置：GatewayConfig、GatewayService/OpenAIGatewayService.DiagnoseModelAvailabilityForPlatform、GetModelRateLimitRemainingTimeWithContext、isOpenAIRequestScopedCapacityShed 与 4 条错误出口均存在；跳过本地不存在的 openai_images_balance_test.go。

边界约束：新增配置仅限 gateway.retry_after_max_seconds（零/负值回落 300），不改动既有错误码映射、固定用户配额语义或 64MiB/40MiB/8MiB/120s 资源默认。

## S05 Antigravity 会话中途 system 通知保留原位以提升前缀缓存命中

Antigravity Claude→Gemini 转换中首条 model 消息之前的 system 消息 SHALL 继续进入 systemInstruction；首条 model 消息之后的 system 通知 SHALL 包裹为 <system-reminder> 留在原会话位置的 user turn，且紧跟 functionCall 之后时延后至下一个 user turn 以维持 functionCall→functionResponse 相邻合同。

最小前置：antigravity/request_transformer.go 的 buildContents 与既有工具结果排序均存在，补丁 CLEAN，无额外前置。

边界约束：可见协议与计费构成变化：cache_read 占比提升；不得破坏 Gemini 工具调用相邻约束、thinking signature 或已有身份中性化逻辑。

## S06 OpenAI 手动重置额度优先消耗最早到期重置卡

OpenAI 手动重置额度 SHALL 先查询当前可用重置卡并在全部可用卡均有可解析 RFC3339 过期时间且数量完整时指定最早到期的 credit_id；查询失败、数量不全或时间不可解析时 SHALL 降级回原有无 credit_id 请求。

最小前置：管理端 ResetCredit 与 queryResetCreditDetails 均存在；实测本地 openai_quota_reset_credits.go 仅缺 24 行前置（解析内部字段 id/credit_id/creditId 到服务内部结构 AutoResetCandidates，不进入 API DTO 或账号 extra），无需引入上游自动重置系统。

边界约束：严禁借此引入自动额度重置后台任务或把上游卡 ID 暴露到 DTO/日志；保持 409 shadow 防护与既有缓存刷新语义。

## S07 内容审核后台 Worker 优雅退出 Stop()

ContentModerationService SHALL 提供幂等、可安全在 nil 或未启动 worker 实例上调用的 Stop() 方法，关闭后台 worker 与 cleanupWorker 并等待当前在途任务与运行时快照刷新完成，无 goroutine 泄漏。

最小前置：v0.2.26 S07 已在本地落地惰性异步队列（asyncQueueLazy / dequeueAsyncTask / asyncWake）；本簇直接在其上补齐 stopCh、stopOnce、workers WaitGroup 与 waitRuntimeRefresh。

边界约束：不引入 PR9191 的排除账户或 fastpath 改动，不改动最大队列 100000 合同或同步拦截语义，不触碰缺失的 image_safety/cyber_policy_allowlist 测试文件。

## S08 用户端 Keys/Usage 页面用量与错误列表竞态及不可用态修复

用户端 API Keys 列表与用量页在切换条件或重载时 SHALL 清空旧用量统计、在统计失败时展示不可用态（— / statsUnavailable）而非伪造 $0.0000，且错误请求列表 SHALL 忽略过期响应并在切 tab 或卸载后不回写加载态。

最小前置：KeysView.vue、UsageView.vue 与 en/zh dashboard.ts 均在本地存在。

边界约束：不修改后端用量接口、导出逻辑或管理端 UsageView；保持现有 AbortController 与列显隐持久化合同。

## S09 golang.org/x/image CVE 安全维护升级至 v0.45.0

后端依赖 SHALL 将 golang.org/x/image 升级至 v0.45.0 以修复已知 CVE，且保持 MVS 图中除该模块外零其它依赖变化及头像缩放等功能无回归。

最小前置：backend/go.mod 与 backend/go.sum 为 CLEAN 状态；无需修改 Go 1.27.4 或任何其它依赖。

边界约束：隔离临时 -modfile 仅证明评估期可行性，不等于升级完成；不得顺带升级其它 Go/前端依赖或改动 Go 1.27.4。

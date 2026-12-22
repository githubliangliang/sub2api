# v0.2.30–v0.2.31 完整候选决策（86 候选）

来源均为整 PR 第一父差异与直接提交，完整 SHA、shortstat 与 patch SHA256 见 [candidates.tsv](candidates.tsv)。全部 638 条文件态均经私有冻结 index 先反后正检查（A0/C300/X262/N76），见 [files.tsv](files.tsv)。

| 候选 | 版本 | 文件态 | 完整提交 | 决策 | 理由 |
|---|---|---|---|---|---|
| PR9385 | v0.2.30 | A0/C9/X3/N0 | `8ada83d2f1b5cfd98a772f27df0f9be885d2e474` | 第三档 | Anthropic 非流式客户端断连后台等待计费（默认 1800s 持续占并发槽与连接）；在 1C1G 个人小并发池风险高，商业中转场景强相关。若个人选用须默认 0 或短上限。 |
| PR8527 | v0.2.30 | A0/C1/X1/N0 | `1579f708e87983dfb33cd12550cf3cac48c45cb3` | 第二档 S03 | 官方 Anthropic API Key 测试强制发送 Claude Code 伪装头与提示；需适配本地 3 参 auth 与 1 参 ApplyHeaderOverrides。 |
| PR9435 | v0.2.30 | A0/C2/X0/N0 | `68498f506682ce7226972748bdda1d8d1545820d` | 第一档 F14 | Antigravity schema 合并 allOf 时 required 迭代顺序不确定；2/2 CLEAN。 |
| PR9429 | v0.2.30 | A0/C3/X1/N0 | `5c95bb61093f966548232e70c39c7d74102a083c` | 第四档（支付禁令） | 支付结果页 /payment/result 标签标题；个人自用范围明确排除全部支付功能（含修复），且本地路由无 PaymentResult。 |
| PR9442 | v0.2.30 | A0/C1/X0/N0 | `bc198430d9ab51c911517dc3f4172f7f488202ec` | 第一档 F17 | rate_limiter_integration_test.go（//go:build integration，非 PG-only）补显式 Redis 就绪等待；仅将已有 testcontainers-go v0.40.0 去 indirect，无版本变更。 |
| PR9469 | v0.2.30 | A0/C3/X1/N0 | `971dc486530c8e8a4e55340607e6b1657d8a85ed` | 第一档 F01 | 本地 codexCLIVersion=0.146.0 低于 Astra 最低版本 0.177.0，自动同步版本无下限；探针已复现，全部符号就绪。 |
| PR9419 | v0.2.30 | A0/C0/X1/N1 | `0bb5823143cc5a773aaccd79289806bac53aa8b5` | 第二档 S16 | Gemini /v1beta/models 发现选中带 model_mapping 的高优账号暴露未公开模型；手工适配本地 SelectAccountForAIStudioEndpoints。 |
| PR9420 | v0.2.30 | A0/C4/X3/N0 | `f99dd2e2aa5cddce73a589ec0850fe0861ad2e98` | 第二档 S16 | Antigravity Gemini 思考档位后缀（含 -xhigh/-minimal/-max）被误判模型不一致；后端 3 文件与 UsageTable.vue 联合适配。 |
| PR9439 | v0.2.30 | A0/C4/X0/N0 | `8337919ff1a2e80e61de85767f14a0c347268d59` | 第一档 F14 | 直连 Gemini/Antigravity 兼容请求未剥离 x-anthropic-billing-header 首行；4/4 CLEAN，claudeCodeBillingHeaderPrefix 已存在。 |
| PR9440 | v0.2.30 | A0/C2/X0/N1 | `d4584ad584a7cd89957428b0c069c521adee8bfb` | 第一档 F09 | OpenAI 兼容 /v1/messages 出字后读错/缺终态未发 SSE error，客户端误判正常完成；舍弃缺失的 composite 测试，服务代码 CLEAN。 |
| PR9466 | v0.2.30 | A0/C0/X2/N0 | `b191c49550f9a6bcf584cd90b4a9a06e58ed2219` | 第四档 | WS 原生压缩 NativeCompactionV2 用量标签与 cyberTurnBodies；本地无 NativeCompactionV2 列/字段及该机制，不适用。 |
| PR9406 | v0.2.30 | A0/C2/X1/N0 | `4c39220238a58a8c551a1b9296df0639e95aa7ca` | 第二档 S17 | 用量清理弹窗透传列表不支持的筛选项；需适配本地 UsageFilters.vue（无 compaction/billing_mode/mismatch 控件）。 |
| PR9432 | v0.2.30 | A0/C2/X1/N0 | `81d86dcfcf17c1bcee4bb9fa8ff9cae003aacd0f` | 第二档 S17 | 用量清理提交前展示生效范围预览并透传 modelOptions；与 PR9406 联动适配。 |
| PR9411 | v0.2.30 | A0/C2/X2/N0 | `7f23b98780a06d2c2cfa8cf24a0ab99ba49f0778` | 第一档 F10 | Chat Completions→Responses 丢失 refusal 与 content_filter 且 reasoning 回退误产出正文；已有 Refusal 字段，仅需微调变参签名。 |
| PR9437 | v0.2.30 | A0/C0/X2/N0 | `57fbe124452d900d164d8615d2990cbc8a7657fb` | 第二档 S16 | AI Studio API Key 亚秒级 429 重试提示误冷却至午夜；同时修正本地 retryDelay:"0s" 遮蔽问题与上限常量。 |
| PR9468 | v0.2.30 | A0/C2/X1/N0 | `7b71f1c3c1e5265487007e7fef1cf93c66410f24` | 第一档 F12 | 低余额阈值判定未基于 DB 8 位量化扣费，float64 误差导致临界漏发/误发；shopspring/decimal 与 QuantizeUsageBillingAmount 已存在。 |
| PR9472 | v0.2.30 | A0/C2/X0/N1 | `72b6666af0b0409ba71578c2b779f9620c605552` | 第四档 | 智谱 Coding Plan 1308/1310 额度重置 429；本地无 ratelimit_cn_providers.go 与原生智谱平台。 |
| PR9470 | v0.2.30 | A0/C1/X3/N0 | `99a919c379da9171d936d2bac061527727ead14c` | 第二档 S12 | Chat Completions 原始透传与 CC 回退流式缺 stream_data_interval_timeout，1C1G 下易挂死占槽；需扩展 scanCCStream 签名。 |
| PR9471 | v0.2.30 | A0/C1/X1/N0 | `4696d009e769250f3bc832125e0a2bfa77a9d6cb` | 第二档 S11 | OpenAI HTTP 200 流内失败未触发账号自定义 temp_unschedulable_rules；需与本地 passthrough/failover 副作用对齐。 |
| PR9465 | v0.2.30 | A0/C3/X2/N0 | `75f779612529cd0e22b856d5a92e6edfcfbe93c8` | 第二档 S04 | GPT-6.2/6.3 Codex OAuth 将 system 镜像进不缓存的顶层 instructions；探针已复现，需适配本地 gjson 路径并保留靠前 additional_tools/configuration_update。 |
| PR9475 | v0.2.30 | A0/C0/X0/N2 | `62f20f53552c896df311cb62b5cce60388f2a062` | 第四档 | Kimi 引擎过载短时 429 冷却；本地无 ratelimit_cn_providers.go 与原生 Kimi 平台。 |
| PR9476 | v0.2.30 | A0/C0/X4/N0 | `b580ae5201548714e4795f9e91e6afa3e6039c6b` | 第三档 | 组合分组 Key 导入 CC Switch 选择客户端；延续 v0.2.28 §5 对 CC Switch 导入增强的按需定级。 |
| PR9331 | v0.2.30 | A0/C1/X0/N1 | `95e3a27ed50aa099ec21487c8eb25c41e1f3e7ad` | 第四档 | 智谱团队版额度查询 org-/proj_ 前缀；本地无 cn_provider_quota_service.go。 |
| PR9474 | v0.2.30 | A0/C1/X1/N1 | `85ba65b01a93b89f17ae7f5d44bac5d1d162c16c` | 第四档 | 官方 Cline 账号同步 ClinePass 推荐模型；虽 upstream_models.go 存在，但 cline.go 与 PlatformCline 完全缺失。 |
| PR9139 | v0.2.30 | A0/C1/X0/N2 | `11f7e8d033b09975b775a01c890cc012ec581c10` | 第四档 | 非 OpenAI 账号跳过 openai_compact_model 回退；已核实本地 OpenAICompactModel 零生产消费者，且无 openai_compact_fallback.go 与 DeepSeek/Kimi 平台。 |
| PR9473 | v0.2.30 | A0/C3/X2/N0 | `3e3708377f131b084439f51fdeb435138b076a9d` | 第一档 F11 | 粘性会话 failover 最终回到原绑定账号时仍被 ForceCacheBilling 强制改计缓存；本地已保存 sessionBoundAccountID。 |
| PR9496 | v0.2.30 | A0/C16/X16/N3 | `80d11780167933b173dab182a9ec741ff7f44e9f` | 第三档 | 新增 /v1/files 内存 MP4 暂存与 OpenAI OAuth video_read 抽帧桥接（35 文件 ~1.3 万行）；属大型新能力，内存暂存对 1C1G 敏感，按需决定。 |
| PR9504 | v0.2.30 | A0/C3/X0/N0 | `70660d610493c1a3ab060277b9397a4a3b267c4e` | 第一档 F08 | Anthropic Vertex 服务账号 /v1/messages/count_tokens 误发 Google 令牌至 api.anthropic.com 导致 401 停号；改用 AccountTypeServiceAccount 判断，舍弃缺失的 composite_generic_pool 测试。 |
| PR9493 | v0.2.30 | A0/C2/X0/N0 | `1f3b19e8cd147d4451134d97c8625af095681865` | 第一档 F06 | Anthropic→Chat Completions 仅过滤 web_search*，服务端内置工具（code_execution/web_fetch/advisor/tool_search）漏成 function；探针已复现，2/2 CLEAN。 |
| PR9485 | v0.2.30 | A0/C0/X1/N1 | `344257608b4a1d1538615a75f145f6d07cf67006` | 第四档 | Claude Code 压缩尾部 system 5m 缓存 TTL；本地未移植 compaction 5m 缓存 TTL 基座（v0.2.24 第三档），不适用。 |
| PR9491 | v0.2.30 | A0/C2/X0/N0 | `3faa023cd08d70ed351ddc1afd94bd44033aef50` | 第一档 F16 | KeyUsageView 卸载后环形进度 rAF/setTimeout 动画未停止；2/2 CLEAN。 |
| PR9462 | v0.2.30 | A0/C2/X1/N0 | `9c7e40d94520ec4b668adbf487a18cfa81490987` | 第三档 | Anthropic API Key Chat Completions 按会话头派生 metadata.user_id；可选优化增强。 |
| PR9503 | v0.2.30 | A0/C1/X2/N0 | `bbcf01e84401e014bde985e4f0f38c5c588512d8` | 第二档 S07 | OpenAI WS 帧压缩改写 additional_tools/item_reference UUID 导致预热首轮 1011；本地代码位于 openai_oauth_web_search_history.go，需适配 WS 保留与 HTTP 桥接压缩。 |
| PR9448 | v0.2.30 | A0/C0/X1/N2 | `9035368a147e901d5e4140aa900a668cb43167fc` | 第四档 | 固定 OpenAI /v1/models 列表 OAuth 图片模型与上下文窗口；本地无 openai_models_list.go / FetchPinnedOpenAIModelsList / FetchOpenAIAccountModels，不适用。 |
| PR9371 | v0.2.30 | A0/C2/X1/N0 | `6142eb44da402e68911a89fdb56e2ca4b1a0fa23` | 第二档 S14 | Anthropic 分组 Codex 模型目录未对 Claude（含 Bedrock 跨区 ID）声明图片输入；舍弃本地缺失的 ImageInputModelsExtraKey 分支。 |
| PR9477 | v0.2.30 | A0/C2/X0/N0 | `9459026debd31a87025cfa352c7bc05753959c6c` | 第一档 F04 | 官方 OpenAI API Key 连通性测试仍发送 Codex instructions 与探针头；2/2 CLEAN，isOfficialOpenAIModelsBaseURL 已存在。 |
| PR9445 | v0.2.30 | A0/C1/X6/N0 | `962b949e699ef4f12981b1658a9a46d6be499ad6` | 第二档 S09 | Responses（含 WS 与 Chat 回退）分组策略后用量未反映 configuration_update / 序列化后实际推理强度；本地无 openAIRequestView 需手工适配。 |
| PR9430 | v0.2.30 | A0/C2/X0/N0 | `f31a7e9c5e1384a7ed84aea80b52899c756af90d` | 第一档 F16 | iOS 主屏幕 PWA 缺少 manifest.webmanifest 导致站内跳转跳出独立窗口；2/2 CLEAN。 |
| PR9516 | v0.2.30 | A0/C7/X10/N2 | `f8eebb07a09a23e2369623671d9fd8899193cb57` | 第三档 | video_read 管理 UI 与调度快照投影；已逐行核实 scheduler_cache 改动 100% 为 video_read 专属，无独立通用修复，含 PG jsonb SQL。 |
| PR9499 | v0.2.30 | A0/C1/X2/N0 | `65656dd7e58faffe9d01ff32128964f700f6ddac` | 第二档 S10 | OpenAI 旧调度路径在 WS 探测失败或快照变更时覆盖 HTTP 粘性会话绑定；需适配本地调度签名。 |
| bbdd6de93 | v0.2.30 | A0/C0/X1/N0 | `bbdd6de93857a7c3c1a678488f9a963ba4406896` | 第四档 | 上游 chore: release v0.2.30（VERSION 文件）；本 fork 保持独立 1.1.x 版本号。 |
| 4728c4f8a | v0.2.31 | A0/C1/X2/N1 | `4728c4f8a8165089ee07e8892a9fc6964cd1269b` | 第四档 | 上游赞助商 README/logo 更新；本 fork 保持独立 README。 |
| PR9529 | v0.2.31 | A0/C3/X16/N8 | `cf58a7d9ebffd9637e5f35bac571ed4c94bacb14` | 第三档 | OpenAI API Key video_read 中继与管理开关（27 文件）；依赖 PR9496/PR9516，按需新能力。 |
| PR9523 | v0.2.31 | A0/C1/X1/N2 | `772147f5283b57fa611abc807b2b4ffa72ffd0df` | 第二档 S13 | Grok Responses reasoning 缺 summary:[] 且重试去密文后残留空项；探针已复现，手工合入本地 openai_gateway_grok.go（上游拆为 model_input 文件）。 |
| e1f344e18 | v0.2.31 | A0/C1/X2/N1 | `e1f344e18251c1632bb4805570a6ace8e8dd9499` | 第四档 | 上游赞助商 README/logo 更新；本 fork 保持独立 README。 |
| PR9558 | v0.2.31 | A0/C13/X9/N2 | `08c10aecaa093b8f46091eaac6742971f48bffc7` | 第三档 | 网关热路径 JSON 区间改写性能优化（24 文件，9 冲突/2 NOBASE，改动 18 个核心请求改写文件）；无正确性缺陷，回归面大，按需基准后再评。 |
| PR9553 | v0.2.31 | A0/C2/X1/N0 | `23fb8c7739c689305f04aa05e0a9570fd50d984f` | 第二档 S14 | 共享 *Account 上 GetModelMapping/GetHeaderOverrides 懒加载无锁写存在真实数据竞态；本地无 PrepareSharedSnapshot，取分片锁快照方案。 |
| PR9541 | v0.2.31 | A0/C1/X1/N0 | `36bc1f4a5aca8af466dca36f268906d52147bfbb` | 第二档 S08 | 仅传显式会话头的 OpenAI OAuth /v1/responses 缺衍生 prompt_cache_key；需适配本地 stageCodexFingerprintIDs。 |
| PR9336 | v0.2.31 | A0/C2/X0/N0 | `8abef0630ca13d014522ac0601439b4936b2a9d1` | 第一档 F07 | Responses→Anthropic 将对话中途 system/developer 提升至顶层 system 破坏提示词缓存；探针已复现，2/2 CLEAN。 |
| PR9513 | v0.2.31 | A0/C6/X0/N0 | `f614a88ee927dfbc27d800f03d63364bba79747c` | 第一档 F16 | 渠道/透传规则/TLS 配置编辑时无法清空 description；6/6 CLEAN。 |
| PR9556 | v0.2.31 | A0/C3/X1/N0 | `9326e924b85d5dbc3625aac15e3e58f2faaad73c` | 第一档 F16 | 旧设置页误提交未修改安全开关且后端省略 totp_enabled 时审计误记 false；3/4 CLEAN，仅 SettingsView.vue 行位微调。 |
| PR9555 | v0.2.31 | A0/C4/X2/N0 | `78de140e8ede224a508d0987fdce831657e255f9` | 第三档 | OpenAI WS 大请求减重复解析性能优化；纯性能优化无正确性缺陷，按需 1C1G 实测后再评。 |
| PR9522 | v0.2.31 | A0/C1/X1/N0 | `0010c05b0081e3c5b4073d7bf872c21d4b5aff9f` | 第二档 S02 | Anthropic 透传流式立即提交响应头，HTTP 200 带内 SSE 错误无法触发错误策略/首字前切号；需在 gateway_anthropic_passthrough.go 手工适配状态机。 |
| PR9537 | v0.2.31 | A0/C3/X7/N0 | `ef8fbb9829bf09742035c5508d7da6c43ad26ba9` | 第二档 S10 | 网关转发失败未回滚试探性粘性会话绑定；需手工对接本地 CompleteStickySession/BindAdmittedStickySession。 |
| PR9554 | v0.2.31 | A0/C6/X0/N0 | `06f16516da6ffed69f9907b4c3470e753bf28579` | 第一档 F15 | 异步生图终态非幂等且上传存在竞态；6/6 CLEAN，Redis Lua CAS 无 PG 依赖。 |
| PR9547 | v0.2.31 | A0/C4/X4/N0 | `0edd83f325f3fc9dec27322c0d3c79be7bf12470` | 第三档 | 新增 image_task_result_ttl_seconds 配置项（默认 24h 与现状一致，需重生成 wire_gen.go）；可选配置增强。 |
| PR9557 | v0.2.31 | A0/C8/X7/N0 | `fa05a348199099da9d6485486b9e5c7b9be693f0` | 第二档 S15 | OpenAI 额度刷新遇已吊销 OAuth 令牌未标错停调、前端 401 误触发管理员刷新、状态徽标被冷却遮挡；后端必须改写为本 fork SQLite json()/IS 语法，舍弃 adminaccess.RestrictedFromContext。 |
| PR9543 | v0.2.31 | A0/C3/X6/N0 | `5f11c15b55bcfbb8aac3a3d10de2d929dde37313` | 第三档 | Web 搜索模拟新增 SearchApi 提供商；可选新提供商，补丁假设本地存在未移植的 exa。 |
| PR9539 | v0.2.31 | A0/C1/X2/N0 | `27119a9dbf9f4e4599e3908fba59a938aa7ad092` | 第四档 | 百炼承载 DeepSeek 温度钳制；本地无 PlatformDeepseek 与百炼 DeepSeek 管线（仅保留官方 api.deepseek.com 判断）。 |
| PR9562 | v0.2.31 | A0/C18/X35/N5 | `c28cd949da0cdc5dea81ae3a0d3d8b71fbd2239d` | 第三档（主能力）+ 第一档 F13（1 行 SQLite 缺陷切片） | 58 文件新增 OpenAI 安全审计与 Claude/Bedrock Safeguard 同口径治理（含 PG SQL），主能力属第三档按需；仅单独切片本地 content_moderation_repo.go:264 error 过滤误纳已有 cyber_policy 的 1 行缺陷入 F13（探针已复现）。 |
| PR9561 | v0.2.31 | A0/C5/X3/N1 | `fd2cd2e02eb9d99059b4f32a175a044f060eb21f` | 第三档 | /v1/models 遵守渠道定价限制与分组白名单；本地缺 openai_models_list.go、Group.ModelAllowlist 及 CompositeAccountClaimStrength，仅启用 Channel.RestrictModels 时有价值。 |
| PR9564 | v0.2.31 | A0/C0/X2/N6 | `c38d4846e9db42570fe12ae959cb71f7f081b13f` | 第三档 | video_read 动态能力预检与混合号池切号；依赖 PR9496/PR9529，按需新能力。 |
| PR9575 | v0.2.31 | A0/C4/X11/N13 | `3b2c6b041da8a925236338d472e05a9817d6b8fe` | 第四档 | System One 协议与 TypeSafe Jev / Ollama Cloud Clef；本地仅含 OllamaCloudUsageService，无 PlatformTypeSafe/PlatformOllamaCloud/pkg/typesafe。 |
| PR9589 | v0.2.31 | A0/C41/X12/N0 | `dfbcf17e2a8eeb78e6b62852985aa712e0369c43` | 第三档 | 进程级零依赖蓝绿热升级与无损重载（53 文件 ~7 千行，Unix 默认改 Supervisor+Worker 双进程破坏性变更）；需独立评估 1C1G 内存与 systemd 兼容，按需决定。 |
| PR9384 | v0.2.31 | A0/C5/X13/N2 | `5d61dc724abbe36ea05603d4820d3e1b47e4ee6e` | 第二档 S11 | 破坏性变更：OpenAI 非流式/流式确定性客户端错误由 502 改为 400 invalid_request_error 且不计账号错误率；涉及 12 生产文件与多处签名适配。 |
| PR9590 | v0.2.31 | A0/C39/X17/N7 | `d314cff46c62bc225be35eee9098398d0a8bbde5` | 第三档 | Gemini Nano Banana 3、/v1beta/interactions API 与 8K 图片定价（63 文件，需改 Ent schema/group.go 与新增 SQLite 迁移）；按需新能力。 |
| PR9593 | v0.2.31 | A0/C0/X0/N3 | `3c84ec85b3f51fc109c6b57ca15e88664ec5dc91` | 第四档 | 3 份测试时钟夹具（sysutil/memory_test.go、model_protocol_catalog_test.go、ratelimit_service_ollama_429_test.go）；3 文件及对应代码均本地缺失 NOBASE。 |
| PR9598 | v0.2.31 | A0/C1/X1/N0 | `5df123928d2a398f9441c32459ffded6c66bc5c9` | 第二档 S17 | 简易模式侧边栏渠道可见性修复；手工适配 AppSidebar.vue，仅开放本地已有 /available-channels 与 /admin/channels/monitor，绝不引入本地不存在的 /monitor 死链，保留 /dashboard 与 /admin/menu。 |
| PR9596 | v0.2.31 | A0/C1/X1/N1 | `59d80567622e278c61f8ca6e9fbfd31a67630d2f` | 第二档 S03 | Claude 账号连通性测试绕过 BetaPolicy；堆叠于 PR8527 之上，本地 evaluateBetaPolicy 已就绪。 |
| PR9595 | v0.2.31 | A0/C1/X1/N0 | `cb2929e6b6284eed6a50114d320b5133aba95178` | 第二档 S17 | VersionBadge 重启轮询改用网关基址、校验 JSON status===ok 并在卸载取消定时器；不依赖 PR9589 的 boot_id。 |
| PR9594 | v0.2.31 | A0/C1/X6/N0 | `6c2da7df95cdc13313a56631e029bb40c20c04d9` | 第二档 S16 | Gemini/Antigravity 流式部分累计帧覆写 usage 且漏认 snake_case usage_metadata、兼容生图缺提示；适配本地无 ImageEndpoint 字段的 ForwardResult。 |
| PR9597 | v0.2.31 | A0/C4/X1/N0 | `675aeaaa41fbb0872e18e83c61e1a3e4df319630` | 第二档 S17 | 破坏性计费修正：启用独立生图倍率的分组按 token 计费生图时仅图片 token 应用生图倍率；手工适配本地 gateway_usage_billing.go 与 openai_gateway_usage.go。 |
| PR9581 | v0.2.31 | A0/C2/X0/N0 | `c9b68e7e58c13e7073aba2485cccaedf867b9eab` | 第一档 F13 | WebSearch 客户端缓存淘汰未调用 CloseIdleConnections()，1C1G 易泄漏空闲连接；2/2 CLEAN。 |
| PR9580 | v0.2.31 | A0/C1/X1/N0 | `81c00bd608c4f8480acdf3f1a8525346677dfde3` | 第一档 F03 | openai_gateway_count_tokens.go 两处无界 io.ReadAll(resp.Body)，1C1G 有 OOM 风险；ReadUpstreamResponseBody 等前置均在。 |
| PR9583 | v0.2.31 | A0/C4/X0/N0 | `bc4b0432e80600d75b7309d1ab0767d9c23487eb` | 第一档 F14 | Gemini/Antigravity OAuth 重试 time.Sleep 忽略 ctx 取消；4/4 CLEAN。 |
| PR9586 | v0.2.31 | A0/C3/X3/N0 | `d1d42f694971433e414d4a8110ec2675ff353cbb` | 第一档 F14 | Antigravity 未识别 g1-plus-tier（Google AI Plus）为付费套餐；paidPlanFromTierID 仅行位差异。 |
| PR9601 | v0.2.31 | A0/C2/X0/N0 | `1f6631350247fc6deee940a4a0caa4744047ac49` | 第一档 F02 | Responses SSE 空 data:/keepalive 帧被送入 JSON 解码；2/2 CLEAN，探针已复现。 |
| PR9574 | v0.2.31 | A0/C2/X1/N2 | `a4aac3680b2b19453ab8f65b0aa4b71a798cb0e4` | 第一档 F06（切片） | Anthropic→Responses 同样漏过服务端内置工具与失效 tool_choice；探针已复现。舍弃本地不存在的 anthropic_tool_search.go hunks。 |
| PR9602 | v0.2.31 | A0/C5/X0/N0 | `495e15a92efdb905316d9d11a077f86de7d8177d` | 第一档 F15 | 订阅进度未基于归一化过期窗口快照计算且存在 N+1 查询；5/5 CLEAN，需核对 TS 类型调用方。 |
| PR9600 | v0.2.31 | A0/C1/X1/N0 | `fe92dca551fb9ef965c1f7a3ad0fcd633daf7468` | 第一档 F05 | Grok 异步视频 ReleaseGrokVideoBilling 复用已过期 ctx 且走普通提交队列，超时/满队会漏记账或锁死计费认领；本地无 Seedance，测试适配 Grok 视频。 |
| PR9322 | v0.2.31 | A0/C0/X2/N0 | `71f4fbb2705baabc37bf2c490225cd7f9b4af7c9` | 第二档 S17 | 破坏性兜底价修正：v0.2.28 F12 已存在 glm-5.4 映射，当前 billing_service.go 误落入 glm-5 低价；补齐 glm-5.4/glm-5.3-flashx 兜底价及匹配顺序。 |
| PR9572 | v0.2.31 | A0/C0/X3/N1 | `513d7422ef2cbbadcdd3ab1ec5e19aa20f3b8c04` | 第二档 S06 | Codex OAuth 与 400 重试未剥离 prompt_cache_breakpoint；本地独立实现剥离逻辑，不绑入整份 PR9558。 |
| PR9573 | v0.2.31 | A0/C3/X6/N0 | `e5222ce3e08c702106df53a6a601194707bebb05` | 第二档 S01 | Claude OAuth 仍持久化并透传 claude-desktop-3p 标识，存在账号风控风险；需手工适配本地 DefaultHeaders/3 参 billing UA/sjson（无 jsonSpanEdit）。 |
| PR9604 | v0.2.31 | A0/C2/X3/N1 | `7e96c10f05b08937c185bf42d1a627619c33bb77` | 第二档 S05 | Codex OAuth 预剥离 max_output_tokens 且 Chat/Messages 缺 400 剥离重试；探针已复现，NOBASE 文件仅为 1 行注释可安全舍弃。 |
| PR9605 | v0.2.31 | A0/C1/X3/N3 | `25aca54d6df42607d17ae60f62d10361fa243b00` | 第四档 | 分离额度查询与自动重置卡兑换；本地未移植 #7924 自动重置卡体系，QueryQuota 原本即只读，不适用。 |
| eb78a3370 | v0.2.31 | A0/C0/X1/N0 | `eb78a3370021d777dba47b3c5774e8165c49eea3` | 第四档 | 上游 chore: release v0.2.31（VERSION 文件）；本 fork 保持独立 1.1.x 版本号。 |

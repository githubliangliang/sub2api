# Tasks（实施记录，32/32 完成）

## 1. 冻结真实实施起点

- [x] 1.1 核对真实 HEAD/工作区、来源与旧任务/历史保护，保存实施初始哈希；不回写 source-baseline。

## 2. S01 OpenAI 上游出字前 HTTP/2 连接重置同账号重试一次

- [x] 2.1 在实际实施基线重放目标与正常对照，确认本地消费者及当前行为。
- [x] 2.2 实现本簇行为并守住 source-feature-map 边界：OpenAI 上游已建连后的连接重置/EOF/GOAWAY 若发生在向客户端输出任何有效语义字节之前（纯心跳注释不计入）且请求体可重放、客户端未断开，SHALL 在同一账号上至多自动重试一次且不计入 failover/账号故障。
- [x] 2.3 完成场景验收并保存真实失败/通过证据：建连后重置/流首字节前重置单次重试成功、二次重置终止并走既有 failover、纯心跳后允许重试、已输出语义字节或已提交响应头禁止重试、dial/DNS/proxy/timeout/client-cancel 严禁重试、无 GetBody 禁止重试、真实本地 TCP/HTTP2 重置与 -race 验证。

## 3. S02 Codex /models ETag 与 WS codex.response.metadata 对齐

- [x] 3.1 在实际实施基线重放目标与正常对照，确认本地消费者及当前行为。
- [x] 3.2 实现本簇行为并守住 source-feature-map 边界：网关下发的生成/加工 Codex 清单 SHALL 使用弱 ETag（W/"..."），在有界 TTL 注册表中按分组记录上游 ETag 到下发 ETag 的映射，并在 WS codex.response.metadata 中将 x-models-etag 改写为对应下发值（无映射或本地纯生成清单时移除该头）。
- [x] 3.3 完成场景验收并保存真实失败/通过证据：强/弱/引号归一化、OAuth 与 API Key 清单、分组改写后 WS 改写命中、本地配置清单清空旧映射、未知/过期映射删除头、容量上限淘汰、反代压缩兼容、两条 WS 通道真实联调与并发 -race。

## 4. S03 WS HTTP 桥接回放历史内存上限与 1013 保护

- [x] 4.1 在实际实施基线重放目标与正常对照，确认本地消费者及当前行为。
- [x] 4.2 实现本簇行为并守住 source-feature-map 边界：Responses WS HTTP 桥接回放历史与输出收集器 SHALL 受连接级与进程级有界内存预算控制；超出预算时释放已保留历史，并在后续需要续接历史的轮次以 WS 1013（TryAgainLater）优雅关闭且不惩罚账号健康。
- [x] 4.3 完成场景验收并保存真实失败/通过证据：正常多轮续接与工具调用去重、独立新输入重置预算、单轮超限不入历史但仍可当轮换号、后续续接返回 1013、连接关闭归零进程计数、独立字节拷贝不滞留大帧、并发多连接 -race 与 1C1G 实际内存夹具量测。

## 5. S04 429/503 限流与号池冷却响应返回有上限 Retry-After

- [x] 5.1 在实际实施基线重放目标与正常对照，确认本地消费者及当前行为。
- [x] 5.2 实现本簇行为并守住 source-feature-map 边界：显式非 capacity-shed 上游 429 及全池持久化冷却导致的 429/503/529 响应 SHALL 下发向上取整并受 gateway.retry_after_max_seconds（默认 300 秒）封顶的整数 Retry-After；存在未冷却候选（受运行态配额/RPM 过滤）、404 model_not_found、capacity-shed 或通用 5xx 时 SHALL 省略该头。
- [x] 5.3 完成场景验收并保存真实失败/通过证据：Retry-After/Retry-After-Ms 头与 JSON body 解析、HTTP-date、封顶与最小 1s、capacity_shed 与 5xx 抑制、多号最早恢复与存在未冷却候选省略、404 绝不带头、OpenAI/Anthropic/Chat/Responses 全入口真实 HTTP 测试。

## 6. S05 Antigravity 会话中途 system 通知保留原位以提升前缀缓存命中

- [x] 6.1 在实际实施基线重放目标与正常对照，确认本地消费者及当前行为。
- [x] 6.2 实现本簇行为并守住 source-feature-map 边界：Antigravity Claude→Gemini 转换中首条 model 消息之前的 system 消息 SHALL 继续进入 systemInstruction；首条 model 消息之后的 system 通知 SHALL 包裹为 <system-reminder> 留在原会话位置的 user turn，且紧跟 functionCall 之后时延后至下一个 user turn 以维持 functionCall→functionResponse 相邻合同。
- [x] 6.3 完成场景验收并保存真实失败/通过证据：首轮/多轮 system 字符串与带 cache_control 文本块规范化一致、工具调用后 system 通知不插队到 functionCall 与 functionResponse 之间、连续 model 间与尾部悬空通知正确落盘、与 v0.2.26 F07 并行工具媒体排序及思考签名兼容、SQLite cache_read 计费回归。

## 7. S06 OpenAI 手动重置额度优先消耗最早到期重置卡

- [x] 7.1 在实际实施基线重放目标与正常对照，确认本地消费者及当前行为。
- [x] 7.2 实现本簇行为并守住 source-feature-map 边界：OpenAI 手动重置额度 SHALL 先查询当前可用重置卡并在全部可用卡均有可解析 RFC3339 过期时间且数量完整时指定最早到期的 credit_id；查询失败、数量不全或时间不可解析时 SHALL 降级回原有无 credit_id 请求。
- [x] 7.3 完成场景验收并保存真实失败/通过证据：多张卡选最早到期、过滤非 codex_rate_limits 或非 available 卡、available_count 大于候选数/缺少 expires_at/非法时间/查询失败均安全降级无 credit_id、shadow 账号仍 409 拒绝、卡 ID 绝不泄露到管理端 API DTO/extra/日志、本地 HTTP 联调。

## 8. S07 内容审核后台 Worker 优雅退出 Stop()

- [x] 8.1 在实际实施基线重放目标与正常对照，确认本地消费者及当前行为。
- [x] 8.2 实现本簇行为并守住 source-feature-map 边界：ContentModerationService SHALL 提供幂等、可安全在 nil 或未启动 worker 实例上调用的 Stop() 方法，关闭后台 worker 与 cleanupWorker 并等待当前在途任务与运行时快照刷新完成，无 goroutine 泄漏。
- [x] 8.3 完成场景验收并保存真实失败/通过证据：并发多次调用 Stop()、nil/无 repo 实例调用、正在处理任务时完成当前任务后退出、空闲等待 dequeue/cleanup 及时退出、在途 runtime refresh 同步等待、与 v0.2.26 S07 惰性队列内存预算和 -race 全量回归。

## 9. S08 用户端 Keys/Usage 页面用量与错误列表竞态及不可用态修复

- [x] 9.1 在实际实施基线重放目标与正常对照，确认本地消费者及当前行为。
- [x] 9.2 实现本簇行为并守住 source-feature-map 边界：用户端 API Keys 列表与用量页在切换条件或重载时 SHALL 清空旧用量统计、在统计失败时展示不可用态（— / statsUnavailable）而非伪造 $0.0000，且错误请求列表 SHALL 忽略过期响应并在切 tab 或卸载后不回写加载态。
- [x] 9.3 完成场景验收并保存真实失败/通过证据：KeysView 加载中/成功含 $0.0000/失败显示 —/刷新恢复与再次失败、UsageView 切换 key 清空汇总/失败占位/刷新恢复、loadErrors 乱序 resolve/reject/切 tab/卸载竞态、Vitest 与桌面/移动 Chrome 验证。

## 10. S09 golang.org/x/image CVE 安全维护升级至 v0.45.0

- [x] 10.1 在实际实施基线重放目标与正常对照，确认本地消费者及当前行为。
- [x] 10.2 实现本簇行为并守住 source-feature-map 边界：后端依赖 SHALL 将 golang.org/x/image 升级至 v0.45.0 以修复已知 CVE，且保持 MVS 图中除该模块外零其它依赖变化及头像缩放等功能无回归。
- [x] 10.3 完成场景验收并保存真实失败/通过证据：实施后核对 go list -m all 仅 golang.org/x/image 变化、go mod verify 通过、user_service 头像缩放/格式边界测试、golang.org/x/image/draw 包测试、全量 55 包 unit/embed build/golangci-lint 通过。

## 11. 组合验收与记录

- [x] 11.1 完成 backend unit/build/lint、相关 `-race`、实际 HTTP/SSE/WS、SQLite/miniredis 及固定 quota/dedup/独立成本组合控制。
- [x] 11.2 按前端实际影响完成 unit/typecheck/lint:check/build 及桌面/移动浏览器；若无前端改动则记录明确 N/A 依据。
- [x] 11.3 核对 VERSION/依赖/schema/Ent/Wire/资源默认及旧 21 变更 579 任务/冻结历史保护。
- [x] 11.4 完成严格 OpenSpec、verification 中的真实实施 SHA/命令/计数/失败边界与最终文件哈希，仅在工作实际完成后勾选。

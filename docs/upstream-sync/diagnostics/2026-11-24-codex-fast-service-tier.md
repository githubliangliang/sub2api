# Codex Fast 请求与用量 service_tier 排查（2026-11-24）

## 结论

AWS 实例上的现场流量表明，Codex 的 `service_tier=priority` 已到达 Sub2API，Sub2API 也以 `priority` 转发给 CLIProxyAPI。CLIProxyAPI 的 `response.completed` 返回 `service_tier=default`，Sub2API 对 API Key 账号按现有降档规则记录、计价。

因此，用量 API 的 `service_tier=default` 不能用来判定客户端没有开启 Fast。本次确认了 Sub2API 到 CLIProxyAPI 的请求参数和返回参数；没有观测 CLIProxyAPI 到 OpenAI 的 TLS 请求内容，也没有证明 OpenAI 实际授予优先处理。

## 原始记录与部署

- 用户提供的记录 `id=44422` 与远端 SQLite 完全匹配：`account_id=3`、`group_id=4`、`model=upstream_model=gpt-6-astra`、`service_tier=default`、流式 HTTP，创建于 `2026-11-24T17:16:48.091552957+08:00`。
- 运行版本为 Sub2API `1.1.27`，commit `39ca66d51`。不是旧版本缺少 Fast 实现。
- 账号 3 的平台为 `openai`，类型为 `apikey`，上游为本机 `127.0.0.1:18317` 的 CLIProxyAPI。
- CLIProxyAPI 报告版本 `8.0.3`、commit `acdace93`；该实例读取到的认证 JSON 声明 `type=codex`、`disabled=false`。
- 分组 4 的 `force_openai_fast=false`、`free_openai_fast=false`；设置表没有 OpenAI Fast 策略记录。
- CLIProxyAPI 配置中没有发现 `service_tier` 改写配置；请求日志和 debug 均关闭。Sub2API 日志等级为 warn，因此现有 info 级档位差异日志不能提供这次请求的历史证据。

原记录的请求体未保存在用量表中。本次以下观测来自同一实例上的新请求，不能把现场请求体冒充为记录 44422 当时的请求体。

## 现场边界观测

通过仅监听 loopback 的临时只读观测器，解析 HTTP 请求和 SSE 帧，只输出路径、模型、档位与事件类型。没有保存完整请求、回答或认证头。

同一条 `gpt-6-astra` 流式请求观测到：

| 边界 | 路径或事件 | service_tier |
| --- | --- | --- |
| 客户端 → Sub2API `8080` | `/v1/responses` | `priority` |
| Sub2API → CLIProxyAPI `18317` | `/v1/responses` | `priority` |
| CLIProxyAPI → Sub2API | `response.created` | `auto` |
| CLIProxyAPI → Sub2API | `response.in_progress` | `auto` |
| CLIProxyAPI → Sub2API | `response.completed` | `default` |
| Sub2API → 客户端 | `response.completed` | `default` |

观测中还出现下一条 `gpt-6-astra` 请求在两个入站端口均携带 `priority`，以及未携带档位的 `gpt-6.1-sol` 对照请求。后者没有被自动改成 Fast。

## 本仓库行为

- `backend/internal/handler/admin/usage_handler.go` 的 `List` 只查询记录并通过 DTO 输出。日期、时区、排序和 `exact_total` 不改写档位。
- `backend/internal/handler/dto/types.go` 与 `backend/internal/service/usage_log.go` 将 `ServiceTier` 定义为计费档位。
- `backend/internal/service/openai_gateway_forward.go` 在最终出站请求提取请求档位，再使用响应观测值调用 `resolvedOpenAIServiceTier`。
- `backend/internal/service/service_tier_billing.go` 的 `ResolveBillingServiceTier` 对 `priority → default` 使用较低的 `default` 档位。
- 同文件 `ResolveOpenAIServiceTierBilling` 已为本仓库原生 OpenAI OAuth / Setup Token 账号处理 Codex `default` 回报的例外；账号 3 是 API Key 代理账号，所以走通用降档规则。
- `backend/internal/service/openai_gateway_usage.go` 将最终 `result.ServiceTier` 用于费用计算及用量写入；仓库查询和 DTO 保留该值。

本次证据定位了字段含义和代理边界，未证明应将所有 API Key 代理的 `default` 自动提升为 `priority`。若后续需要让用量 API 直接展示客户端 Fast 请求，应独立保存请求档位，并明确代理上游档位的可信语义，避免把展示调整同时变成计价变更。

## 验证与操作范围

以下已有测试通过，共 47 项、2 个包：

```sh
go test -tags=unit ./internal/service ./internal/handler/dto \
  -run 'Test(FastBillingAccountAuthority|FastGroupPolicyHTTPAndWS|FastTiersReachUpstreamAcrossHTTPProtocols|ResolveBillingServiceTier|ExtractOpenAIResponseServiceTier|UsageLogFromService_IncludesServiceTier)' \
  -count=1
```

覆盖 Fast 别名/分组策略、多 HTTP 协议转发、OAuth 与 API Key 的不同结算规则、响应档位提取以及用量 DTO 映射。它们不证明供应商实际加速。

本次仅新增排查记录；现场操作为只读数据库查询、进程/配置检查和临时流量观测，没有修改生产数据、配置、计价或二进制，没有重启服务。

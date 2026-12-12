# v0.2.29 第 2 档实施验收

**已完成 18/18。** 起点 `e9c3fd9e8f615c4cf3859eaef9378524619fb839` / VERSION1.1.31。实现随本次用户授权的本地提交保存，未推送或发布。[组合验收](../../../docs/upstream-sync/implementation-0.2.29/README.md) / [适配说明](../../../docs/upstream-sync/implementation-0.2.29/adaptation-notes.md)。

| 项目 | 结果 | 证据 |
|---|---|---|
| 产品实现 | F01 / S01–S03 已接入，Astra 为 P0 | [最终文件 SHA256](../../../docs/upstream-sync/implementation-0.2.29/implementation-files.sha256) |
| Go 全量 unit | 55包，11128顶层 /23444含子例，16既有跳过 | [原始JSON](../../../docs/upstream-sync/implementation-0.2.29/unit-accepted.jsonl.gz) |
| Go 全量 integration | 49包，6349顶层 /12959含子例，13顶层既有跳过 | [串行复验](../../../docs/upstream-sync/implementation-0.2.29/integration-serial.jsonl.gz) |
| race | 9包655/1564通过；最终4包25/129与逐轮TTL复验通过 | [汇总](../../../docs/upstream-sync/implementation-0.2.29/backend-summary.json) |
| 真实HTTP/SSE/WS/SQLite | Astra协议、TTL、503/SSE冷却后选号、持久化重载、去重、独立成本、固定窗口通过 | [网络](../../../docs/upstream-sync/implementation-0.2.29/network-pricing-final.jsonl.gz)、[SQLite](../../../docs/upstream-sync/implementation-0.2.29/sqlite-initial.jsonl.gz) |
| 单核与原失败探针 | 18/83单核运行，8/8原评审探针通过 | [单核](../../../docs/upstream-sync/implementation-0.2.29/single-p-accepted.jsonl.gz)、[探针](../../../docs/upstream-sync/implementation-0.2.29/intake-probes-final.jsonl.gz) |
| 生成/lint/embed | Ent/Wire无差异，lint0，Go1.27.5 CGO_ENABLED=0 embed通过 | [生成](../../../docs/upstream-sync/implementation-0.2.29/generation.json)、[lint](../../../docs/upstream-sync/implementation-0.2.29/post-review-lint.log)、[构建](../../../docs/upstream-sync/implementation-0.2.29/build-info.json) |
| 前端/浏览器 | 2367通过/2既有跳过，typecheck/lint/build与桌面/手机Chrome通过 | [浏览器](../../../docs/upstream-sync/implementation-0.2.29/browser.json) |
| 保护范围 | 63份实现文件，25旧变更681任务与冻结来源保持，SQLite230/auth21/VERSION1.1.31 | [保护核验](../../../docs/upstream-sync/implementation-0.2.29/protection-checks.json) |

source-baseline.md 保持评审冻结SHA。完整套件通过后仅删除一个新引入但无调用方的包装函数，最终相关race/lint/embed复验单列。初始移植/夹具编译、旧max断言、Redis生命周期和单核工作目录失败均保留，详见组合实施记录。Go内存1GiB为运行时软限制，不代表生产容量。无真实付费上游请求、自动用卡、中转计费新开关、支付、归档或业务实例操作。

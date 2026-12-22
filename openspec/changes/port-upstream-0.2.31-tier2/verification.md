# v0.2.30–v0.2.31 第 2 档实施验收

**已完成 37/37。** 起点 `83ff62dff251ee1938bf4cf1ee43a1470cbe4fbf` / VERSION `1.1.32`。改动暂存工作区，尚未提交/推送/发布。[组合验收](../../../docs/upstream-sync/implementation-0.2.31/README.md)。

| 项目 | 结果 | 证据 |
|---|---|---|
| 产品实现 | F01–F17 与 S01–S17 全部接入，5 隔离 worktree 零冲突合并（202 文件） | [最终文件 SHA256](../../../docs/upstream-sync/implementation-0.2.31/implementation-files.sha256) |
| Go 全量 unit | 55 包，11,269 顶层 / 24,027 含子例通过，0 失败（16 既有跳过） | [原始 JSONL](../../../docs/upstream-sync/implementation-0.2.31/unit-full.jsonl.gz) |
| Go 串行 integration | 49 包，6,412 顶层 / 13,266 含子例通过，0 失败（14 顶层既有跳过） | [串行日志](../../../docs/upstream-sync/implementation-0.2.31/integration-serial.jsonl.gz) |
| 定向 `-race` | 7 包，218 顶层 / 640 含子例通过，0 竞态（含真实 SQLite CAS、账号缓存并发） | [竞态日志](../../../docs/upstream-sync/implementation-0.2.31/race-combined.jsonl.gz) |
| 真实本地 HTTP/SSE/WS/SQLite/miniredis | Codex/Claude/Grok/Gemini 协议、SQLite 吊销 CAS、去重/固定配额/独立倍率与粘性回滚全部通过 | [组合验收说明](../../../docs/upstream-sync/implementation-0.2.31/README.md) |
| `golangci-lint` 与 `CGO_ENABLED=0 -tags embed` | lint 0 issues，`go mod verify` 通过，embed 单二进制构建通过（`Sub2API 1.1.32`） | [lint](../../../docs/upstream-sync/implementation-0.2.31/lint-initial.log)、[构建](../../../docs/upstream-sync/implementation-0.2.31/embed-version.log) |
| 前端全量 vitest / typecheck / lint / build | 309 文件 2,416 通过 / 2 既有跳过，critical 184/2，typecheck/lint/build（含 `manifest.webmanifest`）全通过 | [前端测试](../../../docs/upstream-sync/implementation-0.2.31/frontend-full.log)、[构建](../../../docs/upstream-sync/implementation-0.2.31/frontend-build.log) |
| 桌面与移动端真实浏览器 | Chrome 1440×900 与 390×700 实测 `dist`：manifest 200、简易侧边栏无死链、无水平溢出、0 异常 | [浏览器结果](../../../docs/upstream-sync/implementation-0.2.31/browser.json) |
| 保护范围与冻结基线核验 | 128/128 `evidence-0.2.31` 冻结文件与 `source-baseline.md`、VERSION/schema/Ent/Wire/锁文件均 0 变动 | [保护核验](../../../docs/upstream-sync/implementation-0.2.31/protection-checks.json) |

# v0.2.27 评估证据（2026-12-02）

主结论及唯一 patch sites 在[PORTING-0.2.27.md](../PORTING-0.2.27.md)。本目录分开保存当前基线、期望失败、正常对照、依赖隔离可行性及未来实施验收；**没有产品移植**。两份新 OpenSpec 为第一档 12 簇 41 项、第二档 9 簇 32 项，全部未勾选，实施 verification 为空。

## 来源与实际基线

| 证据 | 内容与边界 |
|---|---|
| [initial-facts.json](initial-facts.json) / [初始全文件哈希 gzip](protected-initial-hashes.json.gz) | HEAD `2957b1d67`、VERSION `1.1.29`、Go `1.27.4`、SQLite `230`、auth `21`；干净工作区 `10028` tracked、0 未跟踪。 |
| [latest-release.json](latest-release.json) / [HTTP 头](latest-release.json.headers) / [releases.json](releases.json) / [selected-releases.json](selected-releases.json) | 官方 latest 与最近 10 个 Release 原文，最新 v0.2.27 于 2026-12-02 08:35:24Z 发布。 |
| [main.json](main.json) / [HTTP 头](main.json.headers) / [git-checks.json](git-checks.json) | 官方 main 与 `git ls-remote`（HTTPS 临时覆盖，SSH 22 超时记录）交叉确认 `667902572`；tag peeled `4f41f253f` 与 annotated 对象 `bf6ede462` 分列。 |
| [latest-recheck.json](latest-recheck.json) / [最终 Release](latest-recheck-release.json) / [最终 main](latest-recheck-main.json) | 完成前再次查询官方 API 与远端 refs，确认 release 身份与 main 状态。 |
| [baseline.json](baseline.json) / [initial-status.txt](initial-status.txt) | fork HEAD/tree、真实 index、两个上游 tag 与本地 v1.1.29 对象、全量统计。 |
| [commits.tsv](commits.tsv) / [candidates.tsv](candidates.tsv) / [patches 目录](patches) | 46 非 merge 严格由 31 整 PR 与 3 直接提交覆盖；34 候选唯一，无遗漏重叠，完整 patch 与 SHA256 冻结。 |
| [files.tsv](files.tsv) / [candidate-stats.tsv](candidate-stats.tsv) | 全 204 条对同一私有 index 先 reverse 再 forward，仅 check，A1/C111/X67/N25；其中 A1 为删除本地不存在文件的假阳性。 |
| [post-release-commits.txt](post-release-commits.txt) / [依赖与迁移 diff](dependency-and-migration-diff.txt) | tag 后 main 含 PR #9162（Simple 模式按组隔离，单列观察）；tag 窗口无迁移/前端依赖变化，仅 PR #9201 变更 `backend/go.mod`/`go.sum`。 |

## 判断、前置与反例

- [完整 34 项决策](decisions.md) / [classification.json](classification.json)：第一档 14 PR、第二档 9 PR、第三档 6 PR、第四档 2 PR + 3 直接提交。混合 PR 不授权全部来源行为。
- [review.json](review.json)：21 簇逐一保存真实消费者、最小前置、证据强度、patch sites、行为、验收及未选边界。F02/S01/S03/S06 等仍含静态可达证据，不冒称全动态复现。
- [新增调用扫描](added-call-inventory.tsv) / [hunks](hunks.tsv) / [source 测试清单](source-test-inventory.tsv)：1749 条调用索引与 70 份来源测试文件，不证明直接可编译。
- [本地声明](local-base-symbols.txt) / [负向与最小前置控制](applicability-controls.json)：逐符号确认缺 Gemini 4 Argon/Carbon 定价、缺 `.github/release-tools`、缺 CN/OpenCode 停调平台、缺 multi-instance 平台修订号缓存及 S06 仅缺 24 行前置等事实。
- [integration 首行](integration-build-tags.json)：76 文件，其中 53 份含 `postgres` 构建约束，非 SQLite 覆盖。
- [旧 21 活动变更](older-active-changes.json) / [前轮 109 哈希核对](previous-implementation-hash-check.json)：579 项完成 / 0 项未完成；v0.2.26 全部 109 份实施文件哈希 100% 匹配。

## 当前基线、期望失败与依赖可行性

| 检查 | 实际结果与证据 |
|---|---|
| [backend test-list](baseline-test-list.json) / [完整 log](baseline-test-list.log) | 7 个受影响包真实 `go test -list`。 |
| [backend 4 整包基线](baseline-consumers.json) / [log](baseline-consumers.log) | `apicompat`/`antigravity`/`websearch`/`handler/admin` **1127 顶层 / 1692 含子例通过，0 跳过**。 |
| [backend 3 核心包定向](baseline-consumers-core.json) / [log](baseline-consumers-core.log) | `handler`/`repository`/`service` **2291 顶层 / 5139 含子例通过，0 跳过**；合计 7 包 3418 顶层 / 6831 含子例通过。 |
| [frontend 当前基线](baseline-frontend.json) / [log](baseline-frontend.log) | 5 文件 97 项通过，0 跳过；保留 pnpm11/Browserslist 提示。 |
| [最终 backend 探针](behaviour-probes-final.json) / [log](behaviour-probes-final.log) | 6 包编译无错无 panic：**14 项预期顶层失败 / 9 项负对照顶层通过**（含子例 16 失败 / 13 通过）。 |
| [首轮 backend 探针](behaviour-probes.json) / [说明](probe-notes.json) | 保留首轮 `websearch` const 赋值编译错误、`claude-opus-5-5` adaptive 分支与 HTML 转义夹具记录及修正说明。 |
| [frontend 探针](frontend-probes.json) / [log](frontend-probes.log) | 4 文件 4 项预期失败（84 项由 `-t intake027` 过滤，非 skip）；临时文件已由 `run-frontend-probes.py` 在 `finally` 删除，源码留存 `probes/`。 |
| [x/image v0.45.0 隔离可行性](ximage-feasibility.json) / [service log](ximage-feasibility.log) / [draw log](ximage-draw-test.log) | 临时 `-modfile` 实测 MVS 仅变更 `golang.org/x/image v0.41.0→v0.45.0`，service 头像测试与 `golang.org/x/image/draw` 均退出 0；仓库 `go.mod`/`go.sum` 未改动。 |
| [汇总](check-summary.json) | 统一记录全部基线、探针与可行性指标。 |

## 校验与范围保护

- [collect-intake.py](collect-intake.py) / [run-check.py](run-check.py) / [run-frontend-probes.py](run-frontend-probes.py) / [render-report.py](render-report.py)：可审计只读评估脚本，实施阶段不得重跑改写冻结 `source-baseline.md` / `source-feature-map.md`。
- [OpenSpec 工具说明](openspec-tool-note.json) / [tier1 严格校验](openspec-tier1.json) / [tier2 严格校验](openspec-tier2.json)：复用本机已有 pnpm-store OpenSpec 1.15.0，无新安装。
- [validate-intake.py](validate-intake.py) / [document-validation.json](document-validation.json) / [source-freeze.json](source-freeze.json) / [artifacts.json](artifacts.json)：校验全覆盖、整 PR 哈希、链接、严格 OpenSpec、73 未勾任务、全空验收槽、HEAD/index 与全部受保护原文件。

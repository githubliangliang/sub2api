# v1.1.33 发布准备（2026-12-22）

用户明确要求准备新版本 `v1.1.33` 发布/推送。实际起点为实现提交 `d045e0fb088e32de3ed1a843ff5e29ae40038e78`，上一版 `v1.1.32` 指向 `83ff62dff251ee1938bf4cf1ee43a1470cbe4fbf`。起始工作区干净，本地与远端 `origin` 均不存在 `v1.1.33` tag；远端 `main` 尚停留在 `v1.1.32`，实现提交 `d045e0fb0` 将随本次 `main` 一起推送。

## 范围与保护

[详细中文发布说明](../v1.1.33.md)同时用作完整 annotated tag 正文，既有 Release 工作流直接读取该注释生成 Release 正文。发布范围严格对应 `v0.2.29..v0.2.31` 选定的 34 簇 / 55 PR 来源 / 74 项任务（第一档 F01–F17、第二档 S01–S17）。本发布提交仅更新 `backend/cmd/server/VERSION`（`1.1.33`）、`AGENTS.md` 发布索引、本版发布说明及本目录检查记录，不改动任何产品源码。

[初始状态](initial.json)与[源码复核](source-verification.json)核对全部 **202/202** 份验收实现文件 SHA256 完全匹配，0 失配。旧 tag、冻结评审与实施证据、29 个活动 OpenSpec 变更（777 项已完成任务）均保持原样，未归档。

Go `1.27.5`、SQLite `230` / auth `21`、`backend/go.sum`、前端锁文件、Ent/Wire 生成代码及 64MiB/40MiB/8MiB/120s 与 WS 32MiB/128MiB 默认边界均沿用实现提交状态。`backend/internal/web/dist` 与临时校验二进制不纳入提交；`docs/releases` 依既有规则被忽略，仅显式强制纳入 `docs/releases/v1.1.33.md` 与 `docs/releases/evidence-v1.1.33/`。

## 复用的实现验收

通过 202/202 文件哈希匹配复用[组合实施验收](../../upstream-sync/implementation-0.2.31/README.md)：Go 全量 unit 55 包（11,269 顶层 / 24,027 含子例，16 既有跳过）、串行 integration 49 包（6,412 / 13,266）、7 包合并定向 `-race`（218 / 640，含真实 SQLite CAS 与账号缓存并发）、`golangci-lint` 0 issues、`go mod verify`、前端 309 文件 2,416 通过 / 2 跳过、critical 184/2、`typecheck`/`lint:check`/`build` 与桌面（1440×900）/移动（390×700）真实 Chrome 验证。不重复运行与版本号无关的全量产品测试，不将复用记录冒充为新跑。

## 本次独立检查

- [远端推送前 refs](remote-before-refs.txt)：确认 `origin/main` 位于 `83ff62dff` 且不存在 `v1.1.33`。
- [tag preflight](tag-preflight.log)：`deploy/tests/release-tag-preflight-test.sh` 通过。
- [Release 配置测试](publish-config.log)：`deploy/tests/release-publish-config-test.sh` 通过。
- [版本解析](version-resolver.log)：`backend/scripts/resolve-version.sh` 输出 `1.1.33`。
- [本版 embed 构建](embed-build.log)与[实际版本](binary-version.json)：`CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -tags embed -trimpath -ldflags="-s -w"` 构建通过，未注入 `main.Version` 时二进制直接输出 `Sub2API 1.1.33`（随后删除临时二进制）。

## 提交、标签与推送

先提交 `VERSION` `1.1.33`、`AGENTS.md` 与本版发布说明/检查记录（`chore: release v1.1.33`），再执行 `git tag -a v1.1.33 -F docs/releases/v1.1.33.md`，核对 annotated tag 对象、peeled commit、提交内 `VERSION` 与 `resolve-version.sh` 输出后依次推送 `origin main` 与 `origin v1.1.33`（不改写旧 tag，不强推）。远端 refs 与 Release workflow 实际运行结果在推送后独立核验并汇报。

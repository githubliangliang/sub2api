# 上游 v0.2.30–v0.2.31 第一档与第二档实施与独立验收

**起点：** `83ff62dff251ee1938bf4cf1ee43a1470cbe4fbf`（tag `v1.1.32` / VERSION `1.1.32` / Go `1.27.5` / SQLite `230` / auth `21`），2026-12-22。
**范围：** [第一档 F01–F17](../../../openspec/changes/port-upstream-0.2.31-tier1/verification.md)（37/37 任务完成）与 [第二档 S01–S17](../../../openspec/changes/port-upstream-0.2.31-tier2/verification.md)（37/37 任务完成），共 34 簇 / 55 个 PR 来源（含 `#9562` 的 1 行 SQLite 缺陷切片），**202 份产品与测试文件**。

## 1. 并行实施与 3-way 合并

5 个隔离 git worktree Agent 按文件归属零冲突切分并独立通过各自批次单测与 `-race`，随后经 `git cherry-pick --no-commit` 在主工作区零冲突 3-way 合并（仅 `gateway_service.go` 与 `openai_gateway_responses_chat_fallback.go` 两处跨代理文件，均自动合并无冲突）：

| Agent | 临时分支提交 | 负责簇 | 文件数 |
|---|---|---|---|
| A1 Codex/WS/流内错误 | `78208b7c3288540f077af90acf4985d1db2ec997` | F09, S04–S09, S11（9 PR） | 39 |
| A2 Claude/Anthropic/粘性 | `c697597a2d419957bb9f8f3748e05d0f5dd0f802` | F04, F08, F11, S01–S03, S10（9 PR） | 34 |
| A3 Gemini/计费/SQLite 吊销 | `4e3c758e39302c4a298fee253d16306499b15272` | F12, F14, S15, S16, S17 后端计费（12 PR） | 55 |
| A4 协议兼容/Grok/竞态/异步 | `91f1f5f0cca51ce230e4c4f39d17a9c594ebccbc` | F01–F03, F05–F07, F10, F13, F15, F17, S12–S14（16 PR + #9562 切片） | 53 |
| A5 前端管理页/清理/侧边栏 | `7da8152bcb444c61f903b25f0b48535f8fd2cfbc` | F16, S17 前端（8 PR） | 23 |

详见 [agent-commits.json](agent-commits.json) 与 [implementation-files.sha256](implementation-files.sha256)。

## 2. 合并后独立验收结果

| 验收项 | 结果 | 证据 |
|---|---|---|
| Go 全量 unit（55 测试包，`TZ=UTC NO_PROXY='*'`） | **11,269 顶层 / 24,027 含子例通过，0 失败**（16 既有跳过） | [unit-full.jsonl.gz](unit-full.jsonl.gz) |
| Go 串行 integration（`-p 1`，49 测试包） | **6,412 顶层 / 13,266 含子例通过，0 失败**（14 顶层 / 15 含子例既有跳过） | [integration-serial.jsonl.gz](integration-serial.jsonl.gz) |
| Go 7 包合并定向 `-race` | **218 顶层 / 640 含子例通过，0 竞态**（含真实 SQLite CAS、账号缓存并发、粘性回滚、异步生图/视频、流空闲超时） | [race-combined.jsonl.gz](race-combined.jsonl.gz) |
| `golangci-lint run ./...`（v2.14.0 / Go 1.27.5） | **0 issues** | [lint-initial.log](lint-initial.log) |
| `go mod verify` | `all modules verified`（`go.mod` 仅去 `testcontainers-go v0.40.0` `// indirect`，`go.sum` 0 改动） | [go-mod-verify.log](go-mod-verify.log) |
| `CGO_ENABLED=0 -tags embed` 单二进制构建 | 通过（117M，`Sub2API 1.1.32`） | [embed-build.log](embed-build.log)、[embed-version.log](embed-version.log) |
| 前端全量 vitest | **309 文件 / 2,416 通过 / 2 既有跳过，0 失败** | [frontend-full.log](frontend-full.log) |
| 前端 critical / typecheck / lint / build | critical **14 文件 184 通过/2 跳过**；`typecheck`、`lint:check`、`build`（含 `manifest.webmanifest`）全通过 | [frontend-critical.log](frontend-critical.log)、[frontend-typecheck.log](frontend-typecheck.log)、[frontend-lint.log](frontend-lint.log)、[frontend-build.log](frontend-build.log) |
| 真实 Chrome 桌面（1440×900）与移动（390×700） | 实测 `backend/internal/web/dist`：`manifest.webmanifest` 200、简易侧边栏展示 `/available-channels` 与 `/admin/channels/monitor`、无 `/monitor` 死链、保留 `/dashboard` 与 `/admin/menu`、无水平溢出、0 运行时异常 | [browser.json](browser.json)、[browser.mjs](browser.mjs)、[桌面截图](browser-desktop.png)、[移动截图](browser-mobile.png) |
| 评审期隔离探针复验 | 12 项中 9 项直接转绿；其余 3 项确认源于冻结探针口径（不篡改冻结探针，详见 §3） | [intake-probes-now-pass.jsonl.gz](intake-probes-now-pass.jsonl.gz) |
| OpenSpec 严格校验与保护范围 | 两份提案 `openspec validate --strict` 通过；128/128 冻结 `evidence-0.2.31` 哈希与所有受保护路径 0 变动 | [protection-checks.json](protection-checks.json)、[openspec-tier1.log](openspec-tier1.log)、[openspec-tier2.log](openspec-tier2.log) |

## 3. 关键 Fork 适配与边界说明

1. **S15 SQLite CAS 事务改写（`#9557`）：** 真实 `modernc.org/sqlite` 不支持 PostgreSQL `WITH updated AS (UPDATE ... RETURNING) INSERT ...` 数据修改 CTE。改写为原子 SQLite 事务（Ent 路径取写锁并校验 `credentials`/`proxy_id` 后更新状态与写 `scheduler_outbox`；原始 `*sql.DB` 路径使用 `json(a.credentials) = json($7)` 与 `a.proxy_id IS $8`），并新增真实 SQLite CAS 单元测试（`account_repo_openai_oauth_error_sqlite_test.go`）在 `-race` 下通过。舍弃本地缺失的 `adminaccess.RestrictedFromContext`。
2. **S17 简易模式侧边栏（`#9598`）：** 核对 `frontend/src/router/index.ts` 仅含 `/available-channels` 与 `/admin/channels/monitor`，不含 `/monitor`；仅开放有效路由、绝不引入死链，保留 `/dashboard`、`/keys`、`/admin/menu`、`/admin/settings` 与 `hidden_menu_keys`，并经桌面/移动真实 Chrome 实测。
3. **S11/S17 破坏性变更：** OpenAI 确定性 SSE 客户端错误已改为返回 `400 invalid_request_error` 并隔离账号错误率（`#9384`）；独立生图倍率在按 token 计费生图时仅作用于图片 token（`#9597`）；补齐 `glm-5.4` 与 `glm-5.3-flashx` 兜底价（`#9322`）。
4. **评审期探针 3 项差异归因（不改冻结探针）：** `F02` 已剔除 `event: keepalive\ndata:\n\n`（输出从 5 行减为 2 行，第二行为有效事件后的 SSE 结束空行 `""`）；`S04` 冻结探针将函数 `openai.GPT63ModelID` 误作字符串填入 `"model"` 字段（实际字符串 `"gpt-6.3-astra"` 已由 `openai_codex_transform_test.go` 与 `openai_oauth_passthrough_test.go` 验证通过）；`S13` 的 `summary: []` 位于 `patchGrokResponsesBodyBase → sanitizeGrokReasoningNullContent` 而非仅处理 `additional_tools` 的 `sanitizeGrokResponsesInput`（实际路径已由 `openai_gateway_grok_test.go` 验证通过）。
5. **保持不变：** `VERSION 1.1.32`、Go `1.27.5`、SQLite 迁移 `230` / auth `21`、`go.sum`、前端锁文件、Ent/Wire、64MiB/40MiB/8MiB/120s/32MiB/128MiB 资源默认、27 个旧活动 OpenSpec（703 已完成任务）与全部冻结来源均保持未改。改动暂存工作区，尚未提交、推送、打 tag、发布、归档或部署业务实例。

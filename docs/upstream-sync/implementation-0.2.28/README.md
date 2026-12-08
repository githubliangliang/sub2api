# v0.2.28 两档实施与验收

基线 `b3e43bbc7f9a79dc33d35fa0be9bf48deb4e1dcc` / VERSION 1.1.30。两个隔离 worktree 分别实现 F01–F13、S01–S14。主工作区三方合并 6 个共享文件后进行验收。本次选择来自 35 个上游 PR 的 27 簇行为。[评估报告](../PORTING-0.2.28.md)与[分档决策](../evidence-0.2.28/decisions.md)。

## 组合验证

| 运行 | 通过包 | 通过顶层 | 通过含子项 | 跳过顶层 | 结果 |
|---|---:|---:|---:|---:|---|
| 后端全量 unit | 55 | 11,104 | 23,346 | 16 | [日志](unit.jsonl.gz) |
| 后端全量 integration | 49 | 6,347 | 12,948 | 13 | [日志](integration.jsonl.gz) |
| 后端定向 race | 7 | 1,024 | 2,237 | 0 | [日志](race.jsonl.gz) |
| 单核定向 | 4 | 76 | 194 | 0 | [日志](single-p.jsonl.gz) |

Go 1.27.4，`TZ=UTC`。集成模式使用 `CI=true` 与实际 Docker Redis/SQLite 测试夹具。竞态检查覆盖其中 7 包的 Codex、WS、Vertex、Grok、兼容错误、诊断、用量和退避用例。单核运行使用 `GOMAXPROCS=1 GOMEMLIMIT=1GiB`，后者是 Go 内存软限制。计数依据 [Go test JSON](backend-summary.json)。[golangci-lint](backend-lint.log) 0 issues。[CGO_ENABLED=0 的嵌入构建](embed-version.log)返回 Sub2API 1.1.30。

前端 303 文件 2,367 通过、2 既有跳过。类型检查、ESLint 与生产构建通过。Chrome 在 390×700 触屏和 1440×900 桌面测试实际 dist，移动端用量明细可展开与关闭，桌面排序参数跨页保留，两种尺寸均无页面错误。浏览器经本地 HTTP 加载并使用固定 API 响应，SQLite 跨页聚合和代理 host 搜索由独立后端测试验证。[前端测试](frontend-tests.log.gz)、[生产构建](frontend-build.log.gz)、[Chrome 结果](browser.json)。

pnpm 11 完成冻结安装，pnpm 9.15.9 完成冻结锁文件检查。DOMPurify 3.5.1、vue-i18n 和 message-compiler 11.4.25。Vue 3.5.44 与 xlsx 0.20.3 保留。生产审计为 0 高危、0 严重、12 中危、2 低危。直接注册表请求超时后，通过本地转发使用 npm 官方注册表响应，保留冻结与完整性校验。[安装](frontend-frozen-install.log)、[pnpm 9](frontend-pnpm9-lock.log)、[版本](frontend-versions.json)、[审计](frontend-audit.json)。

## 适配与复验

- 三方合并需保留 Grok 窗口提示使用的 `strconv` 导入。独立 lint 移除了终止分支的一条无效赋值。[首轮编译片段](initial-merge-build.log)。
- S01 显式 HTTP bridge 可查询同账号的已知父响应，保持严格亲和和当前轮完整回放。S10 恢复共享 Gemini 路径的可识别 Vertex 签名边界。S11 在签名或预算降级后保留应答的 429 状态。S04 跟随现有耗尽路径的通用 502 映射。
- 竞态首轮定位到两个既有 Codex 测试在并行区内改写 Gin 全局模式。两处初始化移到 `t.Parallel()` 之前，复验范围相同。[竞态片段](initial-combined-race.log)、[隔离复现](isolated-fixture-race.log)。
- F08 每份审查快照最多验证 4 MiB 编码、4,194,304 像素和 16 个候选，支持完整 PNG、JPEG、静态 GIF 与 WebP。未验证内容保留给审查调用。S05 配置值 0 采用上游握手提示，缺失提示时回退 15 MiB，显式配置可作为上限。桥接历史保持每连接 32 MiB、进程 128 MiB。
- 145 个实施文件及 108 个已恢复评估文件的哈希见[完整性记录](source-integrity.json)。基线受保护范围另核对 10,120 个 tracked 文件。旧 23 份活动 OpenSpec 和 652 个完成任务保持原样。Go、SQLite schema、auth snapshot 与生成代码版本沿用 1.1.30 基线。

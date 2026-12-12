# v0.2.29 P0/P1 实施与验收

已实现 **P0 GPT-6.3 Astra** 与全部选定 P1：通用 max 保留、最终转发模型冷却、Go1.27.5/HTTP2安全维护。起点 `e9c3fd9e8f615c4cf3859eaef9378524619fb839` / VERSION1.1.31，产品起点干净，保留原评审文件。来源为冻结 #9376/#9330/#9361，详情见[评审](../PORTING-0.2.29.md)、[适配说明](adaptation-notes.md)与[最终实现哈希](implementation-files.sha256)。

## 验收结果

| 检查 | 结果 | 原始记录 |
|---|---|---|
| Go unit 全量 | 55包，11128顶层 /23444含子例通过，16既有跳过 | [JSONL](unit-accepted.jsonl.gz) |
| Go integration 全量 | 49包，6349顶层 /12959含子例通过，13顶层/14含子例既有跳过 | [串行JSONL](integration-serial.jsonl.gz) |
| 定向 race | 9包655顶层 /1564含子例通过 | [JSONL](race.jsonl.gz) |
| 最终 race | 4包25顶层 /129含子例通过，另WS relay36/42通过 | [最终](race-final.jsonl.gz)、[relay](ws-relay-final.jsonl.gz) |
| TCP/协议/计价 | 19顶层 /114含子例通过，实际本地HTTP/SSE/WS | [JSONL](network-pricing-final.jsonl.gz) |
| SQLite持久化/结算 | 冷却重载、重复去重、独立成本、固定配额窗口通过 | [JSONL](sqlite-initial.jsonl.gz) |
| 独立账号成本 | 真实 RecordUsage 保留TTL，渠道显式缓存写0不影响独立账号成本 | [JSONL](record-usage-and-max.jsonl.gz) |
| 单核运行 | GOMAXPROCS=1/GOMEMLIMIT=1GiB，18顶层 /83含子例通过 | [JSONL](single-p-accepted.jsonl.gz) |
| 评审失败探针 | 原7个失败+1个对照，当前8/8通过 | [JSONL](intake-probes-final.jsonl.gz) |
| 前端 | 303文件，2367通过/2既有跳过，typecheck/lint/build通过 | [测试](frontend-full.log)、[类型](frontend-typecheck.log)、[lint](frontend-lint.log)、[构建](frontend-build.log) |
| Chrome | 实际dist，桌面1440×900/触屏390×700，Astra OpenCode模板五档推理、窗口与名称正确，0 pageerror | [结果](browser.json)、[脚本](browser.mjs) |
| Go生成 | Ent/Wire重生成，生成文件无差异 | [JSON](generation.json) |
| lint/build | lint2.14.0以Go1.27.5重建，0 issues，CGO_ENABLED=0 embed，版本1.1.31 | [lint](post-review-lint.log)、[构建信息](build-info.json) |
| MVS | go.mod8项升级、完整MVS9项（含被x/tools带动的telemetry），其它版本不变，go mod verify通过 | [delta](mvs-delta.json)、[校验](go-mod-verify-final.log) |

计数依据[汇总JSON](backend-summary.json)，脚本[summarize.py](summarize.py)可从压缩原始日志重新生成。完整套件通过后代码复核只删除一个无调用方的新包装函数；[最终race](post-review-race.jsonl.gz)、[最终lint](post-review-lint.log)与[最终embed](post-review-embed.log)核验最终63份文件，见[删改记录](post-review-cleanup.json)。

## 适配与行为边界

- Astra使用冻结Codex rust-v0.177.3 metadata和提示词，保留用户自定义模板和显式上游能力。API窗口1050000/922000/128000与Codex272000/872000分开。日期快照保留，非法none/minimal在最终模型识别后拒绝；持久推理、configuration_update、HTTP/透传/WS/组合分组均执行上限。
- 每百万token标准输入/输出/30m写/读为 $8/$40/$10/$0.4，12h写$20，Fast2×，不宣告Ultrafast。严格272k全输入边界、三条定价来源、订阅豁免、渠道覆盖与独立成本已验证。TTL仅在请求内保留并参与费用计算，数据库仍保存聚合token与费用，不新增独立TTL统计列。缺失或不一致TTL明细按聚合价处理。
- 冷却读写与实际转发模型统一，保持旧键兼容；普通映射、前缀、透传、raw Chat、compact和其他模型/过期边界均有回归。TCP夹具覆盖HTTP503与SSE/buffered overload后的下一次选号。
- 安全维护保留fork其它依赖锁定、SQLite-only/miniredis/simple模式、SQLite230/auth21、Ent/Wire和VERSION1.1.31。64MiB/40MiB/8MiB/120s及32MiB/128MiB WS回放边界不变。单核内存参数是Go软限制，此结果不表示1GiB RSS保证或生产容量。

## 失败记录与保护

移植前后的构建夹具/旧max断言/目录优先级断言失败均保留。冷却源夹具需独立复制Extra，避免备用号共享冷却。新SQLite单测使用unit build tag以适配现有helper。直接运行单核二进制最初cwd不对，改在service目录执行，无产品修正。

并行integration曾遇Redis容器被清理、connection refused。Docker事件表明多个并行包共享同一Testcontainers session；全量改为 `go test -p=1 -tags=integration` 后通过，无harness或产品改动。[事件](redis-docker-events.jsonl.gz) / [生命周期摘要](redis-lifecycle-summary.json)。

保护核验涵盖10414个起始tracked文件、冻结评审/两份source-baseline和旧25个活动变更681完成任务。新两档完成22任务，总27活动变更703已完成，未归档。[保护结果](protection-checks.json)。最初评审的原始措辞及来源SHA保留。实现、评审与证据随本次用户授权的本地提交保存，未推送、打tag、发布、部署或操作业务实例；#7924/#9367与支付未引入。

## 复现命令

在backend目录运行 `rtk proxy go test -tags=unit ./...`、`rtk proxy env TZ=UTC CI=true go test -p=1 -tags=integration ./...`、`rtk proxy golangci-lint run ./...`。定向race的包与正则可从JSON日志中的Package/Test或本会话记录还原。单核运行先 `rtk proxy go test -c -tags=unit -o /tmp/sub2api029-service.test ./internal/service`，再在internal/service目录用 `rtk proxy env TZ=UTC GOMAXPROCS=1 GOMEMLIMIT=1GiB /tmp/sub2api029-service.test -test.run 'Test(GPT63|OpenAICapacityShedModelRule_NextSelection)' -test.count=1`。

前端使用 `rtk proxy pnpm --config.verify-deps-before-run=false run test:run`、typecheck、lint:check、build。没有前端依赖变更，使用现有安装。Chrome脚本在仓库根执行，需本机Chrome和已记录的Playwright路径。

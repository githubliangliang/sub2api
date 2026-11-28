# v0.2.26 第 1、2 档实施记录

实际起点为 `04aa2cb7c704ad16a7b8c7232812e043ae7fc133`。工作区起初有 22 个已修改文件和 255 个未跟踪文件，含模型广场工作、冻结评估、两份提案和 Fast 诊断。初始状态及逐文件 SHA-256 在 [initial-status.txt](initial-status.txt) 和 [initial-hashes.json.gz](initial-hashes.json.gz)。组合工作区的实施验收文件由 [implementation-files.sha256](implementation-files.sha256) 标识。独立提交复验见文末。

## 场景与结果

| 簇 | 当前验收 |
|---|---|
| F01–F07、S08 | [协议验收](protocol.md) 记录实际 HTTP/WS 上下文、流转换、审核调用、SQLite 部分结算、重复请求及独立用户费用和账号成本。 |
| F08 | [Claude 桥接额度](F08.md) 覆盖两个入口和 OAuth/setup-token 的流式及缓冲响应、API Key、错误及缺头、独立采样和实际取消。TCP、SQLite、miniredis、outbox 和定向 race 共 24 个子用例通过。 |
| F09 | 实际 TCP 的 compact 心跳后失败响应按固定字段解码，模型、整数时间戳、递增序号和单终态通过。另验收 Composite 模型和无心跳 JSON 分支。 |
| F10 | 最终映射到 DeepSeek 的 Anthropic→Chat/Responses 出站 JSON 使用默认 high。显式 low/high、原有 max wire 表示及 disabled 保持原义，非 DeepSeek 保留既有默认和策略优先。 |
| F11 | [Gemini TCP](F11-tcp.md) 覆盖旧版两种头的注释过滤、新版的实际心跳和常规终态/用量，同时验证 Go/Python。 |
| F12 | 原生 Chat、Responses 和 Anthropic 回退均验证实际构造的出站 JSON，含官方 hostname 的大小写和端口、已有签名、空签名、并行调用、原始 call_id、请求字节和其它来源。 |
| S01 | 25 个静态及动态假名切分点、UTF-8/JSON 转义、并行和嵌套索引、结束/EOF、256 槽上限和三条流出口通过。三条出口通过 Gin/TCP 的原生、Chat 和 Responses SSE fixture。 |
| S02 | 实际 miniredis Lua 验证缺失、相同值刷新、允许替换、第三方改绑和 TTL。Messages handler 验证并发改绑结果以及取消后的 5 秒尾写。利润门在同一请求中只记录成功写入的账号并按组存放，普通重试保留这份归属记录。[TCP 与 Redis 联测](S02-http.md) 覆盖利润门实际替换、503 重试清空排除集合、并发改绑及跨组同会话。 |
| S03 | 同请求多次启停、嵌套和累计注释字节通过，真实语义字节改变判定。TCP Responses 第一尝试发心跳，两次上游失败后第三账号成功，客户端只收到正常终态。 |
| S04 | 实际 Responses handler 和调度器测试覆盖换号、有无已提交 SSE、全池能力不匹配返回 400、换号次数和纯文本对照。服务直调仍按既有 400 合同，原用例还覆盖 Sol/Terra 和显式非法 effort。 |
| S05 | 显式耗尽立即冷却和换号，积分成功、普通裸 429、限流/容量和最终 reset 用例通过。Claude 签名及预算修正重试与 Gemini Responses 服务入口均产生 503 换号信号，保留实际 429 Ops 和粘性计费标志。实际 TCP 双账号上游各 429 一次，客户端 502，SQLite 记录冷却、失败顺序和无计费。关闭 detail 时原始 metadata 仍命中自定义 Ops 跳过规则。 |
| S06 | OpenAI TCP 拒绝连接产生 30 秒冷却，真实 SQLite、outbox、重新选号和恢复通过。并行控制保留代理认证 10 分钟、其它平台的原冷却、timeout/cancel、持久化错误及运行态清理。 |
| S07 | 构造器单 P 608 B/op，起始 28,000,800 B/op 来自实际基线记录。1 核/1 GiB 的本地夹具覆盖空闲堆、首次任务、增长/通知/取消、FIFO 和实际 worker 恰好一次消费。仅测夹具资源使用。 |
| S09 | 固定来源的基础提示文件、已支持型号与日期/供应商别名，生成身份、显式指令和现有 HTTP/WS 目录用例通过。原先的生成身份回归文件字节保留，新增型号用例单独存放。 |
| S10–S13 | 真实 admin HTTP 保留配额小数。最终前端共 302 文件，2350 通过和 2 个已有跳过。桌面与移动 Chrome 覆盖长标签、浮层边缘/滚动/resize/Escape/dark、Ops 详情，以及 LinuxDo/OIDC 首次建号。OAuth 浏览器调用使用本地合成 API。 |

## 验证记录

- `baseline.jsonl.gz` 在实施前从真实工作区复跑冻结 overlay，22 个目标顶层失败、13 个顶层对照或观察通过。已存在的 Claude passthrough 起始用量继续通过。额外的 S01、S04、S05、S07 和 S02 的入口重放分别在 `baseline-additional.jsonl.gz`、`baseline-sticky.jsonl.gz`。
- `unit-complete.jsonl.gz` 为最终 backend 全量：55 个有测试的包，10885 个顶层、22774 个含子项通过，16 跳过。收尾新增的网络与边界测试、最后的测试增加由 `S02-http-race.jsonl.gz`、`combined-final-race.jsonl.gz`、`S05-reset-final.jsonl.gz` 复验。常规命令为 `CI=true TZ=UTC go test -p 6 -tags unit -count=1 ./... -json`。
- `race-serial.jsonl.gz`、`race-final-supplement.jsonl.gz`、`tcp-final.jsonl.gz`、`final-changed.jsonl.gz` 使用 `go test -race -parallel 1 -tags unit -count=1` 及相应的测试选择。早期广选 run 报告已有测试并行修改 Gin 全局 mode。在实施起点重放复现同一 Gin mode 竞态，见 `race-fixture-entry.jsonl.gz`。限制测试调度后，HTTP/WS、Redis 和队列夹具内部的并发仍由 race 检查。
- `lint-final.log` 记录 `golangci-lint run ./...`。`build-final.log` 记录 `CGO_ENABLED=0 go build -tags embed -o /tmp/sub2api-impl026/sub2api ./cmd/server`。使用 backend 模块固定的 Go 1.27.4。
- `frontend-unit-final.log.gz`、`frontend-typecheck.log.gz`、`frontend-lint-final.log.gz` 和 `frontend-build.log.gz` 对应 `pnpm exec vitest run`、`pnpm run typecheck`、`pnpm run lint:check`、`pnpm run build`。Chrome 原始结果在 `browser-final.log.gz`。在 Vite 调试树使用 `port026-browser-local.html` / `port026-browser-local.js` 作为临时入口，原夹具随证据保存，运行后已移除。
- `queue-1c1g.log` 的 cgroup 配额为 100000/100000 和 1073741824，测得 `memory.peak` 25378816 字节，初始驻留样本 563 B/实例。构造分配记录在 `queue-cost-final.log`。预热后队列入队/出队单 P 测量为 85.93 ns/op、0 B/op 和 0 allocs/op，命令及夹具见 `queue-hot.log` 与 `queue-hot.go.txt`。
- 保留中间失败。前两轮包括旧 cache stub、类型断言/lint、Go 包内 `max` 类型遮蔽和旧测试传入空 Request。随后的组合发现直接服务调用 400 合同、Antigravity 历史断言的 float64 迁移及深度思考、Composite 的夹具期望差异，均已按实际旧合同修正。TCP 心跳夹具首轮选择了无本地 timer 的专用透传读取器，改用当前标准 Responses 流后重跑。

VERSION、依赖、migration、Ent/Wire 和资源默认保护见 [validation.json](validation.json)。冻结评估、两份 source-baseline、旧 19 个活动变更的 494 个任务和起始模型广场改动均保留。两份 OpenSpec 均通过严格验证。

## 独立提交复验

本地提交纳入两档实现、两份 OpenSpec、冻结评估和验收记录。初始模型广场改动及 Fast 诊断仍在工作区。提交版 `UsageTable.vue` 的 SHA-256 为 `a67c1236dfa68e9010faa58dab090049295750a7a6f06b9382ba07d98cdfb8c2`。将初始费用预估补丁应用到提交版后，可逐字节恢复组合验收的工作区版本。

从索引树 `a33de75f453b65ed91317d221612358e4b15dd64` 导出产品文件、法律文档和资源后独立复验。后端 55 个测试包、10,884 个顶层用例和 22,775 个含子项用例通过，16 个顶层跳过。后端 lint 为 0，使用独立前端产物的 `CGO_ENABLED=0 go build -tags embed` 通过。前端 302 个测试文件、2,348 个用例通过，2 个既有跳过。类型检查、lint 和生产构建通过。[快照结果](validation.json)

冻结来源文件保持初始字节。索引的空白检查仅在这些文件报告原始 diff 上下文和尾部空白。产品、OpenSpec 及实施记录通过检查。

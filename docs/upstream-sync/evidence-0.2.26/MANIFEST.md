# v0.2.26 评估证据（2026-11-28）

主结论及唯一 patch sites 在[PORTING-0.2.26.md](../PORTING-0.2.26.md)。本目录分开保存当前基线、期望失败、正常对照、隔离来源可行性及未来实施验收；**没有产品移植**。两份新 OpenSpec 为第一档12簇41项、第二档13簇44项，全部未勾选，实施 verification 为空。

## 来源与实际基线

| 证据 | 内容与边界 |
|---|---|
| [initial-facts.json](initial-facts.json) / [初始全文件哈希gzip](protected-initial-hashes.json.gz) | HEAD04aa2cb7c、VERSION1.1.28、Go1.27.4、SQLite230；9666 tracked、20原tracked修改及4 untracked。私有tree包含已有模型广场代码及原Fast诊断，真实index不变。 |
| [latest-release.json](latest-release.json) / [HTTP头](latest-release.json.headers) / [releases.json](releases.json) / [获取记录](release-fetch.json) | 官方latest与最近10个Release原文，最新v0.2.26于2026-11-28 08:23:08Z发布。初次网页工具空返回，完成前已读到官方tag页Latest及正文。 |
| [main.json](main.json) / [HTTP头](main.json.headers) / [git-checks.json](git-checks.json) | 官方main及实际ls-remote交叉确认f53641e53；tag peeled9494105c7与annotated对象bb3690b32分列。 |
| [latest-recheck.json](latest-recheck.json) / [最终Release](latest-recheck-release.json) / [最终main](latest-recheck-main.json) | 完成前再次查询官方API/响应头与远端refs，保留实际时间、release正文是否变化和main是否变化。 |
| [baseline.json](baseline.json) / [initial-status.txt](initial-status.txt) | fork HEAD/tree、真实index及初始实际工作区tree、两个上游tag及本地v1.1.28对象、全量统计。不能把dirty基线测试写成干净HEAD验收。 |
| [commits.tsv](commits.tsv) / [candidates.tsv](candidates.tsv) / [patches目录](patches) | 78非merge严格由57整PR、VERSION及最终直接revert覆盖；59候选唯一，无遗漏重叠，完整patch及SHA256冻结。 |
| [files.tsv](files.tsv) / [candidate-stats.tsv](candidate-stats.tsv) | 全257条对同一私有index先reverse再forward，仅check，A2/C158/X85/N12；区别于201净变化文件。 |
| [post-release-commits.txt](post-release-commits.txt) / [依赖与迁移diff](dependency-and-migration-diff.txt) | tag之后main仅VERSION同步；tag窗口无Go/前端依赖或migration净变化。 |

## 判断、前置与反例

- [完整59项决策](decisions.md) / [classification.json](classification.json)：第一/第二各17PR，第三17PR，第四6PR+2直接提交。混合PR不授权全部来源行为。
- [review.json](review.json)：25簇逐一保存真实消费者、最小前置、证据强度、patch sites、行为、验收及未选边界。S01/S02/S05/S11等部分仍为静态可达证据，不能冒称每簇都有完整动态复现。
- [新增调用扫描](added-call-inventory.tsv) / [hunks](hunks.tsv) / [source测试清单](source-test-inventory.tsv)：1763条调用索引含标准库/第三方/测试，不证明来源或未来实现可编译。
- [本地声明](local-base-symbols.txt) / [负向及正常可达控制](applicability-controls.json)：逐函数确认缺requestmodel、压缩重排、OpenCode body hint/UA、原生智谱/CommandCode和MCP授权页；AI Studio现有CC共用出站点存在。
- [Codex描述JSON差异](codex-metadata-diff.json)：只变base_instructions/model_messages.instructions_template，不混入价格/上下文/effort；没有独立验证OpenAI远端模板发行。
- [integration首行](integration-build-tags.json)：76文件，其中53份含postgres约束，不是SQLite覆盖。
- [旧19活动变更](older-active-changes.json) / [前轮21哈希核对](previous-implementation-hash-check.json)：494项完成/0项未完成；followup9源/12测试全部匹配。更旧计费文件可因用户已授权的现有工作变化，当前保护以启动实际哈希为准。

`PR*-production.txt`与`9494105c7-production.txt`是便于审阅的生产diff摘录，不含测试/大型模板JSON正文，完整来源始终以patches中的整PR为准。#7672完整合入后被9494105c7直接撤销，两者均保留；最终更新器源码净diff为0，不能说该Release已强制checksum。

## 当前基线与期望失败

| 检查 | 实际结果与证据 |
|---|---|
| [backend test-list](baseline-test-list.json) / [完整log](baseline-test-list.log) | 6包真实go test -list；再执行相同选择。 |
| [backend当前定向](baseline-consumers.json) / [完整log](baseline-consumers.log) | 1798顶层/3625含子例通过，0跳过，6包通过；包含真实SQLite/Ent、固定quota/dedup/独立成本等既有测试，不是全量验收。 |
| [fixture选择](fixture-test-selection.json) / [test-list](fixture-test-list.json) / [当前执行](fixture-controls.json) / [log](fixture-controls.log) | 5个仅测试PR所修改文件的98个当前用例，98顶层/213含子例通过；可能与主定向重叠，不直接相加。 |
| [frontend当前基线](baseline-frontend.json) / [log](baseline-frontend.log) | 6文件65项通过，含现有未提交UsageTable；保留pnpm11/Browserslist提示。 |
| [最终backend探针](behaviour-probes-final.json) / [log](behaviour-probes-final.log) | 4包编译后21目标顶层失败、11控制/观察顶层通过；含子例26失败/12通过，无panic。 |
| [AI Studio补充](aistudio-probes.json) / [log](aistudio-probes.log) | 1目标顶层失败/2控制顶层通过，含子例1失败/4通过；实际sendCCUpstreamRequest捕获合成请求，无Google调用。 |
| [frontend探针](frontend-probes.json) / [log](frontend-probes.log) | 4个目标失败；31项因-t过滤未执行，不能称产品skip。临时独立测试文件已删除。 |
| [计数与成本汇总](check-summary.json) | 主探针与AI Studio合计22目标顶层失败/13控制或观察顶层通过，含子例27失败/16通过；不是独立缺陷数量。 |

[四包test overlay](probes-overlay.json)、[AI Studio overlay](aistudio-overlay.json)只新增虚拟test文件，不替换产品实现。最终源码保存在[apicompat](probes/apicompat.go.txt)、[handler](probes/handler.go.txt)、[service](probes/service.go.txt)、[Antigravity](probes/antigravity.go.txt)、[额度采样](probes/bridge-sampling.go.txt)、[AI Studio](probes/aistudio.go.txt)。额度采样测试从冻结来源提取，只改唯一测试名，使用本地已有夹具。

首组[backend结果](behaviour-probes.json)与[源码](probes/service.initial.go.txt)保留。当前透传message_start已保留输出token，仅通用parser失败。Ops首组[原始log](frontend-probes-initial.log)、[源码](probes/OpsErrorDetailModal.initial.spec.ts.txt)使用phase=request，只观察到已有请求者/缺账号；源PR只修phase=upstream/provider分支，已更正后重放并单独失败。见[probe-notes.json](probe-notes.json)，不能把fixture初始分支差别当产品根因。

前端确切测试源码为`probes/*.spec.ts.txt`，[run-frontend-probes.py](run-frontend-probes.py)只增加单独临时文件，并在finally中删除，未改既有测试或组件。

## 审核队列隔离可行性

- [queue-feasibility.json](queue-feasibility.json)：#9080单个content_moderation.go干净diff应用到临时私有index，再用[候选overlay](queue-candidate-overlay.json)暴露；[完整候选单文件](probes/content-moderation-candidate.go.txt)留存，产品磁盘文件未替换。
- [当前单P测量](queue-cost-baseline.json) / [log](queue-cost-baseline.log)：3轮×8次，28000800B/op、6allocs；当前任务unsafe.Sizeof=280，最大100000槽的纯payload保留28000000字节。
- [候选单P测量](queue-cost-candidate.json) / [log](queue-cost-candidate.log)：3轮×8次，608B/op、5allocs。nil repositories不启动workers，只量空闲构造器，不证明FIFO/阈值/唤醒/关闭/race或生产容量。

没有执行候选完整单元、真实业务审核或1C1G负载接受。保持最大队列、现有worker/副作用合同的实施验证仍在S07任务中。

## 采集与范围核验

- [collect-intake.py](collect-intake.py)：冻结完整PR、非merge覆盖、先反后正、调用与测试索引。完成来源冻结后不能在实施阶段回写。
- [collection-note.json](collection-note.json) / [初始错误库存](collection-initial/baseline.json)：未锚定Merge正则误匹配Revert、覆盖同名PR7672 patch的错误及完整重跑说明；最终59候选/patch唯一，初始库存不作为接受来源。
- [run-check.py](run-check.py)：精确命令、完整输出、退出码/耗时与Go事件。wrapper进程退出0不等于被执行检查通过，须读JSON exit_code及原始log。
- [OpenSpec工具说明](openspec-tool-note.json)：PATH无openspec的原始失败；后续直接使用本机历史已使用的pnpm-store1.15.0 node入口，无安装/依赖改变。
- [tier1严格校验](openspec-tier1.json) / [log](openspec-tier1.log)、[tier2严格校验](openspec-tier2.json) / [log](openspec-tier2.log)：两个未实施change均valid。
- [render-report.py](render-report.py)：显式决策生成报告与两批完整提案，实施不得重跑改写冻结source-baseline/source-feature-map。
- [validate-intake.py](validate-intake.py) / [document-validation.json](document-validation.json)：完整覆盖/patch、链接/严格OpenSpec/85未勾任务/空实施槽、HEAD/index、所有原文件与新文件边界。
- [source-freeze.json](source-freeze.json)：两个source-baseline/source-feature-map及全部最终整PR patch哈希，供后续实施核验。
- [artifacts.json](artifacts.json)：其它最终证据SHA256。

当前基线、预期失败与隔离可行性均不代表实施完成。没有新增产品改动、版本/依赖/schema/生成代码变更、全仓漏洞审计、完整backend/frontend/race/build/browser、真实供应商调用或业务实例操作；初始用户代码和历史证据由最终范围核验独立保护。

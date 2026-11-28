#!/usr/bin/env python3
"""Render this intake only. Frozen source documents must not be rerun during implementation."""
import collections
import csv
import json
from pathlib import Path

OUT = Path(__file__).resolve().parent
ROOT = OUT.parents[2]
BASE = json.loads((OUT / 'baseline.json').read_text())
REVIEW = json.loads((OUT / 'review.json').read_text())
DECISIONS = json.loads((OUT / 'classification.json').read_text())
BY_PR = {row['candidate']: row for row in DECISIONS}
RELEASE = json.loads((OUT / 'latest-release.json').read_text())

def states(rows):
    return '/'.join(str(sum(row['states'][key] for row in rows)) for key in ('ALREADY','CLEAN','CONFLICT','NOBASE'))

def pr_label(prs):
    return '、'.join('#' + str(pr) for pr in prs)

def cluster_rows(tier):
    lines = ['| 簇 | 选定行为 | 来源整 PR | A/C/X/N |', '|---|---|---|---|']
    for item in REVIEW:
        if item['tier'] != tier:
            continue
        rows = [BY_PR['PR' + str(pr)] for pr in item['prs']]
        lines.append(f"| {item['id']} | {item['title']} | {pr_label(item['prs'])} | {states(rows)} |")
    return '\n'.join(lines)

def detail(tier):
    lines = []
    for item in REVIEW:
        if item['tier'] != tier:
            continue
        lines.extend([
            f"### {item['id']} {item['title']}（{pr_label(item['prs'])}）", '',
            f"- **依据**：{item['evidence']}",
            f"- **最小前置与实际消费者**：{item['base']}",
            f"- **Patch sites**：{item['sites']}",
            f"- **行为**：{item['behavior']}",
            f"- **验收**：{item['acceptance']}",
            f"- **边界**：{item['boundary']}", '',
        ])
    return '\n'.join(lines)

REPORT = f'''# 上游 v0.2.26 移植评估（2026-11-28）

**建议选择第一档12簇、第二档13簇，合计34个PR的选定内容；目前全部未实施。** 优先处理已有Claude Code/Codex工具调用与终态、输出用量/额度采样、AI Studio历史工具签名，以及跨重试心跳、长转发粘性归属。两个批次分别为[第一档41项未勾任务](../../openspec/changes/port-upstream-0.2.26-tier1/README.md)、[第二档44项未勾任务](../../openspec/changes/port-upstream-0.2.26-tier2/README.md)，实施验收槽为空。

官方最新正式Release为**v0.2.26，2026-11-28 08:23:08 UTC / 16:23:08上海时间发布**。完整原文、HTTP头、整PR来源、失败探针、局限与范围验证见[证据目录](./evidence-0.2.26/MANIFEST.md)。本轮为评估：新增文档/规格与隔离测试证据，保留产品工作区及历史内容；没有产品实施、提交、推送、发布、归档或业务实例操作。

## 1. 基线与完整增量

| 项目 | 冻结值 |
|---|---|
| 当前fork HEAD / 已发布版本 | `{BASE['fork_head']}` / `1.1.28` |
| HEAD tree / 初始真实index tree | `{BASE['fork_tree']}` / `{BASE['real_index_tree']}` |
| **初始实际工作区私有快照tree** | `{BASE['snapshot_tree']}`，包含启动时未提交模型广场改动 |
| Go / SQLite最大迁移 / auth快照 | `1.27.4 / 230 / 21` |
| 上次评估tag / 本次tag commit | v0.2.25 `{BASE['refs']['v0.2.25']}` → v0.2.26 `{BASE['refs']['v0.2.26']}` |
| v0.2.26 annotated tag object | `{BASE['tag_objects']['v0.2.26']}` |
| 上次已观察main / 本次main | `0f6671457132425d1b84f3d80536b53e02942424` → `{BASE['refs']['upstream/main']}` |
| 完整窗口 | **78个非merge，57个整PR+1个VERSION直接提交+1个直接revert**，无遗漏/重复覆盖 |
| 全部候选×文件状态 | **257条，A2/C158/X85/N12**；净变化201文件，+10030/-1110 |
| 四档候选 | 第一档17PR / 第二档17PR / 第三档17PR / 第四档6PR+2直接提交 |
| 新批次 | 第一档12簇41任务；第二档13簇44任务，**85项全未勾选** |
| 既有活动OpenSpec | 19份、494项完成、0项未完成；原文及实施证据保持 |
| 启动保护范围 | 9666份tracked文件、20份已有tracked修改、4份untracked（3源码+原Fast诊断） |
| tag后main | 只有`f53641e53`把上游VERSION同步到0.2.26，不作为新增产品工作 |

当前HEAD已包含历史backlog与followup两轮完成项，以及已提交的模型广场人工参考价；另有20份tracked文件修改、3份新源码及原Fast诊断。**本轮四态/基线测试针对该初始实际工作区**，不能写成干净HEAD的验收，也不能将已有模型广场计费代码混作本轮实施。私有index由实际工作区生成，真实index不动。

第一档：

{cluster_rows(1)}

第二档：

{cluster_rows(2)}

以上A/C/X/N仍按整PR候选×文件计数，混合PR只建议选定行为。完整59项决策和patch哈希见[decisions.md](./evidence-0.2.26/decisions.md)、[candidates.tsv](./evidence-0.2.26/candidates.tsv)。

## 2. 方法、最小前置与迁移编号

1. `git fetch upstream --tags --prune`后，用官方latest/最近10个Release、branches/main、`git ls-remote`交叉确认tag、main与发布时间。初次网页工具空返回；完成前已读到官方tag页的Latest标识与正文，仍以原始API/响应头和Git交叉冻结。完成前的再次核对单独保存。
2. 从v0.2.25到v0.2.26枚举全部非merge和first-parent，PR取`merge^1..merge`完整diff。直接VERSION及最终revert独立保存；覆盖集合与78个非merge严格相等。
3. 先对全部257条做reverse，再做forward，均对同一冻结私有index执行`--cached --check`，不应用产品补丁。A2全部属于**#7672撤销候选**：不能据此宣称强制checksum已完成。CLEAN不证明可编译，CONFLICT/NOBASE须逐函数找真实消费者。
4. [1763条新增调用扫描](./evidence-0.2.26/added-call-inventory.tsv)、[source测试清单](./evidence-0.2.26/source-test-inventory.tsv)、[本地声明](./evidence-0.2.26/local-base-symbols.txt)只作索引，包含标准库/第三方/测试，不冒称完整编译证明。每簇最小前置/出口在下方说明；缺requestmodel、原生智谱/CommandCode、MCP授权页等有独立[负向可达控制](./evidence-0.2.26/applicability-controls.json)。
5. 当前相关测试先真实`go test -list`再执行；76份integration文件首行单列，其中53份带postgres约束，不能当SQLite覆盖。当前定向测试包含真实SQLite/Ent/固定quota/dedup控制，不能由通过数推导完整生产接受。
6. 缺陷探针仅增加虚拟test文件；前端只短暂增加独立测试文件，finally删除。资源候选仅把#9080单个干净diff应用于临时私有index，候选文件通过Go overlay可见，未写入产品。其编译与构造器benchmark属于**隔离可行性**。
7. tag窗口没有go.mod/go.sum、前端manifest/lock或migrations净变化。保留SQLite230/auth21、Go1.27.4、Ent/Wire、用户固定窗口、独立账号成本与Fast；不递增迁移、不摘取上游VERSION。本轮没有新的全仓安全审计，旧audit数字不能充作当前结果。

采集器初次复用的未锚定正则将`Revert "Merge pull request #7672..."`误当第二次合并，并覆盖同名patch。原始错误库存保留于[collection-initial](./evidence-0.2.26/collection-initial/baseline.json)，最终改为`^Merge pull request`后完整重跑，revert使用独立9494105c7候选；详细说明见[collection-note.json](./evidence-0.2.26/collection-note.json)。初始库存不作为最终来源。

## 3. 第一档：已确认且可小范围修复

{detail(1)}
## 4. 第二档：值得移植，需组合状态/资源/前端验收

{detail(2)}
## 5. 按需、排除与旧轮遗留

### 5.1 本版未选内容

| 范围 | 当前判断与成本 |
|---|---|
| #9099渠道实际响应模型、#9094人工图片能力、#9093 raw reasoning_content | 第三档；新增显式合同/覆盖层/开关，现有桥接修复不依赖。显示模型与计费模型须分开核验，并协调当前未提交模型广场代码。 |
| #8355 K3.1 Pro | 第三档新型号/路由/参考价；使用已有Kimi映射不自动授权新型号和计价。来源价卡不是本轮独立官方价格验证。 |
| #9076思考摘要、#9064账号错误趋势、#8245 Antigravity本地统计 | 第三档；前者配置默认不变，后两者新增展示。#9064的ANY/pq.Array/TO_CHAR需SQLite适配和读取成本测量，不能因Ops已存在而照抄PG。 |
| #9069/#9118代理账号数、#9088出口IP/检测时间、#9042用户名列/导出 | 第三档新展示；读取归属/失败保留旧计数服务于该新功能，不是现有修复所需前置。 |
| #9117上游图片安全拒绝留证 | 第三档新风险证据类型，仅留证/不封禁/不发邮件；与F04已有URL图片审核提取独立。 |
| #9005/#8596/#8756/#8839/#8843测试夹具维护 | 第三档；子进程alloc、Grok私有缓存/并发、TTFT/keepalive/deadline确定性。现有对应测试独立列出并执行；其结果不等于新产品修复，必要最小fixture另行评估。 |
| #9046原生智谱、#9084 CommandCode、#9027 MCP授权页 | 第四档，源码实际消费者缺失。普通OpenAI API Key自定义地址不等于本地拥有这些原生平台/授权页。 |
| #9085 OpenCode规范UA、#8705大请求优化 | 第四档，逐函数缺基座：本地同名OpenCode文件仅转发调用者session header；没有来源UA规范化、body缓存/JSON hint、requestmodel候选扫描或压缩重排。不能导入未选框架制造优化对象。 |
| #7672与9494105c7 | 第四档来源已撤销，tag与前版更新器源码净diff=0。不能把Release写成已强制checksum；本地原可选校验合同也没有因本轮改变。 |
| 支付与上游VERSION | 支付/充值/退款/付费订阅购买续费及专属依赖/迁移始终排除；不做无关删除。fork保留自身1.1.x版本。 |

### 5.2 历史遗留的当前状态

以下按当前消费者重述；历史报告的未实施/缺基座措辞保留其当时时点，不能覆盖后续实际完成状态。

| 旧范围 | 当前状态与仍保留的边界 |
|---|---|
| 历史backlog #7001/#6929 | 89060f532已完成11任务，Token全模型/平台与native Gemini200错误Ops/SLA已有；F06仅修后续空metadata用量，不重开旧工作。 |
| 历史followup | cf02799e8完成27任务、21份最终源/测试哈希本轮全匹配；非GPT生成身份、S3密文沿用、属性清空/字符串、编辑/step-up/FileReader/模板会话归属已有。S09是新来源的已有GPT模板维护。 |
| v0.2.25两档 | 9fe9ef3d6完成17任务并随v1.1.28发布；凭据/host脱敏、标准字段/原body规则、compact防重/有序及Gorilla已在。F09不得恢复来源固定序号；Gorilla历史CONNECT fixture失败/归因保留。 |
| #9052身份变量、#9008名称备注同步 | 仍第三档：静态头覆写不等于新增身份变量/WS分桶；名称同步需SQLite CAS/outbox。小基座已实测不代表选择该能力，来源仅服务新写入者的文本校验不单开缺陷。 |
| v0.2.24两档 | 25簇89任务已完成；全入口重复字段/WS、旋转token保存、映射选号、管理编辑、schema/快照、加权TPS等不重开。S02/S03为其后续并发/请求归属缺口。 |
| v0.2.24按需尾项 | #8794 compaction5m策略、#8801 Exa、#8803来源块、#8804完整ToolSearch、#8900费用估算、#8902刷新提示、#8976复制模型ID、Grok3→5图仍按用途。F02只兼容已有历史对象arguments，不授权完整ToolSearch。 |
| v0.2.23两档、GPT6.2、#8748/#6188 | 70/76/12/12任务已完成，SQLite230/requested与effective effort/Fast在基线。Pro200/500放行、分组强制/渠道Ultra Fast仍按需；S09不改变已冻结价卡或倍率时间。 |
| v0.2.22–23模型/缓存 | Fable/Mythos完整目录、Carbon/Hydrogen/Qwen、Vertex us/eu、ping=0仍按用途；30m/12h独立缓存桶需要schema。已有Fable读数/冷却局部消费者不等于已选目录。 |
| v0.2.22–23性能 | #8816账务lane/PGbatch、#8833合并加载/last_used/stale grace需SQLite原子性、dedup和真实负载收益；#8693 PG rollup无消费者。S07仅已存在的审核队列，不带入上述架构。 |
| v0.2.21/v0.2.20/Fast/TPS/Terra/Grok | 已选两档、覆盖索引、auth21、完整Fast与窗口TPS/Grok诊断/Terra都已完成。#7129序号合同已核销，不重复Fast/TPS/Grok诊断；#8389 MCP、#8319/#8476受限admin Key、#8504邮箱黑名单仍按需。 |
| v0.2.20图片/额度/导出/性能 | #8462尺寸路由、#8557 Image2.6、#8543/#8521新冷却策略、#8522 quota-summary、#8380/#8495导出默认按需；完整ojson/COW、transcript/Voice/cache CRUD和原生Kimi仍不整包采用。保留64MiB，拒绝动态最低1GiB预算。 |
| v0.2.19/v0.2.18维护与个人能力 | 两档、Terra及已选个人功能已完成；#8319、#8323真实图片张数、#8348 50MiB上传、#8287同号重试配置、#8395更广目录仍按需。#8269轻量quota读取/#8251完整COW仍需实际收益，不能重复沿用未量化缺基座标签。 |
| v0.2.16/0.2.12/0.2.11 | 主体与已选补充完成；Haiku5.5、group i18n、TypeSafe、原生Claude重置管理/风控白名单/Key新限制按需或缺平台。Ultrafast已完成，不能继续列未实施。 |
| v0.2.9/0.2.5 | 已选两档及SQLite227/固定窗口已完成；完整model_allowlist/pinned/live、原生OpenCode/CommandCode/Kimi、plugins/视频/多实例备份、#6960/#7049抢占/exec_scope/queue-wake仍按用途；WS倍率1.0保留已批准选择。 |
| v0.2.4/0.2.0与更早 | 主体及128项尾项已完成；动态长上下文档位、独立effort倍率、usage compaction、峰谷/重置锚点仍按需或需schema；Grok429/Realtime/抢占按用途，单节点不需要跨节点Redis租约。 |

本轮没有将这些旧按需项静默升档。新增缺口均追到当前实际消费者；来源小helper或已有字段不等于授权整套能力。旧19份活动变更/494已完成任务、冻结来源/历史基线及原Fast诊断保持。

## 6. 已具备、缺基座与来源反例

- #9125的透传message_start用量本地已经正确，只有通用parser失败；不能因整文件CLEAN/CONFLICT就宣称两条路径都缺失。
- #8217本地已有更完整防重/共享序号，但缺model且还缺来源原已存在created_at；F09明确限定最小必填时间前置，不还原旧序号。
- #8705的三个优化消费者逐个缺失；S07审核队列却确有100000×280字节预分配，不能把两种“省内存”按标题一起采用或一起排除。
- #8355是新型号与参考价选择；F10修的是已存在DeepSeek映射默认effort，无需引入新平台。#9132也只服务已能配置的AI Studio Chat端点，共用出站点无需原生Gemini新平台。
- #9107只改已支持型号的指令字段；[JSON差异](./evidence-0.2.26/codex-metadata-diff.json)没有价格/上下文/effort字段变更，不覆盖本地额外模型资格与历史非GPT身份补齐。
- #7672被最终直接revert，完整PR在历史中存在不代表该功能留在Release。tag后main也只同步VERSION，不能把它再列成产品批次。

## 7. 建议落地顺序

1. F01–F05、F08/F09/F12：现有Codex/Claude工具历史、并行流/截断、URL图片、原生部分用量与额度采样。先保留失败与正常对照，确认事件名/部分输出计费这两个可见变化。
2. S03/S04/S02：纯心跳多号重试、模型能力本地失败换号、成功尾写粘性CAS；串真实HTTP/SSE/WS与Redis/miniredis及并发归属，确保不重算用量。
3. F07/F11与S05/S06：既有Antigravity/Gemini客户端、最终reset/配额耗尽和不可达恢复；按账号/模型/请求作用域分别验证，记录全池耗尽从429到503/502的可见边界。
4. F06/F10、S08/S09：已有模型/usage明细/模板维护；保留价格、requested/effective effort、Fast、cache互斥和用户费/账号成本独立性。
5. S07独立资源批次，再做S10–S13日常界面/首次登录维护；现有工作区模型广场代码先确认归属，逐处适配。完成两档组合门禁后才勾任务、填实际SHA/哈希；发布/归档/部署不在评估内。

## 8. 本轮实际验证及局限

| 检查 | 实际结果与边界 |
|---|---|
| 官方来源/Git | latest与最近Release列表确认v0.2.26；main API与Git相同；57整PR+2直接候选严格覆盖78非merge，257条先反后正。 |
| 当前backend基线 | 6包`go test -list`后定向执行，**1798顶层 / 3625含子例通过，0跳过**；含既有SQLite/Ent/配额/dedup/成本控制。不是全仓unit/race验收。 |
| 当前frontend基线 | **6文件65测试通过**，包含当前未提交UsageTable；保留pnpm11提示、现有Browserslist提示。 |
| 首组及最终backend探针 | 四包仅增加虚拟测试，最终**21个目标顶层失败 / 11个控制或观察顶层通过**，含子例26失败/12通过；无编译失败或panic。首组源码/log另存。 |
| AI Studio补充 | 实际共用出站点捕获合成HTTP请求；**1个目标顶层失败 / 2个控制顶层通过**（含子例1失败/4通过），无真实Google请求。 |
| frontend探针 | **4个目标失败**，31项被`-t`过滤而未执行，不是产品skip；源码与删除清单保存。Ops首组phase=request与目标源分支不同，修正为phase=upstream/provider后再次失败，原始观察另存。 |
| 审核队列成本 | GOMAXPROCS=1，nil-repo构造器三轮8x：当前**28000800B/op / 6allocs**，隔离来源单文件候选**608B/op / 5allocs**；只证明空闲预分配收益，不是吞吐、worker关停/race或1C1G生产容量。 |
| 旧实施状态 | 历史followup21份最终文件哈希匹配；旧19活动change/494任务保持。本轮产品保护按初始工作区SHA256，不能要求用户已修改的计费文件等于更旧验收版本。 |
| 文档与保护 | 两份新批次完整、41/44任务全未勾、实施槽为空；最终严格OpenSpec、链接、source-baseline/patch哈希、HEAD/index与9666原tracked/4初始untracked保护见document-validation.json。 |

五组仅测试PR当前**98顶层/213含子例通过、0跳过**，另有[选择清单](./evidence-0.2.26/fixture-test-selection.json)、真实test-list与[执行结果](./evidence-0.2.26/fixture-controls.json)，与上述基线可能重叠，不能简单相加计总数。

本轮没有新的全量backend/frontend门禁、race、embed、typecheck/lint/build、浏览器/真实供应商/业务实例或全仓漏洞审计。S01/S02/S05/S11等仍有静态可达证据和未来验收要求，不能把其它探针的失败数量当每一簇的完整动态复现。所有新增提案均未实施；隔离source候选的编译与benchmark不等于移植完成。

## 9. 本轮通用教训

- first-parent标题的`Revert "Merge pull request..."`不能用未锚定正则当成PR；必须保留直接revert并按最终tag核销净内容。
- baseline要冻结实际dirty工作区；已有未提交定价与UI代码既要参与本轮测试，又不能被冒认为本轮产品实施。
- 同名文件不证明同名消费者存在；requestmodel、压缩重排和OpenCode body hint须逐函数核验，审核队列则按真实对象大小量测。
- 流式工具的id/index/序号、终态事件名、跨实例心跳累计和部分用量是不同合同；单个快乐路径测试通过不能互相替代。
- 源码局部已修不等于整簇缺陷消失，整簇缺失也不等于所有路径都缺：本地透传输出用量、compact防重/序号均需保留更完整实现。
- 先验证fixture分支条件再引用失败；请求详情phase=request的观察不能证明phase=upstream/provider的源缺陷。
- 空闲构造器少28MB不代表完整生产省28MB；worker增长、FIFO、阈值、关闭/race和1C1G负载仍需分开验收。
'''
(ROOT / 'docs/upstream-sync/PORTING-0.2.26.md').write_text(REPORT)

for tier in (1, 2):
    items = [item for item in REVIEW if item['tier'] == tier]
    directory = ROOT / f'openspec/changes/port-upstream-0.2.26-tier{tier}'
    directory.mkdir(exist_ok=True)
    task_count = len(items) * 3 + 5
    selected_prs = sorted({pr for item in items for pr in item['prs']})
    rel_report = '../../../docs/upstream-sync/PORTING-0.2.26.md'
    rel_evidence = '../../../docs/upstream-sync/evidence-0.2.26'
    titles = '；'.join(item['id'] + ' ' + item['title'] for item in items)
    table = ['| 簇 | 行为 | 来源 |', '|---|---|---|']
    for item in items:
        table.append(f"| {item['id']} | {item['title']} | {pr_label(item['prs'])} |")
    (directory/'README.md').write_text(f'''# v0.2.26 第{tier}档：已有路径维护

**状态：仅提案，未实施。** {len(items)}簇、{len(selected_prs)}整PR的选定内容、{task_count}项任务全部未勾选；[verification](verification.md)的实际实施证据为空。

[评估与唯一patch sites]({rel_report}) / [完整来源证据]({rel_evidence}/MANIFEST.md) / [proposal](proposal.md) / [冻结source-baseline](source-baseline.md) / [source-feature-map](source-feature-map.md) / [design](design.md) / [tasks](tasks.md)。

{chr(10).join(table)}

当前评估基于`{BASE['fork_head']}`及启动实际dirty工作区私有tree`{BASE['snapshot_tree']}`，VERSION1.1.28/Go1.27.4/SQLite230/auth21。当前基线测试、期望失败探针与隔离可行性放在评估证据，不当作本批实施验收。未来实施记录真实起点，不能回写来源SHA/patch哈希。

保留已有19份活动变更/494已完成任务、冻结历史、模型广场未提交代码与原Fast诊断；支付、新按需型号/平台/展示策略、版本发布/归档/实例操作不在本批范围。
''')
    (directory/'proposal.md').write_text(f'''# Why

当前已有网关/单节点管理消费者存在可达缺口；完整依据和失败控制见[本轮评估]({rel_report})。本批选择：{titles}。第{tier}档的判定不意味着整PR全部行为都获选。

# What Changes

仅维护下列已有合同，逐簇行为和场景在specs中定义，patch sites只在评估文档。新增{task_count}项实施任务保持未勾选，尚未写入产品。

{chr(10).join(table)}

# Impact

保留SQLite-only/miniredis/simple、固定quota窗口、usage dedup、独立用户费/账号成本、Fast与requested/effective日志，保持VERSION1.1.28、Go1.27.4、SQLite230/auth21、依赖及既有64MiB/40MiB/8MiB/120s默认。按实际影响执行backend/前端、HTTP/SSE/WS/SQLite/miniredis与race/浏览器验收。

# Non-goals

第三/第四档未获选功能、支付、K3.1 Pro等新型号/价卡、人工图片能力声明、渠道实际模型显示、raw reasoning新开关、图片安全留证、新统计/代理展示、完整COW/requestmodel/抢占/跨节点架构、上游VERSION、发布/推送/归档或业务实例操作均不在本批范围。
''')
    source = [
        '# Source Baseline（冻结，实施不得回写）', '',
        '日期2026-11-28；这是评估来源，不是实际实施起点。', '',
        '| 项目 | 冻结值 |', '|---|---|',
        f"| fork HEAD / tree | `{BASE['fork_head']}` / `{BASE['fork_tree']}` |",
        f"| real index / 初始实际工作区private tree | `{BASE['real_index_tree']}` / `{BASE['snapshot_tree']}` |",
        '| VERSION / Go / SQLite / auth snapshot | `1.1.28 / 1.27.4 / 230 / 21` |',
        f"| 来源tag commit / tag object | `{BASE['refs']['v0.2.26']}` / `{BASE['tag_objects']['v0.2.26']}` |",
        f"| 上次tag / 本次upstream main | `{BASE['refs']['v0.2.25']}` / `{BASE['refs']['upstream/main']}` |",
        '| 全库存 | 78非merge，57整PR+VERSION+直接revert；257文件态A2/C158/X85/N12，全部先反后正 |',
        '| 初始保护 | 9666 tracked、20已有tracked修改、4 untracked；19活动change/494完成任务 |', '',
        '| 本批完整PR | merge / first parent | 完整patch SHA256 |', '|---|---|---|',
    ]
    for pr in selected_prs:
        row = BY_PR['PR'+str(pr)]
        source.append(f"| #{pr} | `{row['sha']}` / `{row['parent1']}` | `{row['patch_sha256']}` |")
    source += ['', f'完整patch见[来源目录]({rel_evidence}/patches)，全部候选见[candidates.tsv]({rel_evidence}/candidates.tsv)。整PR只定义审查范围，选定内容以source-feature-map为准；CLEAN不证明可编译，隔离候选不等于已经实施。']
    (directory/'source-baseline.md').write_text('\n'.join(source)+'\n')
    mapping = ['# Source Feature Map', '', '只选择下述行为；来源冻结，实施过程不得回写来源版本或整PR哈希。', '', '| 簇 / 完整PR | 选定行为 | 边界与未选内容 | 验收合同 |', '|---|---|---|---|']
    for item in items:
        mapping.append(f"| {item['id']} / {pr_label(item['prs'])} | {item['behavior']} | {item['boundary']} | {item['acceptance']} |")
    (directory/'source-feature-map.md').write_text('\n'.join(mapping)+'\n')
    design = ['# Context', '', f'实际评估HEAD `{BASE["fork_head"]}`已有19活动变更/494完成任务和未提交模型广场工作。当前提案未实施；新{task_count}项任务全未完成，实际实施起点另填verification。', '', '# Decisions', '']
    for item in items:
        design += [f"## {item['id']} {item['title']}", '', item['behavior'], '', item['boundary'], '']
    design += [
        '# Resource and Data Boundaries', '',
        '保持SQLite-only/miniredis/simple、固定quota与usage dedup、独立用户费/账号成本、Fast和requested/effective effort。保留64MiB请求内存、40MiB SSE行、8MiB暂存、120s idle及现有资源阈值；不引入来源更大动态预算。新增状态应明确请求/账号/模型/会话归属。', '',
        '# Source Adaptation', '',
        '当前本地有更完整的严格JSON入口、签名thinking、透传用量及compact防重/共享序号。逐行为适配，不能整文件覆盖；不能把缺平台的新helper作为现有修复前置。来源未选字段/开关/平台不跟随引入。', '',
        '# Verification', '',
        '实施前重放目标失败与正常对照；实施后按簇场景执行真实协议/SQLite/miniredis/并发或浏览器验证，保存初始失败、修正失败、通过及最终源码哈希。当前intake数据不是实施验收，函数benchmark不是生产容量。只有实际完成后才勾任务；历史来源和基线保持。',
    ]
    (directory/'design.md').write_text('\n'.join(design)+'\n')
    tasks = ['# Tasks（未实施）', '', '## 1. 冻结真实实施起点', '', '- [ ] 1.1 核对真实HEAD/dirty工作区、来源与旧任务/历史保护，保存实施初始哈希；不回写source-baseline。', '']
    for number, item in enumerate(items, 2):
        tasks += [f"## {number}. {item['id']} {item['title']}", '',
            f"- [ ] {number}.1 在实际实施基线重放目标与正常对照，确认本地消费者及当前行为。",
            f"- [ ] {number}.2 实现本簇行为并守住source-feature-map边界：{item['behavior']}",
            f"- [ ] {number}.3 完成场景验收并保存真实失败/通过证据：{item['acceptance']}", '']
    number = len(items)+2
    tasks += [f'## {number}. 组合验收与记录', '',
        f'- [ ] {number}.1 完成backend unit/build/lint、相关race、实际HTTP/SSE/WS、SQLite/miniredis及固定quota/dedup/独立成本组合控制。',
        f'- [ ] {number}.2 按前端实际影响完成unit/typecheck/lint:check/build及桌面/移动浏览器；记录明确N/A依据。',
        f'- [ ] {number}.3 核对VERSION/依赖/schema/Ent/Wire/资源默认及旧19变更494任务/冻结历史/初始用户修改保护。',
        f'- [ ] {number}.4 完成严格OpenSpec、verification中的真实实施SHA/命令/计数/失败边界与最终文件哈希，仅在工作实际完成后勾选。',
    ]
    assert sum(line.startswith('- [ ]') for line in tasks)==task_count
    (directory/'tasks.md').write_text('\n'.join(tasks)+'\n')
    verify = ['# Verification（未实施，证据槽为空）', '', '本文件仅供将来的实际实施验收填写。当前基线、目标失败和隔离可行性位于intake证据，不填入以下完成槽。', '', '| 字段 | 实际证据 |', '|---|---|', '| 实际实施起点HEAD / dirty快照 | |', '| 最终实现SHA / 最终源与测试哈希 | |', '| backend unit/build/lint与相关race | |', '| 实际HTTP/SSE/WS/SQLite/miniredis | |', '| 固定quota/dedup/独立用户费与账号成本 | |', '| frontend unit/typecheck/lint/build | |', '| 桌面/移动浏览器或明确N/A依据 | |', '| VERSION/schema/依赖/生成代码/资源默认保护 | |', '| 旧19活动变更/494任务与初始工作区保护 | |', '| 原始失败、过程失败与最终通过的区别 | |', '', '| 簇 | 实际验收与证据 |', '|---|---|']
    verify += [f"| {item['id']} {item['title']} | |" for item in items]
    (directory/'verification.md').write_text('\n'.join(verify)+'\n')
    for capability in sorted({item['capability'] for item in items}):
        spec = directory/'specs'/capability/'spec.md'
        spec.parent.mkdir(parents=True, exist_ok=True)
        lines = ['## ADDED Requirements', '']
        for item in items:
            if item['capability'] != capability:
                continue
            lines += [f"### Requirement: v0.2.26 {item['id']} {item['title']}", '', item['behavior'], '',
                f"#### Scenario: {item['id']} 现有消费者触发目标行为", '',
                '- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化',
                '- **THEN** ' + item['behavior'], '',
                f"#### Scenario: {item['id']} 边界与正常对照保持", '',
                '- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界',
                '- **THEN** ' + item['acceptance'],
                '- **AND** ' + item['boundary'], '']
        spec.write_text('\n'.join(lines))

print(json.dumps({'report':'docs/upstream-sync/PORTING-0.2.26.md','tier1_clusters':12,'tier1_unchecked':41,'tier2_clusters':13,'tier2_unchecked':44,'product_implementation':False},ensure_ascii=False))

# v0.2.29 适配与复验说明

起点 `e9c3fd9e8f615c4cf3859eaef9378524619fb839` / VERSION1.1.31，产品起点干净，保留上一轮评审未提交的文档、冻结来源及两份提案。实现 F01、S01、S02、S03，未包含 #7924 自动用卡或 #9367 自定义中转计费开关。

- 以冻结 #9376 / #9330 整 PR 为来源。初始三方文本合并产生大量相邻基座冲突，未作为最终产品采用；恢复本任务自己的初始产品文件后，逐 hunk 移植并修复 local 入口差异。原始 apply 日志和 rejected hunks 保留用于追溯。没有 git merge 上游分支。
- 本地 GPT-6.2/6.1 目录和价格代码结构不同，保留原实现后补 Astra；目录优先级调整为 Astra1、6.2 Sol2、6.2 Astra3、6.1 Terra4、6.1 Sol5。既有 6.2 priority 断言对应更新，其他能力继续验证。
- 未引入上游未选的协议路由框架、mapping-deny 新配置、ForceOpenAIUltrafast 或 SupportsThinking 扩展。源测试这些分支不适用于 fork，改为现有分组 ceiling deny/降档和已声明 tier 的行为验证。组合组 WS 按所选 OpenAI 账号继承 group 策略，Grok 对照不继承。
- 原生 Responses 对最终映射后的 Astra 先验证 none/minimal，再执行旧 none 过滤，防止公开 alias 的 none 被提前删除。组策略仍按既有转换后执行；映射后的 persistent ceiling 检查不再重复应用 mappings。已提交响应的拒绝只输出一次合法失败。
- 通用 max 原样保留，只对明确旧 GPT-5～5.5 型号/已知后缀转 xhigh。最初套用源 normalizer 也改变了本地 minimal 的日志规则；完整回归发现后恢复原规则，仅保留选定 max 行为。DeepSeek 显式 max 的旧 xhigh 断言按新合同更新，正常 disabled/omitted 路径保持。
- 冷却不能只加入源 8 行：本地 canonical helper 没有按实际 Forward 归一化。引入源的必要 resolver 逻辑并让 Forward 同用它，处理 raw Chat 优先、API 透传、普通/compact 映射与日期快照。旧映射键继续参与冷却读取。
- #9330 源夹具浅拷贝 backup 账号会共享本地原位更新的 Extra，导致备用号一起冷却；夹具改为独立 Extra。最终测试用真实 TCP 上游返回 503、SSE/buffered overload，验证下一次选号；OAuth 地址仅在测试传输适配器里重定向至本地。另由实际 Ent/SQLite 仓库验证冷却持久化重载、其他模型与过期恢复。
- Astra 12h 缓存写入需要必要内部前置。新增请求内 30m/12h usage 字段和受校验的 TTL parser，保持数据库 aggregate token 与成本列不变。只接受上游完整、非负整数且和等于聚合写入 token 的明细，缺失/部分/不一致则使用聚合价。HTTP、SSE、WS、账单和独立账号成本均传递明细。WS relay 同时保留 per-turn 和连接 aggregate，防止只记录连接统计而逐轮丢失 TTL。无 schema、Ent 数据模型或独立 TTL 展示字段扩展。
- Go1.27.5 与 x/net v0.64.0 带动8项 go.mod 版本升级；完整 MVS 还带动 x/tools 的 x/telemetry，共9模块。其他模块版本保持，Ent 与 Wire 实际重生成无差异，lint2.14.0 用 Go1.27.5 重建。
- 集成失败的一轮不是产品断言失败：Docker 事件显示并行 integration 包的多个 Redis 容器具有同一 testcontainers session ID，并在 repository 测试运行期间被终止。串行 `go test -p=1 -tags=integration` 验证该生命周期假设，不修改产品或测试 harness。原连接拒绝日志和生命周期事件另存。
- 单核运行先在开发机编译测试二进制，再在 package 工作目录以 GOMAXPROCS=1/GOMEMLIMIT=1GiB 执行。初次直接运行二进制的工作目录不正确，导致资源文件找不到，原记录保留。Go 内存参数是软限制，此检查不代表生产容量或 1GiB 总 RSS 保证。

版本仍1.1.31，SQLite230/auth21，64MiB 请求体预算、40MiB SSE、8MiB staging、120s 默认及 WS 回放32MiB/128MiB保持。未 commit/push/tag/release/archive/部署，未读取或操作业务账号。

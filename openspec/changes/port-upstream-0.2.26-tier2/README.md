# v0.2.26 第2档：已有路径维护

**状态：产品改动已实施，验收 44/44。** [实际验证](verification.md)。

[评估与唯一patch sites](../../../docs/upstream-sync/PORTING-0.2.26.md) / [完整来源证据](../../../docs/upstream-sync/evidence-0.2.26/MANIFEST.md) / [proposal](proposal.md) / [冻结source-baseline](source-baseline.md) / [source-feature-map](source-feature-map.md) / [design](design.md) / [tasks](tasks.md)。

| 簇 | 行为 | 来源 |
|---|---|---|
| S01 | 跨流片段恢复真实工具名 | #9012 |
| S02 | 粘性会话终值原子写回 | #9004 |
| S03 | 跨 failover 的请求级心跳计数 | #9081 |
| S04 | Sol/Terra 工具能力不匹配时换号 | #8295 |
| S05 | Antigravity 最终 reset 与配额耗尽换号 | #8987、#9127 |
| S06 | 传输不可达与代理认证分开冷却 | #9034 |
| S07 | 内容审核队列按需保留内存 | #9080 |
| S08 | Claude 桥接保留 reasoning token 明细 | #9049 |
| S09 | 已有 Codex 型号的基础提示维护 | #9107 |
| S10 | 已有账号配额刷新与精度 | #8860、#8244、#8254 |
| S11 | 现有提示浮层视口与滚动定位 | #9087、#8704 |
| S12 | 第三方首次建号的邮箱验证码 | #9126 |
| S13 | 已有 Ops 错误详情的请求者展示 | #8995 |

当前评估基于`04aa2cb7c704ad16a7b8c7232812e043ae7fc133`及启动实际dirty工作区私有tree`8ce443b3c34f1c63979fde9f264b098a971b6861`，VERSION1.1.28/Go1.27.4/SQLite230/auth21。当前基线测试、期望失败探针与隔离可行性放在评估证据，不当作本批实施验收。未来实施记录真实起点，不能回写来源SHA/patch哈希。

保留已有19份活动变更/494已完成任务、冻结历史、模型广场未提交代码与原Fast诊断；支付、新按需型号/平台/展示策略、版本发布/归档/实例操作不在本批范围。

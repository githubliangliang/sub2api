# v0.2.26 第1档：已有路径维护

**状态：产品改动已实施，验收 41/41。** [实际验证](verification.md)。

[评估与唯一patch sites](../../../docs/upstream-sync/PORTING-0.2.26.md) / [完整来源证据](../../../docs/upstream-sync/evidence-0.2.26/MANIFEST.md) / [proposal](proposal.md) / [冻结source-baseline](source-baseline.md) / [source-feature-map](source-feature-map.md) / [design](design.md) / [tasks](tasks.md)。

| 簇 | 行为 | 来源 |
|---|---|---|
| F01 | Codex 独立终端上下文 | #8994 |
| F02 | Responses 历史参数与 assistant commentary | #9129、#9130 |
| F03 | 无 index 并行工具与截断终态 | #9131、#9124 |
| F04 | Anthropic URL 图片转换及审核提取 | #8312、#9121 |
| F05 | 原生 Claude 起始输出用量 | #9125 |
| F06 | Gemini 空 metadata 不抹除用量 | #9060 |
| F07 | Antigravity 既有 Claude 转换完整性 | #9079、#9105、#8246 |
| F08 | Claude OAuth 两个桥接入口的额度采样 | #9115 |
| F09 | compact 失败事件的模型与必填时间 | #8217 |
| F10 | 已有 DeepSeek 映射的默认 effort | #9095 |
| F11 | 旧 Gemini JavaScript 客户端心跳兼容 | #9001 |
| F12 | AI Studio 历史工具调用的 thought signature | #9132 |

当前评估基于`04aa2cb7c704ad16a7b8c7232812e043ae7fc133`及启动实际dirty工作区私有tree`8ce443b3c34f1c63979fde9f264b098a971b6861`，VERSION1.1.28/Go1.27.4/SQLite230/auth21。当前基线测试、期望失败探针与隔离可行性放在评估证据，不当作本批实施验收。未来实施记录真实起点，不能回写来源SHA/patch哈希。

保留已有19份活动变更/494已完成任务、冻结历史、模型广场未提交代码与原Fast诊断；支付、新按需型号/平台/展示策略、版本发布/归档/实例操作不在本批范围。

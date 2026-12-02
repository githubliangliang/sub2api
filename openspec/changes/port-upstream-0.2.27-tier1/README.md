# v0.2.27 第1档：已有路径小范围维护

**状态：产品改动已实施，验收 41/41。** [实际验证](verification.md)。

[评估与唯一 patch sites](../../../docs/upstream-sync/PORTING-0.2.27.md) / [完整来源证据](../../../docs/upstream-sync/evidence-0.2.27/MANIFEST.md) / [proposal](proposal.md) / [冻结 source-baseline](source-baseline.md) / [source-feature-map](source-feature-map.md) / [design](design.md) / [tasks](tasks.md)。

| 簇 | 行为 | 来源 |
|---|---|---|
| F01 | Codex 任意 agent 命名空间独立上下文归一化 | #9152、#9194 |
| F02 | Codex WS 入站字符串 input 归一化为列表 | #9173 |
| F03 | Responses 转 Anthropic 时确保 max_tokens 大于 thinking 预算 | #9140 |
| F04 | 客户端可见 failed/error 事件剥离 misalignment 安全审查详情 | #9147 |
| F05 | Grok OAuth 调度元数据投影保留 subscription_tier | #9073 |
| F06 | Codex 独立搜索 alpha/search 的 API Key 400 换号 | #9149 |
| F07 | 联网搜索模拟 Tavily Bearer 鉴权与管理端测试错误透传 | #9137、#9138 |
| F08 | Gemini Vertex 工具参数 Schema 白名单与约束降级 | #9167 |
| F09 | Antigravity 渠道定价同步补齐映射 Gemini 模型 | #9160 |
| F10 | 生成的 Codex config.toml 移除上游已废弃配置项 | #9171 |
| F11 | Antigravity Refresh Token 批量导入保留已有额外选项 | #9150 |
| F12 | 管理端用量 Excel 导出补齐图片费用明细并保持数值类型 | #9176 |

当前评估基于干净基线 `2957b1d670c0d8fbe323fd90e6b685d5b685449f`（tree `d5130d9635f3cd9b64c7a68115d1d7e48c54122e`），VERSION `1.1.29` / Go `1.27.4` / SQLite `230` / auth `21`。评估期基线测试、期望失败探针与依赖可行性均保存于评估证据目录，不当作本批实施验收。未来实施须另行记录真实起点，不得回写来源 SHA 或整 PR 哈希。

保留已有 21 份活动变更 / 579 已完成任务、v0.2.26 全部实现及冻结历史；支付、第三/第四档未选能力、tag 后 PR #9162、版本发布/归档或业务实例操作均不在本批范围。

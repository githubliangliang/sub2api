# v0.2.27 第2档：弹性、资源、前端竞态与安全依赖维护

**状态：产品改动已实施，验收 32/32。** [实际验证](verification.md)。

[评估与唯一 patch sites](../../../docs/upstream-sync/PORTING-0.2.27.md) / [完整来源证据](../../../docs/upstream-sync/evidence-0.2.27/MANIFEST.md) / [proposal](proposal.md) / [冻结 source-baseline](source-baseline.md) / [source-feature-map](source-feature-map.md) / [design](design.md) / [tasks](tasks.md)。

| 簇 | 行为 | 来源 |
|---|---|---|
| S01 | OpenAI 上游出字前 HTTP/2 连接重置同账号重试一次 | #9198 |
| S02 | Codex /models ETag 与 WS codex.response.metadata 对齐 | #9199 |
| S03 | WS HTTP 桥接回放历史内存上限与 1013 保护 | #9203 |
| S04 | 429/503 限流与号池冷却响应返回有上限 Retry-After | #9197 |
| S05 | Antigravity 会话中途 system 通知保留原位以提升前缀缓存命中 | #9179 |
| S06 | OpenAI 手动重置额度优先消耗最早到期重置卡 | #9205 |
| S07 | 内容审核后台 Worker 优雅退出 Stop() | #9187 |
| S08 | 用户端 Keys/Usage 页面用量与错误列表竞态及不可用态修复 | #9154 |
| S09 | golang.org/x/image CVE 安全维护升级至 v0.45.0 | #9201 |

当前评估基于干净基线 `2957b1d670c0d8fbe323fd90e6b685d5b685449f`（tree `d5130d9635f3cd9b64c7a68115d1d7e48c54122e`），VERSION `1.1.29` / Go `1.27.4` / SQLite `230` / auth `21`。评估期基线测试、期望失败探针与依赖可行性均保存于评估证据目录，不当作本批实施验收。未来实施须另行记录真实起点，不得回写来源 SHA 或整 PR 哈希。

保留已有 21 份活动变更 / 579 已完成任务、v0.2.26 全部实现及冻结历史；支付、第三/第四档未选能力、tag 后 PR #9162、版本发布/归档或业务实例操作均不在本批范围。

# Why

当前已有网关与单节点管理消费者存在已确认缺口；完整依据和失败控制见[本轮评估](../../../docs/upstream-sync/PORTING-0.2.27.md)。本批选择：S01 OpenAI 上游出字前 HTTP/2 连接重置同账号重试一次；S02 Codex /models ETag 与 WS codex.response.metadata 对齐；S03 WS HTTP 桥接回放历史内存上限与 1013 保护；S04 429/503 限流与号池冷却响应返回有上限 Retry-After；S05 Antigravity 会话中途 system 通知保留原位以提升前缀缓存命中；S06 OpenAI 手动重置额度优先消耗最早到期重置卡；S07 内容审核后台 Worker 优雅退出 Stop()；S08 用户端 Keys/Usage 页面用量与错误列表竞态及不可用态修复；S09 golang.org/x/image CVE 安全维护升级至 v0.45.0。第2档判定不意味着整 PR 全部行为或缺失平台都获选。

# What Changes

仅维护下列已有合同，逐簇行为和场景在 specs 中定义，patch sites 只在评估文档。新增 32 项实施任务全部保持未勾选，尚未写入产品。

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

# Impact

保留 SQLite-only/miniredis/simple、固定 quota 窗口、usage dedup、独立用户费/账号成本、Fast、模型广场人工参考价与 requested/effective 日志；保持 VERSION 1.1.29、Go 1.27.4、SQLite 230/auth 21、Ent/Wire 及既有 64MiB/40MiB/8MiB/120s 默认（S03 进程级桥接历史上限须按 1C1G 实测核算；S09 仅升级 golang.org/x/image 至 v0.45.0，零其它模块变化；S04 新增 gateway.retry_after_max_seconds 默认 300）。按实际影响执行 backend/前端、真实 HTTP/SSE/WS/SQLite/miniredis、`-race` 与浏览器验收。

# Non-goals

第三/第四档未获选功能（#9191 排除账户/快速路径、#9190 vllm-router session ID、#9200 隐藏自动模式、#9135 创建阈值 UI、#9195 多实例写跳过、#9204 Compose 文档、#9181 缺失 Gemini 4 定价、#9211 上游发版脚本）、支付、tag 后 main 的 PR #9162、上游 VERSION、发布/推送/归档或业务实例操作均不在本批范围。

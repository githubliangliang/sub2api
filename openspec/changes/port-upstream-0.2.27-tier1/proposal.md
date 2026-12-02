# Why

当前已有网关与单节点管理消费者存在已确认缺口；完整依据和失败控制见[本轮评估](../../../docs/upstream-sync/PORTING-0.2.27.md)。本批选择：F01 Codex 任意 agent 命名空间独立上下文归一化；F02 Codex WS 入站字符串 input 归一化为列表；F03 Responses 转 Anthropic 时确保 max_tokens 大于 thinking 预算；F04 客户端可见 failed/error 事件剥离 misalignment 安全审查详情；F05 Grok OAuth 调度元数据投影保留 subscription_tier；F06 Codex 独立搜索 alpha/search 的 API Key 400 换号；F07 联网搜索模拟 Tavily Bearer 鉴权与管理端测试错误透传；F08 Gemini Vertex 工具参数 Schema 白名单与约束降级；F09 Antigravity 渠道定价同步补齐映射 Gemini 模型；F10 生成的 Codex config.toml 移除上游已废弃配置项；F11 Antigravity Refresh Token 批量导入保留已有额外选项；F12 管理端用量 Excel 导出补齐图片费用明细并保持数值类型。第1档判定不意味着整 PR 全部行为或缺失平台都获选。

# What Changes

仅维护下列已有合同，逐簇行为和场景在 specs 中定义，patch sites 只在评估文档。新增 41 项实施任务全部保持未勾选，尚未写入产品。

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

# Impact

保留 SQLite-only/miniredis/simple、固定 quota 窗口、usage dedup、独立用户费/账号成本、Fast、模型广场人工参考价与 requested/effective 日志；保持 VERSION 1.1.29、Go 1.27.4、SQLite 230/auth 21、依赖及既有 64MiB/40MiB/8MiB/120s 默认。按实际影响执行 backend/前端、真实 HTTP/SSE/WS/SQLite/miniredis、`-race` 与浏览器验收。

# Non-goals

第三/第四档未获选功能（#9191 排除账户/快速路径、#9190 vllm-router session ID、#9200 隐藏自动模式、#9135 创建阈值 UI、#9195 多实例写跳过、#9204 Compose 文档、#9181 缺失 Gemini 4 定价、#9211 上游发版脚本）、支付、tag 后 main 的 PR #9162、上游 VERSION、发布/推送/归档或业务实例操作均不在本批范围。

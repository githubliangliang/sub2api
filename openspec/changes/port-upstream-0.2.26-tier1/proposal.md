# Why

当前已有网关/单节点管理消费者存在可达缺口；完整依据和失败控制见[本轮评估](../../../docs/upstream-sync/PORTING-0.2.26.md)。本批选择：F01 Codex 独立终端上下文；F02 Responses 历史参数与 assistant commentary；F03 无 index 并行工具与截断终态；F04 Anthropic URL 图片转换及审核提取；F05 原生 Claude 起始输出用量；F06 Gemini 空 metadata 不抹除用量；F07 Antigravity 既有 Claude 转换完整性；F08 Claude OAuth 两个桥接入口的额度采样；F09 compact 失败事件的模型与必填时间；F10 已有 DeepSeek 映射的默认 effort；F11 旧 Gemini JavaScript 客户端心跳兼容；F12 AI Studio 历史工具调用的 thought signature。第1档的判定不意味着整PR全部行为都获选。

# What Changes

仅维护下列已有合同，逐簇行为和场景在specs中定义，patch sites只在评估文档。新增41项实施任务保持未勾选，尚未写入产品。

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

# Impact

保留SQLite-only/miniredis/simple、固定quota窗口、usage dedup、独立用户费/账号成本、Fast与requested/effective日志，保持VERSION1.1.28、Go1.27.4、SQLite230/auth21、依赖及既有64MiB/40MiB/8MiB/120s默认。按实际影响执行backend/前端、HTTP/SSE/WS/SQLite/miniredis与race/浏览器验收。

# Non-goals

第三/第四档未获选功能、支付、K3.1 Pro等新型号/价卡、人工图片能力声明、渠道实际模型显示、raw reasoning新开关、图片安全留证、新统计/代理展示、完整COW/requestmodel/抢占/跨节点架构、上游VERSION、发布/推送/归档或业务实例操作均不在本批范围。

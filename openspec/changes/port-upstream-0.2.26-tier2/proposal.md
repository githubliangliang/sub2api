# Why

当前已有网关/单节点管理消费者存在可达缺口；完整依据和失败控制见[本轮评估](../../../docs/upstream-sync/PORTING-0.2.26.md)。本批选择：S01 跨流片段恢复真实工具名；S02 粘性会话终值原子写回；S03 跨 failover 的请求级心跳计数；S04 Sol/Terra 工具能力不匹配时换号；S05 Antigravity 最终 reset 与配额耗尽换号；S06 传输不可达与代理认证分开冷却；S07 内容审核队列按需保留内存；S08 Claude 桥接保留 reasoning token 明细；S09 已有 Codex 型号的基础提示维护；S10 已有账号配额刷新与精度；S11 现有提示浮层视口与滚动定位；S12 第三方首次建号的邮箱验证码；S13 已有 Ops 错误详情的请求者展示。第2档的判定不意味着整PR全部行为都获选。

# What Changes

仅维护下列已有合同，逐簇行为和场景在specs中定义，patch sites只在评估文档。新增44项实施任务保持未勾选，尚未写入产品。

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

# Impact

保留SQLite-only/miniredis/simple、固定quota窗口、usage dedup、独立用户费/账号成本、Fast与requested/effective日志，保持VERSION1.1.28、Go1.27.4、SQLite230/auth21、依赖及既有64MiB/40MiB/8MiB/120s默认。按实际影响执行backend/前端、HTTP/SSE/WS/SQLite/miniredis与race/浏览器验收。

# Non-goals

第三/第四档未获选功能、支付、K3.1 Pro等新型号/价卡、人工图片能力声明、渠道实际模型显示、raw reasoning新开关、图片安全留证、新统计/代理展示、完整COW/requestmodel/抢占/跨节点架构、上游VERSION、发布/推送/归档或业务实例操作均不在本批范围。

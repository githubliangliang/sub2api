# Why

用户要求 Astra 为 P0。当前缺少模型目录/兼容/准确计价，映射冷却与 HTTP 安全维护也需要适配。

# What Changes

| 簇 | 优先级 | 来源 | 行为 |
|---|---|---|---|
| S01 | P0 | #9376 | GPT-6.3 Astra 全链路支持 |
| S02 | P1 | #9330 | 按实际转发模型执行冷却 |
| S03 | P1 | #9361 | Go 与 HTTP/2 安全维护 |

# Impact

沿用 SQLite-only/miniredis/simple mode、固定 quota 与 usage dedup。评估阶段不修改产品、版本、schema、依赖或生成代码。实施不携带自动用卡、自定义中转计费开关、支付或新平台。

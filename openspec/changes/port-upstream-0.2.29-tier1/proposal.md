# Why

当前新模型 max 被意外降档，影响显式推理强度与记录。

# What Changes

| 簇 | 优先级 | 来源 | 行为 |
|---|---|---|---|
| F01 | P1 | #9376 | 新模型与自定义模型保留 max |

# Impact

沿用 SQLite-only/miniredis/simple mode、固定 quota 与 usage dedup。评估阶段不修改产品、版本、schema、依赖或生成代码。实施不携带自动用卡、自定义中转计费开关、支付或新平台。

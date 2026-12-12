# v0.2.29 完整候选决策

来源均为整 PR 第一父差异，完整 SHA 与 patch SHA256 见 [candidates.tsv](candidates.tsv)。P0/P1 表示落地优先级，第一/第二档表示移植性质，二者独立。

| 候选 | 完整提交 | 决策 | 理由 |
|---|---|---|---|
| fa5fcab5f | `fa5fcab5f0e3f347aaed94ae038a2f7896b4932b` | 第四档 | 赞助商/上游 VERSION，与本 fork 产品无关；独立 1.1.x 保持。 |
| 87d122ded | `87d122ded648e96a74bcdb1c5ab92fabd29cc1b5` | 第四档 | 赞助商/上游 VERSION，与本 fork 产品无关；独立 1.1.x 保持。 |
| PR7924 | `741c287a78c0d70dbfeaed0c7d2ee7a84f962495` | 第三档 | 分窗口自动用卡新能力。本地只有手动重置卡，无 openai_quota_auto_reset.go/config/worker；不能将完整自动消费体系当几行前置，按需另评。属于账号 quota 运维，不归为支付。 |
| PR9330 | `06b3593160b0b7659c19fea636b19c3a8725318c` | 第二档 S02 / P1 | 前缀映射冷却探针失败、普通映射与其他模型对照通过；本地 canonical helper 尚未与实际 Forward 对齐，不能原样只取 8 行。 |
| PR9361 | `b87e267281b2be14ae63535719a7eae2e24a28b1` | 第二档 S03 / P1 | 本地 Go1.27.4/x/net 命中公告版本区间，实际 net/http 与 x/net/http2 入口存在。需要工具链、MVS、CI 和生成代码兼容验证。 |
| PR9367 | `cb0813959bfbe43702f7eaf4067589bafa0b2f4e` | 第三档 | 自定义中转忽略 default 降档为新增、默认关闭的账号计费政策，未获用户选定；Astra 正常价格/订阅支持不依赖它。若采用需完整含地址变更清理、官方地址禁用、flex 降档、批量与 CRS 验证。 |
| PR9376 | `1fbcfbedb2318a3aa16905e007e6820ac9cf5868` | 第一档 F01 / P1 + 第二档 S01 / P0 | 用户明确 Astra 必须 P0，显式选择此新增能力。整 PR 最终态包括持久推理、原生/透传/WS 校验、max 和旧模板修复；max 通用修复切为 F01，其余 Astra 在 S01。 |
| b0d971761 | `b0d97176144fddc6e860a011bb43e10397650165` | 第四档 | 赞助商/上游 VERSION，与本 fork 产品无关；独立 1.1.x 保持。 |

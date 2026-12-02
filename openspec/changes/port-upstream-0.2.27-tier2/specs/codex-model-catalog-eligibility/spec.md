## ADDED Requirements

### Requirement: v0.2.27 S02 Codex /models ETag 与 WS codex.response.metadata 对齐

网关下发的生成/加工 Codex 清单 SHALL 使用弱 ETag（W/"..."），在有界 TTL 注册表中按分组记录上游 ETag 到下发 ETag 的映射，并在 WS codex.response.metadata 中将 x-models-etag 改写为对应下发值（无映射或本地纯生成清单时移除该头）。

#### Scenario: S02 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** 网关下发的生成/加工 Codex 清单 SHALL 使用弱 ETag（W/"..."），在有界 TTL 注册表中按分组记录上游 ETag 到下发 ETag 的映射，并在 WS codex.response.metadata 中将 x-models-etag 改写为对应下发值（无映射或本地纯生成清单时移除该头）。

#### Scenario: S02 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** 强/弱/引号归一化、OAuth 与 API Key 清单、分组改写后 WS 改写命中、本地配置清单清空旧映射、未知/过期映射删除头、容量上限淘汰、反代压缩兼容、两条 WS 通道真实联调与并发 -race。
- **AND** 不引入未选的固定账号清单（openai_codex_models_pinned.go）或扩大缓存上限至 512；保持 10 分钟 TTL 与有界条目数以契合 1C1G 内存约束。

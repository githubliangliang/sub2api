# v0.2.28 候选决策

| 来源 | 整 PR / 直接提交 SHA | 档位 | 判定 |
|---|---|---|---|
| [#9162](https://github.com/Wei-Shaw/sub2api/pull/9162) | `667902572f6d8a064dd29cbdd05609acc549f7d6` | 第三档 | Simple 模式组隔离是可选行为，当前标准模式不依赖。 |
| [#9166](https://github.com/Wei-Shaw/sub2api/pull/9166) | `524e8df85021d4af3c0d666c9c54f67401d0375d` | 第二档 S10 | Vertex Claude 工具、PDF 和流协议。 |
| [#9221](https://github.com/Wei-Shaw/sub2api/pull/9221) | `db62b187dcde42e0f63f54aeed0d07a38aa00f05` | 第四档 | 查询采用 PostgreSQL LATERAL/unnest，本地 SQLite 已走 user_id/created_at 覆盖索引。 |
| [#9232](https://github.com/Wei-Shaw/sub2api/pull/9232) | `8cbd513c2774c01c59301e6c628e152a04c67d28` | 第二档 S12 | SQLite 用户用量排序和代理搜索。 |
| [#9233](https://github.com/Wei-Shaw/sub2api/pull/9233) | `38f0461163f3f714c99c6ab70b91d788f895679c` | 第二档 S11 | Antigravity 授权状态与 Retry-After。 |
| [#9222](https://github.com/Wei-Shaw/sub2api/pull/9222) | `8c3de07b8e29af79722453eb6abfec5de2e50f14` | 第二档 S09 | SSE 已出字失败归因与读线程保护。 |
| [#9219](https://github.com/Wei-Shaw/sub2api/pull/9219) | `0a30b2e5b264218e763fa19d0a1d3d5fc0ea38f1` | 第一档 F09 | 兼容端点共用上游错误策略。 |
| [#9231](https://github.com/Wei-Shaw/sub2api/pull/9231) | `e4a0116fd2909a3cb6c40457fca5c4227d0886e7` | 第三档 | 主要补排障字段，新增调用依赖多组本地缺失的模型状态常量。 |
| [#9213](https://github.com/Wei-Shaw/sub2api/pull/9213) | `ad6c1ba138ddb721bc9d3bac949bcdf4ccc84996` | 第二档 S05 | WS 消息阈值与代理读体约定。 |
| [#9239](https://github.com/Wei-Shaw/sub2api/pull/9239) | `f4b6acf2f9866a4ca1e7811100e86dea71d3281d` | 第二档 S06 | Codex WS 并发等待。 |
| [#9237](https://github.com/Wei-Shaw/sub2api/pull/9237) | `acec49eaaf30bc4d6ac5a67056b3983030cbb432` | 第一档 F10 | 池模式保持账号可调度。 |
| [#9230](https://github.com/Wei-Shaw/sub2api/pull/9230) | `4644600eb1b74d61993b6f05cae95e04013225f7` | 第二档 S07 | Codex 模型目录本地回退。 |
| [#9208](https://github.com/Wei-Shaw/sub2api/pull/9208) | `9c72aca60c67bfc4c5d74674d5de9b5d7e3b4f8c` | 第二档 S01 | Codex WS 父响应亲和与完整回放。 |
| [#9218](https://github.com/Wei-Shaw/sub2api/pull/9218) | `806534e5ca9b234d69b8e79a20173ae07c01e10e` | 第一档 F08 | 内容审查排除内联图片原始编码。 |
| [#9241](https://github.com/Wei-Shaw/sub2api/pull/9241) | `708d833d6b2e10ae3386ff1e24c6551e7737edbb` | 第三档 | 大请求路径减拷贝是性能工作，需隔离测量各个分片的资源收益后选择。 |
| [#9033](https://github.com/Wei-Shaw/sub2api/pull/9033) | `9172ba8b95156f78b205e4537c9a1d8ae34b75be` | 第二档 S03 | Codex heartbeat 与 ExternalMessage。 |
| [#9158](https://github.com/Wei-Shaw/sub2api/pull/9158) | `874e1b337a0d3b2c9c476454909cec1df119e8a7` | 第一档 F06 | Claude 缓存断点计数。自动增加 cache_control 和相关账单行为留第三档。 |
| [#9250](https://github.com/Wei-Shaw/sub2api/pull/9250) | `f8c9792d7b9d385ccec60fd3f8651753104d4722` | 第二档 S14 | 前端依赖安全维护。 |
| [#9225](https://github.com/Wei-Shaw/sub2api/pull/9225) | `725b235f97c8f704e03c293f4ea897eebe2790c5` | 第一档 F07 | 自定义 API Key 创建统一失败响应。 |
| [#9146](https://github.com/Wei-Shaw/sub2api/pull/9146) | `5720d10c3813e248303217ca8f440da4bc196cb4` | 第二档 S13 | 按扣费事件去重低余额通知。 |
| [#9247](https://github.com/Wei-Shaw/sub2api/pull/9247) | `ec68ce4f87cb73387a3745c13e34fe57f18e505b` | 第二档 S12 | SQLite 用户用量排序和代理搜索。 |
| [#9223](https://github.com/Wei-Shaw/sub2api/pull/9223) | `7a09fbf16770d07cae1e98dd4805fb0a6908d9cc` | 第三档 | CC-Switch 导入切换依赖缺失的嵌入 TOML 基座。 |
| [#9078](https://github.com/Wei-Shaw/sub2api/pull/9078) | `49ef0328a5d8146cc18c458bfcf122327add562b` | 第一档 F04 | Codex 模型目录下载。 |
| [#9224](https://github.com/Wei-Shaw/sub2api/pull/9224) | `d63c48cf624d7407b3072e9847d44bce8860e309` | 第一档 F02 | Responses 识别仅推理的空输出。 |
| [#9217](https://github.com/Wei-Shaw/sub2api/pull/9217) | `57ddb49706a3038ce1b36e21b749e89d0e2fbddc` | 第二档 S08 | 账号与代理的流熔断及诊断。 |
| [#9236](https://github.com/Wei-Shaw/sub2api/pull/9236) | `484625a239c348a4014cd1a8b6b95ef9f8f996b8` | 第二档 S11 | Antigravity 授权状态与 Retry-After。 |
| [#8302](https://github.com/Wei-Shaw/sub2api/pull/8302) | `f7ec8b3ceef2076f2d8ee8e5ec702cbf099149d9` | 第一档 F01 | WS → HTTP 桥接拒绝未知父响应。 |
| [#9256](https://github.com/Wei-Shaw/sub2api/pull/9256) | `a2cd083dcec1a9dcc8a337c34ea05c5deda7fc40` | 第一档 F01 | WS → HTTP 桥接拒绝未知父响应。 |
| [#9252](https://github.com/Wei-Shaw/sub2api/pull/9252) | `cd412f6c099603edcbc7cdce3cd9ab58b801c287` | 第二档 S04 | OpenAI 容量不足响应与退避。OAuth-429 deadline 分片留按需。 |
| [#9253](https://github.com/Wei-Shaw/sub2api/pull/9253) | `af6a5c3d0c7cc1bd4531cfedf2ce43670d2d1e88` | 第四档 | GPT Image 2.6 需要 #8557 直连图片基座。 |
| [#8560](https://github.com/Wei-Shaw/sub2api/pull/8560) | `9ac8925fe9930ddf9f395eca843750a27a89362d` | 第二档 S04 | OpenAI 容量不足响应与退避。 |
| [#9214](https://github.com/Wei-Shaw/sub2api/pull/9214) | `2f39007e8641daab51310f84a29d8037bb17741b` | 第二档 S02 | Codex 单独命名委派与窗口滚动。 |
| [#9251](https://github.com/Wei-Shaw/sub2api/pull/9251) | `4f621a5a10c1e99882d5af4adc96de64f5f2ad2b` | 第一档 F11 | Gemini 模型列表分页。 |
| [#9254](https://github.com/Wei-Shaw/sub2api/pull/9254) | `3f99496496323d2af30ad0ec044451ef2e58a3ea` | 第一档 F13 | 管理端用户页移动布局。 |
| [#9255](https://github.com/Wei-Shaw/sub2api/pull/9255) | `c589c121ec918e82055efca348a69a11f23f2aa2` | 第一档 F05 | Grok 输入超长错误兼容。 |
| [#9258](https://github.com/Wei-Shaw/sub2api/pull/9258) | `eb413d9b3922be9fd7374abe18741b8b86189561` | 第四档 | 纯支付过期单恢复。 |
| [#7114](https://github.com/Wei-Shaw/sub2api/pull/7114) | `b8de02a482449412a4cc56827464da896d47952f` | 第四档 | 跨平台复合池与 Ollama Cloud 需要新平台、生成代码和 PostgreSQL 迁移。 |
| [#9269](https://github.com/Wei-Shaw/sub2api/pull/9269) | `8cd45b9990521fbf343bc9eb0dfbd40b76b0ad81` | 第二档 S14 | 前端依赖安全维护。 |
| [#9274](https://github.com/Wei-Shaw/sub2api/pull/9274) | `1e69e6b8e062246b3002ebefb1d1fcef339943bc` | 第四档 | 只修 #7114 引入的回归。 |
| [#9278](https://github.com/Wei-Shaw/sub2api/pull/9278) | `e0685ff08ea64e1fb5add8c72d4486f058efc4a2` | 第二档 S10 | Vertex Claude 工具、PDF 和流协议。新 Gemini Responses、历史与 Grounding 留第三档。 |
| [#9286](https://github.com/Wei-Shaw/sub2api/pull/9286) | `22ae534d65d2f75355e7c24a5a39f70616ab0efe` | 第二档 S05 | WS 消息阈值与代理读体约定。 |
| [#9287](https://github.com/Wei-Shaw/sub2api/pull/9287) | `aedd0e325a176d0627b641343a3913e528d7022f` | 第四档 | 同账号重试诊断依赖未引入的 OAuth deadline 重试路径。 |
| [#9284](https://github.com/Wei-Shaw/sub2api/pull/9284) | `1314a9ef7d13091286720d9982b85cc2d958d108` | 第二档 S09 | SSE 已出字失败归因与读线程保护。 |
| [#9275](https://github.com/Wei-Shaw/sub2api/pull/9275) | `cb7d83cd00a22a0c6019bd21c61b25d3ce513c2b` | 第一档 F03 | 误标 SSE 的非流式 JSON 用量。 |
| [#9212](https://github.com/Wei-Shaw/sub2api/pull/9212) | `4d3d893e3b28c5156285db4ac1fd926298f75ac2` | 第三档 | Codex 请求 zstd 为每账号可选能力，需先确定实际链路收益。 |
| [#9261](https://github.com/Wei-Shaw/sub2api/pull/9261) | `ef245b0b5931ebff52ce8ffeef856866b2cc3b83` | 第三档 | 按来源启用 gzip 是外部中继按需能力。 |
| [#9295](https://github.com/Wei-Shaw/sub2api/pull/9295) | `365fdc37f9c734988e4d95a12c746626365e0422` | 第三档 | MiniMax M4 新模型定价及 max 努力级别缺少已确认的本地使用需求。 |
| [#9264](https://github.com/Wei-Shaw/sub2api/pull/9264) | `50481942071ea7b0a68e407d324b00730eb719e2` | 第一档 F12 | 已存在的 OpenAI GLM 推理映射。缺失的智谱 Anthropic 专属路径不适用。 |
| 9e7d776df | `9e7d776df80744a2b246c119f88c6b26f1cd442e` | 第四档 | CLA workflow 定向上游仓库。 |
| aa5d53fe8 | `aa5d53fe81509314f371d53e3b3aa6495ac88b00` | 第四档 | 上游版本号由已冻结标签记录，本 fork 使用独立版本。 |

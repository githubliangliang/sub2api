# Source Feature Map

只选择下述行为；来源冻结，实施过程不得回写来源版本或整PR哈希。

| 簇 / 完整PR | 选定行为 | 边界与未选内容 | 验收合同 |
|---|---|---|---|
| S01 / #9012 | 实际工具名跨上游片段拆分时 SHALL 在既有三条流出口正确还原，且不提前发出假名残片。 | 保持本地签名thinking、usage/TTFT、预输出failover与已输出错误处理；不导入新协议状态机或无限缓冲。 | 静态/动态映射、每个拆分点、UTF8/JSON转义、嵌套/并行index、消息终止/EOF/错误/取消、buffer上界、三入口真实HTTP/SSE与race。 |
| S02 / #9004 | 长转发成功后的粘性写回 SHALL 不覆盖其它请求已经改绑的账号，只刷新相同值或替换本请求有权替换的值。 | 单节点也有并发归属问题；不引入跨节点租约、抢占/队列唤醒或新利润策略，保持选择时已有绑定语义。 | 真实Redis/miniredis Lua、缺失/相同/第三方改绑、TTL、利润门失败账号集合、普通重试集合重置、组隔离、并发/取消/5秒有界尾写与实际HTTP。 |
| S03 / #9081 | 同一请求跨重试/嵌套心跳器 SHALL 共享累计注释字节，纯心跳不阻止安全 failover，真实语义字节仍阻止重试。 | 原子计数不代表gin.Context任意并发安全；保持启动归属和writer互斥，保留64MiB/40MiB/8MiB/120s默认。 | 两次/多次尝试、嵌套writer、旧实例停拍/未停拍、已提交头、语义输出、compact失败、取消、HTTP/SSE真实writer与race。 |
| S04 / #8295 | 既有Sol/Terra工具请求选到仅Chat账号时 SHALL 在出站/提交响应前进入现有换号机制，并保持本地能力错误归因。 | 不新增ToolSearch能力或平台；单账号直接调用仍400，不把本地验证错误当上游故障或造成无限换号。 | Sol/Terra及有效工具来源、最终映射型号、非法effort优先、selector真实多号/单号、全部不支持400、无上游健康惩罚/无计费；实际HTTP及配额控制。 |
| S05 / #8987、#9127 | 明确配额耗尽 SHALL 在必要credits尝试后立即冷却并换号；最终重试同模型的新reset SHALL 决定后续模型冷却。 | 全池配额耗尽将走503/502而非旧429原body透传，属于可见变化；不放宽已有模型容量、ForceCacheBilling、固定配额或独立成本。 | 带reset/仅message配额耗尽、credits成功/失败、裸429同请求只冷却一号、真实RATE_LIMIT/容量503、最终不同模型reset、Claude签名/预算二次重试、取消、全池耗尽HTTP与Ops规则。 |
| S06 / #9034 | OpenAI路径的明确DNS/TCP/路由不可达 SHALL 使用短有界冷却；代理凭据拒绝 SHALL 保持较长冷却及原故障转移。 | 来源默认仅OpenAI不可达30秒，认证10分钟；不把其它平台也改成30秒，不引入源码新增的禁用冷却开关或泄露代理凭据。 | 类型错误/字符串fallback、timeout/取消、407/SOCKS认证、DB失败/成功、runtime清理和恢复、真实SQLite/outbox/selector、共享Anthropic/Gemini原冷却控制。 |
| S07 / #9080 | 空闲或禁用的既有审核服务 SHALL 不预留最大深度任务数组，并在真实任务到来后按当前配置有界分配/增长。 | 最大100000、当前配置阈值/worker数/审核副作用保持；不能用新图片安全记录作为前置，不把构造器结果称作生产总内存。 | nil/零值、首次入队、64→上限增长、FIFO/无丢失、阈值动态变化/drop计数、全部workers唤醒、取消/关闭/重试、副作用一次性、race、单P冷/热分配与1C1G实际fixture。 |
| S08 / #9049 | 已有Anthropic桥接 SHALL 在上游提供时输出有界reasoning_tokens，并将它作为output_tokens子集而非额外收费项。 | 不推测缺失thinking用量，不添加新计费桶、reasoning倍率或schema；保持Fast和总output既有计费。 | JSON/SSE/buffered/Chat/Responses、缺省/显式0/负数/超总数、start/delta覆盖、thinking签名及cache互斥；SQLite用户费/账号成本/dedup对照。 |
| S09 / #9107 | 已支持的Codex型号 SHALL 使用匹配的已冻结基础提示模板，并保持本地完整描述/别名/生成身份合同。 | 来源声称同步rust-v0.172.0，本轮只验证冻结上游文件，未独立核验OpenAI远端；不改变目录资格、价格、上下文、effort、Pro或强制Ultra Fast。 | 供应商前缀/日期别名、5.6/6Sol/Luna、6.1/6.2、未知回落、用户/上游instructions优先级、模板占位与实际HTTP/WS模型目录。 |
| S10 / #8860、#8244、#8254 | 既有配额组件 SHALL 随Gemini实际档位变化刷新，保留Antigravity小数利用率，且长label不侵入进度条。 | 只改API数值精度和展示，不新增schema/付费档位/查询端点；不引入Antigravity本地统计新功能，不让未提交模型广场改动被覆盖。 | 四个credential字段、无关更新不刷新、Claude已选全快照规则、openai/grok不变、真实API小数/接近0和100、桌面/移动长标签、读数不参与本地固定配额结算。 |
| S11 / #9087、#8704 | 已存在的fixed提示浮层 SHALL 在滚动、窄屏和视口边缘保持可见并与触发元素对齐。 | 不整段替换分组页面或带入新字段；宽于视口的提示还需max-width/内容约束，来源坐标clamp本身不能保证任意尺寸可见。 | 真实桌面/移动Chrome、四边/滚动/resize、长内容、Teleport/关闭/卸载监听、键盘与dark；合并当前UsageTable未提交改动后回归。 |
| S12 / #9126 | 第三方首次建号表单 SHALL 始终提供本地邮箱验证码入口并传递验证码，与后端已有验证合同一致。 | 不削弱邮箱验证、不扩展注册授权，不引入新OAuth平台、支付购买或新注册策略；保留既有会话归属。 | 全局true/false、发码/提交/验证错误、Turnstile/Tencent/Aliyun独立proof、邀请码、切换/卸载不回写、多个现有OAuth入口、真实浏览器。 |
| S13 / #8995 | 请求错误详情带请求者和上游账号时 SHALL 同时展示二者，并保持独立上游详情的现有数据可见范围。 | 不增加查询或修改Ops schema，不暴露纯上游记录没有的用户字段；不新增账号错误统计或风险中心能力。 | request/upstream两种入口、phase/owner组合、email/id缺省、账号名称/id、无用户字段、现有payload去重/返回列表与移动浏览器。 |

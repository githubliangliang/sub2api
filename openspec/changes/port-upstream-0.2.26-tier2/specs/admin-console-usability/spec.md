## ADDED Requirements

### Requirement: v0.2.26 S10 已有账号配额刷新与精度

既有配额组件 SHALL 随Gemini实际档位变化刷新，保留Antigravity小数利用率，且长label不侵入进度条。

#### Scenario: S10 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** 既有配额组件 SHALL 随Gemini实际档位变化刷新，保留Antigravity小数利用率，且长label不侵入进度条。

#### Scenario: S10 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** 四个credential字段、无关更新不刷新、Claude已选全快照规则、openai/grok不变、真实API小数/接近0和100、桌面/移动长标签、读数不参与本地固定配额结算。
- **AND** 只改API数值精度和展示，不新增schema/付费档位/查询端点；不引入Antigravity本地统计新功能，不让未提交模型广场改动被覆盖。

### Requirement: v0.2.26 S11 现有提示浮层视口与滚动定位

已存在的fixed提示浮层 SHALL 在滚动、窄屏和视口边缘保持可见并与触发元素对齐。

#### Scenario: S11 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** 已存在的fixed提示浮层 SHALL 在滚动、窄屏和视口边缘保持可见并与触发元素对齐。

#### Scenario: S11 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** 真实桌面/移动Chrome、四边/滚动/resize、长内容、Teleport/关闭/卸载监听、键盘与dark；合并当前UsageTable未提交改动后回归。
- **AND** 不整段替换分组页面或带入新字段；宽于视口的提示还需max-width/内容约束，来源坐标clamp本身不能保证任意尺寸可见。

### Requirement: v0.2.26 S13 已有 Ops 错误详情的请求者展示

请求错误详情带请求者和上游账号时 SHALL 同时展示二者，并保持独立上游详情的现有数据可见范围。

#### Scenario: S13 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** 请求错误详情带请求者和上游账号时 SHALL 同时展示二者，并保持独立上游详情的现有数据可见范围。

#### Scenario: S13 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** request/upstream两种入口、phase/owner组合、email/id缺省、账号名称/id、无用户字段、现有payload去重/返回列表与移动浏览器。
- **AND** 不增加查询或修改Ops schema，不暴露纯上游记录没有的用户字段；不新增账号错误统计或风险中心能力。

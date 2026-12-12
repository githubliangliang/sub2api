# 行为设计与验收条件

## F01 新模型与自定义模型保留 max (P1)

新模型与自定义模型显式 max SHALL 原样转发和记录。仅明确的 GPT-5 至 GPT-5.5 旧型号及已知后缀继续归一化为 xhigh。

- 未知型号 max 不被降级，已支持的 GPT-6.2/5.6 保持 max
- 旧型号、日期/effort/compact 后缀及相似但不相等名称分别验证
- Anthropic 转换、原生 Responses、Chat 和用量 requested/effective 结果一致

不得将评估探针的预期失败或既有基线通过计作实施验收。保持 64MiB/40MiB/8MiB/120s 和 32MiB/128MiB WS 回放边界。

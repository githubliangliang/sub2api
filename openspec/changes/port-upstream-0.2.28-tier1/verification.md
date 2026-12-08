# 实施验收

## 起点

Fork `b3e43bbc7f9a79dc33d35fa0be9bf48deb4e1dcc`，VERSION 1.1.30。

## 定向复验

F01–F05 覆盖 WS 桥接已知及未知父响应、空完成事件、误标 JSON 用量、Codex 下载和 Grok 上下文错误。F06–F12 覆盖缓存断点、公开创建合同、媒体审查、有界错误、池模式、Gemini 分页和 GLM 映射。F13 通过组件测试与真实触屏和桌面产物验证。

## 独立合并验收

F01–F13 和合并验收任务共 14/14 通过。Go unit、integration、定向 race、单核定向、lint、嵌入构建以及前端全量和 Chrome 结果见[实施证据](../../../docs/upstream-sync/implementation-0.2.28/README.md)。

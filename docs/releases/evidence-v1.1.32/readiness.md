# v1.1.32 发布准备（2026-12-12）

用户明确要求创建 v1.1.32 tag、详细描述并推送。实际起点为实现提交 `833c73a6634d868e3fdbeb500f10e7005cb2702b`，上一版 v1.1.31 指向 `e9c3fd9e8f615c4cf3859eaef9378524619fb839`。起始工作区干净，本地/远端 v1.1.32 tag 不存在，GitHub 对该 Release 返回404。远端 main 尚在 v1.1.31，实现提交将随本次 main 推送。

## 范围与保护

[详细中文发布说明](../v1.1.32.md)同时用作完整 annotated tag 注释，既有 Release 工作流读取该注释生成正文。范围是 v0.2.29 选定3 PR/4簇/22任务：P0 Astra，以及P1 max、转发模型冷却和Go/HTTP2维护。新增发布提交只更新 VERSION1.1.32、AGENTS发布索引、本版说明和发布前检查，不改产品逻辑。

[初始状态](initial.json)与[起始tracked哈希](initial-tracked-hashes.json.gz)保护既有文件。[源码复核](source-verification.json)核对63份实际验收实现哈希全匹配，只有VERSION和AGENTS是有意改变的既有tracked文件。旧tag、冻结评审/实施证据、27个活动OpenSpec/703项完成任务保留，未归档。

Go1.27.5、SQLite230/auth21、9模块MVS差异、前端依赖、Ent/Wire和64MiB/40MiB/8MiB/120s默认、WS32MiB/128MiB边界沿用实现状态。构建dist与本地检查二进制不纳入提交。docs/releases依照现有规则被忽略，仅显式强制纳入本版说明与本目录，不变更.gitignore或加入旧的忽略文件。

## 复用的实现验收

通过63份文件哈希匹配复用[实施验收](../../upstream-sync/implementation-0.2.29/README.md)：unit55包11128顶层/23444含子例、16既有跳过；串行integration49包6349/12959、13顶层既有跳过；9包race655/1564，最终4包和逐轮TTL、包装函数清理后2包32/120复验；真实本地HTTP/SSE/WS、SQLite/独立成本/去重/固定窗口、单核18/83、前端2367/2既有跳过、typecheck/lint/build、桌面/手机Chrome与lint0/Ent/Wire/embed。重叠定向轮次不累计为唯一用例数。

保留原测试夹具编译、旧max断言、Redis生命周期与单核cwd失败，不用新版发布将这些记录改成通过。不重新运行与版本号无关的全量产品测试，也不将复用的验收称为本次重新执行。无真实付费上游或业务实例操作。

## 本次独立检查

- [tag preflight](tag-preflight.log)：隔离仓库控制通过，实际新tag创建后另核对解析结果。
- [Release配置测试](publish-config.log)：现有Go模块重试、tag绑定与资产替换合同通过。
- [版本解析](version-resolver.log)：版本文件更新后输出1.1.32。
- [前端重建](frontend-build.log)：vue-tsc与Vite构建通过，保留已有chunk提示。
- [本版embed构建](embed-build.log)、[最终构建](embed-build-final.log)及[实际版本](binary-version.json)：CGO_ENABLED=0、embed、trimpath，本地二进制未注入main.Version，真实输出Sub2API1.1.32；commit/date为unknown，不冒充远端发布资产。
- [发布前总检查](local-checks.json)：核对实现哈希、版本、中文正文链接、源码范围与旧tag保护。

## 提交、标签与推送

先提交VERSION1.1.32与本版文档，再 `git tag -a v1.1.32 -F docs/releases/v1.1.32.md`，核对annotated对象、peeled commit、提交内VERSION、完整正文、实际tag解析与resolve-version。随后依次push origin main、v1.1.32，不改写旧tag、不强推。

推送后的远端main/tag对象与peeled commit、对应SHA的Release工作流和GitHub Release由实际操作产生，不在本提交中预写成功；真实结果在本次最终回报中提供。发布后日志保存在仓库外的临时发布记录目录，避免产生晚于tag的证据提交或脏工作区。

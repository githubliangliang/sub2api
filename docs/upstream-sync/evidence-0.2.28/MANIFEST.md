# v0.2.28 评估证据

- [基线](baseline.json)与[起始事实](initial-facts.json)记录 fork tree、版本和上游 refs。[完整决策](decisions.md)覆盖 50 个候选。
- [候选](candidates.tsv)、[提交](commits.tsv)、[文件状态](files.tsv)、[hunk](hunks.tsv)和 [Git 核对](git-checks.json)对应冻结 patch。评估结论见[报告](../PORTING-0.2.28.md)。
- [后端核心基线](baseline-consumers-core.json)、[其他后端基线](baseline-consumers.json)、[测试列表](baseline-test-list.json)和[前端基线](baseline-frontend.log)保存原始结果。
- [初始后端探针](behaviour-probes.log)、[校准后结果](behaviour-probes-final.json)、[校准说明](probe-notes.json)和[前端结果](frontend-probes.log)是实施前观察。
- [锁文件可行性](frontend-deps-feasibility.json)与[差异](frontend-deps-feasibility.diff)来自隔离依赖解析。最终依赖结果以实施验收为准。
- [上轮实施哈希](previous-implementation-hash-check.json)和[历史任务](older-active-changes.json)记录本轮开始时的核查。

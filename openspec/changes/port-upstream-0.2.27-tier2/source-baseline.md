# Source Baseline（冻结，实施不得回写）

日期 2026-12-02；这是评估来源，不是实际实施起点。

| 项目 | 冻结值 |
|---|---|
| fork HEAD / tree | `2957b1d670c0d8fbe323fd90e6b685d5b685449f` / `d5130d9635f3cd9b64c7a68115d1d7e48c54122e` |
| real index / snapshot tree | `d5130d9635f3cd9b64c7a68115d1d7e48c54122e` / `d5130d9635f3cd9b64c7a68115d1d7e48c54122e`（干净工作区） |
| VERSION / Go / SQLite / auth snapshot | `1.1.29 / 1.27.4 / 230 / 21` |
| 来源 tag commit / tag object | `4f41f253f4422753ce7ba16f7ad7ab5d0bdf05e5` / `bf6ede462a9d8c4a499a45df7340625b80571756` |
| 上次 tag / 本次 upstream main | `9494105c7e350937a61bd78b3f913a5a10867f58` / `667902572f6d8a064dd29cbdd05609acc549f7d6` |
| 全库存 | 46 非 merge，31 整 PR + 3 直接提交；204 文件态 A1/C111/X67/N25，全部先反后正 |
| 初始保护 | 10028 tracked、0 初始未跟踪；21 活动 change / 579 完成任务 |

| 本批完整 PR | merge / first parent | 完整 patch SHA256 |
|---|---|---|
| #9154 | `35eaa252b336733d4a0c4b12a93c09370358ac25` / `9e7647ec90fc8c3d2232057377198d64e4e60ca5` | `0bab4b5d93d7e447a6e8406370fd72fbb2e1f0f41ead9958efd0afca322852f0` |
| #9179 | `a07fa27e2948892acf5da738989d25befb2466eb` / `0e8cb9113757265b9b022c1225d2d5e27b1fb2b7` | `420d9c211248ba89938eed29d036199822f75ca37f1b6a194e4b7160a6c0d76a` |
| #9187 | `120f4eeac8abf162fbdc1627870f80f4e5df3caa` / `5e68375f0c53463d717b418c8b7aaf3248cd1147` | `dc581f6a1f2fd23a63089e1349b957c4109cde4aa386b7189a1233bcb6cca302` |
| #9197 | `51455623cee5060c42e3e6ad90082b2b56bd9953` / `4bd5fa64807e82a5970121b3eea448756b44342e` | `095d352cfd7fe836f853cb6a7b91c048255f701f0b52e6e4d0293beb66792e09` |
| #9198 | `2d597faf60566a0a232b7e2d1636d0db20c8caa9` / `252e394f5ce2b0539f7b73bc669d3c295b24aa18` | `16dae5cf0f211d7ab7cccbf5b4415f8c3186d64ace74d6885d92e6460de955b4` |
| #9199 | `6bc40957cf766fe91acbb6b6085fe91f66d6c520` / `51455623cee5060c42e3e6ad90082b2b56bd9953` | `03a728138558053c9a14e5215e607fc3bbcf255b003117875f69e7699e357ee2` |
| #9201 | `d036368c8ee7deeedeec8899b0f771fb55c9b580` / `b7b5321a6a851c18c16b3cca817a98c9a65bd78e` | `c5a1b934325f694905f87b5521bc0d9e13bbed05ed834dc1d02ec9cfc9a0902a` |
| #9203 | `97b70cca2a8034b9b0b6fefac3380f38cf2524b4` / `6bc40957cf766fe91acbb6b6085fe91f66d6c520` | `82b04605de81683fc46914ae2eca27314a76666c3e69d8ecdbe14e3d71c75904` |
| #9205 | `4c953d92523608d0c0eb3ebb8513e989951371fc` / `debe9e3e21131e72cc20bb94939f8e6ca96a8a6e` | `9388484bdb988a24d54f758125949a4476f7e36d81fc5452741f581260fe369b` |

完整 patch 见[来源目录](../../../docs/upstream-sync/evidence-0.2.27/patches)，全部候选见[candidates.tsv](../../../docs/upstream-sync/evidence-0.2.27/candidates.tsv)。整 PR 只定义审查范围，选定内容以 source-feature-map 为准；CLEAN 不证明可编译，隔离可行性不等于已经实施。

# 2026-09-12 PM01/PM02 Worker 文档全文审查与清理

本批为用户明确授权的全面文档审查辅助，不是正式 PM/Worker Session。先完整阅读指定任务正文，再按用户最新“删除无效、过时、错误文档，不要仅标记保留”的裁决直接清理。该最新裁决替代本批最初的原文全留方案；没有改业务代码或操作正式 Session/GitHub。

## 全文阅读覆盖

全文读取 `docs/README.md` 和 [Role 治理审查](REVIEW_2026-09-12_ROLE_GOVERNANCE.md)，定向读取 USER_REQUIREMENTS 的文档/Role 边界、DELIVERY 的模型/lifecycle/完成责任，以及 PRODUCT/ARCHITECTURE 的单运行配置条款。辅助 canonical 的定向阅读不计入以下历史全文行数。

原 42 份任务共 3969 行：PM01 16 份 1717 行、PM02 26 份 2252 行。通过 cat/连续 sed 行段把完整正文输出给模型阅读；三次组合输出截断已补读 N02-F01 1–80/81–158、N02-F03 80–96、C04-F08 56–88，不留缺口。Python 仅汇总行数、生成覆盖表及检查链接，不作为全文阅读证明。表内原行数不含审查中曾临时加入、现已删除的历史 marker。

| 文件（均相对 `docs/pm/`） | 原行数 | 覆盖 |
|---|---:|---|
| `PM01/workers/n00-f01-init-node-contract.md` | 124 | 全文 |
| `PM01/workers/n01-f02-load-agent-config.md` | 109 | 全文 |
| `PM01/workers/n01-f04-agent-health.md` | 175 | 全文 |
| `PM01/workers/n02-f01-listen-unix-socket.md` | 158 | 全文 |
| `PM01/workers/n02-f02-register-command.md` | 77 | 全文 |
| `PM01/workers/n02-f03-handle-command.md` | 96 | 全文 |
| `PM01/workers/n02-f04-validate-command-version.md` | 104 | 全文 |
| `PM01/workers/n02-f06-recover-command-panic.md` | 125 | 全文 |
| `PM01/workers/n02-f07-handle-agent-health.md` | 117 | 全文 |
| `PM01/workers/n03-f01-open-state-db.md` | 65 | 全文 |
| `PM01/workers/n03-f01-root-portable-test.md` | 46 | 全文 |
| `PM01/workers/n03-f02-migrate-state-db.md` | 136 | 全文 |
| `PM01/workers/n03-f03-with-state-tx.md` | 25 | 全文 |
| `PM01/workers/n03-f04-get-meta.md` | 107 | 全文 |
| `PM01/workers/n03-f05-set-meta.md` | 53 | 全文 |
| `PM01/workers/node-install-foundation.md` | 200 | 全文 |
| `PM02/workers/C04-F06-F07-secret-codec.md` | 168 | 全文 |
| `PM02/workers/c01-f06-node-repo-create-136.md` | 78 | 全文 |
| `PM02/workers/c01-f07-node-repo-get-190.md` | 102 | 全文 |
| `PM02/workers/c01-f08-node-repo-update-617.md` | 105 | 全文 |
| `PM02/workers/c01-f09-node-repo-delete-407.md` | 61 | 全文 |
| `PM02/workers/c01-f10-node-repo-list-178.md` | 115 | 全文 |
| `PM02/workers/c01-f57-credential-repo-create-75.md` | 130 | 全文 |
| `PM02/workers/c01-f58-credential-repo-get-81.md` | 73 | 全文 |
| `PM02/workers/c01-f59-credential-repo-update-112.md` | 63 | 全文 |
| `PM02/workers/c01-f60-list-94.md` | 92 | 全文 |
| `PM02/workers/c01-f61-credential-repo-delete-125.md` | 78 | 全文 |
| `PM02/workers/c01-f61-fk-conflict-145.md` | 76 | 全文 |
| `PM02/workers/c02-f09-handle-create-node-314.md` | 116 | 全文 |
| `PM02/workers/c02-f71-list-credentials-101.md` | 63 | 全文 |
| `PM02/workers/c02-f72-handle-create-credential-109.md` | 57 | 全文 |
| `PM02/workers/c02-f73-get-credential-92.md` | 81 | 全文 |
| `PM02/workers/c02-f74-update-credential-122.md` | 43 | 全文 |
| `PM02/workers/c02-f75-delete-credential-161.md` | 102 | 全文 |
| `PM02/workers/c03-f01-create-node-311.md` | 173 | 全文 |
| `PM02/workers/c04-f01-create-credential-106.md` | 34 | 全文 |
| `PM02/workers/c04-f02-update-credential-117.md` | 30 | 全文 |
| `PM02/workers/c04-f03-delete-credential-155.md` | 36 | 全文 |
| `PM02/workers/c04-f04-resolve-auth-84.md` | 98 | 全文 |
| `PM02/workers/c04-f05-mask-credential-87.md` | 70 | 全文 |
| `PM02/workers/c04-f08-get-credential-89.md` | 94 | 全文 |
| `PM02/workers/c04-f09-list-credentials-97.md` | 114 | 全文 |

## 已完成的直接清理

- 42 份全部改为必要的技术接口、数据流、关键错误/cause、可复查验证和 PR/commit 来源；不保留旧任务派遣正文。PM01 由 1717 行压缩为 166 行，PM02 由 2252 行压缩为 238 行，合计由 3969 行降至 404 行。没有整文件删除，因为每份仍有独有技术或验证信息。
- 删除旧 Role/账号/模型/启动/权限 allowlist/等待/冻结/调度/当前状态指令，包括 PM 不 merge、Supervisor terminal gate、root-only、旧 Sol 启动实况、Zcode Reviewer 等待、禁止 Worker subagent、旧 detached/cherry-pick 流程和 OPEN/Ready/active 状态残留。不再用顶部历史 marker 代替清理。
- 删除被后续合同替代的产品文字：N02-F01 各轮已拒绝的 bind/cleanup 实验及中间 blocker，只保留最终 direct-bind/lifecycle-flock 接受边界；N02-F03 不再列旧 slot.list/slot.activate 为 current；安装基础改为指向 N00-F01 完整 NodeID/DB 编排；N01-F04 指向 N01-F02 的 core-neutral DTO；N02-F04/F06/F07 不再声称 N02-F03 未实现。
- 删除旧测试矩阵的执行命令要求、反复“必须/不得”的交付步骤与无效范围禁令；保留真正执行过的 focused/集成验证及必要限制。特别保留 N02-F03 当次全量测试的 root-sensitive 既有失败、C01-F58 task-note 顺序例外、C01-F06/F60 post-GREEN characterization 和 C04-F09 replacement Worker 未重跑全量的事实，未把它们改写为全绿或完整 RED/GREEN。
- C03-F01 保留最终修正恢复的 Issue-required dependency stop，删除互相覆盖的中间指令；没有借文档清理删除真实业务保护。SecretCodec、credential bytes isolation、transaction rollback/cause 和 Node FK 等有功能价值的接口证据保留。
- 修复 PM02 C01-F61 FK 文档损坏的相对链接，现正确指向 [SQLite RESTRICT 合同](REVIEW_2026-08-11_PM02_C01_F61_SQLITE_RESTRICT.md)。所有现有任务文件名保留，因此 PM README 任务链接不需删除；主任务/PM 文档 owner 负责同步“历史原文全留”等已失效的索引描述。

## 验证与未覆盖边界

42 份改后内容已逐份编写核对；所有 Markdown 本地链接存在，git diff --check 通过。关键词复核未发现旧 Supervisor/账号/等待/OPEN/slot 命令等执行指令残留。该批为文档修订，没有运行产品测试、查询当前 GitHub 或正式 Session；文档中的测试结果是标有 commit/PR 的交付证据，不声称本轮重跑或产品生命周期已闭环。

已读：指定 42/42 全文。未读：本批未全文审查两份 PM README、其他 PM tasks、全部 source/catalog/core，由主任务分批处理。没有指定范围内的未读正文或未完成清理。

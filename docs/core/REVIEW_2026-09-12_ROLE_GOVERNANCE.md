# 2026-09-12 全局文档补审：Role 职责与修改规则

本批由主任务授权的辅助 agent 执行，不是正式 Reviewer/PM Session。先全文读取入口和分配资料，再按用户“专门负责文档处理、一次性改到位”的授权修正已确认规则。未启动产品实现、正式 Role 或 GitHub 发布。

## 全文阅读覆盖

行数是修订前读取时快照；全文按文件/连续行段读取，截断输出已补读。历史只按 archive 索引定向读，不将历史当 current。

| 文件 | 已完整阅读行数 |
|---|---:|
| `docs/README.md` | 102 |
| `docs/user/USER_REQUIREMENTS.md` | 117 |
| `docs/user/USER_DIALOGUE.md` | 39 |
| `docs/user/SUPERVISOR_REMINDER.md` | 89 |
| `docs/routes/SUPERVISOR.md` | 74 |
| `docs/routes/REVIEWER.md` | 64 |
| `docs/routes/PM_INDEX.md` | 97 |
| `docs/core/DELIVERY.md` | 270 |
| `docs/core/GITHUB.md` | 94 |
| `docs/skills/xui-multi-agent-delivery/SKILL.md` | 198 |
| `docs/archive/README.md` | 135 |

以上 11 份共 1279 行。另全文定向读取 `2026-08-20_USER_DIALOGUE_DOCUMENT_REORGANIZATION.md`、`2026-08-24_USER_DIALOGUE_SUPERVISOR_CONTINUITY_HANDOFF_TRIGGER.md`、`2026-08-26_USER_DIALOGUE_SUPERVISOR_HANDOFF_ARCHIVE_OWNER.md`，核对所有 Role 文档责任、等待已派 PM 返回、继任者归档的原始表达。当前消息提供的 AGENTS 准则已作为用户约束读取；检查根与本批各父目录，未发现额外 AGENTS.md 文件。仓库广域搜索遇到无关浏览器目录权限错误，已改为精确路径检查，不影响上述文件覆盖。

## 已修正

1. **技能仍禁止 Supervisor 自建继任任务，并遗漏等待 PM。** 原技能 12 行“only the user creates”、72 行直接结束/要求用户新建，与 `DELIVERY.md:33,61-68`、`routes/SUPERVISOR.md:54-66` 及 2026-08-26 原文冲突。技能现直接引用 canonical 交接流程，明确等待已派 PM 返回、继任者归档，避免维护第二份状态机。
2. **技能重复启动、权威和 Role 规则，导致入口绕行及文档权限扩大。** 原技能 19-35、52-57、88-95、114-120 行另列启动/阅读顺序；106-108 行要求 Reviewer 迁移文档，却未声明默认只读/允许路径。已将技能改为唯一启动链、canonical 和 Role route 的短导航，显式列四 Role 文档职责、创建下级时完整提示要求、跨路径交接。原技能隐含的 Zcode 分工改为用户明确启用后读取协议；文档-only完成不自动恢复产品调度。
3. **技能清理代码条款缺失业务删除约束。** 原技能 196 行只要求“remove meaningless code”，未体现当前用户要求 20-21 行的业务代码/fallback删除前确认。现明确沿用用户确认约束，文档整理不构成删除业务行为的授权。
4. **交付主链仍把 A/B Slot 当 current。** `DELIVERY.md:130,141,168-181` 与用户已决中心 Push、节点单运行配置、跨节点用量合同不一致。已改为中心 Push/Node Apply，并将节点独立额度、用户跨节点累计、离线继续服务和恢复补账同步纳入责任链。`routes/PM_INDEX.md:27-28` 的 PM07/08 展示名称同步；不重分 Function ID 或 ownership。
5. **Repository Intake 默认只读与创建 Git 基线矛盾。** `routes/REVIEWER.md:8-13` 限制默认只读，但旧 38 行直接要求建基线，`DELIVERY.md:111` 同样。现先核对/报告基线缺口，明确文档集成授权后才落盘，不新增审批层。

技能已从 198 行收敛为 35 行，保留入口、职责、owner、归档、交接、边界及证据要求；详细规则均有唯一 canonical 链接。

## 已核对且无需重写的规范

- 四 Role 文档责任完整：`DELIVERY.md:242-255` 已分别定义 Supervisor 全局、Reviewer 分析与路径交接、PM 领域与验收、Worker 任务与证据；权限不会因文档责任扩大。`README.md:77-85`、三份 routes 与 archive 维护规则相互一致。
- 启动提示完整：`DELIVERY.md:42-46` 要求唯一启动链、route、权属 current、代码/文档允许路径、整理/归档/索引、历史对象和上报链；`README.md:19-23`、`DELIVERY.md:50-59` 保持当前 Linux 用户自己的环境与实际分配 cwd，不绑定用户名。
- 模型以当前 `DELIVERY.md:31-38` 为准：Supervisor/Reviewer/PM 为 Astra medium，Worker 为 Luna max。正式 Session、辅助 agent、并发和 lifecycle 规则不由历史或记忆反向覆盖。
- `DELIVERY.md:72-77`、`GITHUB.md:49-69` 已把活动 Session 与 worktree/PR 等持久证据区分，并保全异常工作。PM 管 Worker，Supervisor 管 PM；不越级修复。
- `GITHUB.md:34-43,54-63,89-94` 已明确 integrating PM 的普通产品 PR 审阅、合并和收口，Reviewer 不成为常设审批层，Supervisor 只核对高层证据与 provider/consumer 接入。
- 归档依相关性而非“已完成”：`archive/README.md:126-135` 保留原文/接口/验证/阻塞，跨路径由 owning Role 同步索引；无需另建文档机制。

## 交给主任务的同步项

- 主任务已删除提醒与STATUS中的旧锁、过期计数和冗余快照；现只保留当前文档任务、产品裁决和必要返回链。
- `USER_REQUIREMENTS.md:104-113` 与 `USER_DIALOGUE.md`、archive 索引、STATUS 应同轮纳入最新“全面包含所有 Role、用 agent、专门处理文档并一次性改到位”的原始表达及有效要求。
- 新增本报告必须登记 `archive/README.md`；全局总报告应分别列出已读、已修与尚待修订，不能以 541 个 ID 匹配宣称全部文档完成。

这些文件由主任务集成，避免本批越过并行文件 ownership。

## 本批验证与边界

已检查修改文件的 Markdown 本地链接和锚点、`git diff --check`。只改技能、DELIVERY、PM_INDEX、REVIEWER 及本报告；未修改业务代码、用户裁决、Function 数量或正式 Session 并发。没有运行产品测试，因为本批为可逆文档修订。

本批未全文审查 PRODUCT/ARCHITECTURE/REFERENCES、18 PM README、函数正文与 catalog 数据、其他 core 报告及历史任务文件；这些属于其他明确分批，不在本报告中重复宣称覆盖。未 fresh 查询 GitHub/运行中正式 Session，不据文档声称产品已实现或生命周期已闭环。

## 补批：PM00 历史任务全文检查

按主任务追加授权，全文读取 PM00 的全部 20 份 `workers/*.md` 和 1 份根任务说明，共 1731 行；没有以关键词搜索代替阅读。以下是逐文件覆盖：

| 文件 | 行数 |
|---|---:|
| `docs/pm/PM00/c00-f02-open-controller-db-50.md` | 25 |
| `docs/pm/PM00/workers/c00-f01-controller-config-644.md` | 128 |
| `docs/pm/PM00/workers/c00-f02-foreign-keys-correction-130.md` | 33 |
| `docs/pm/PM00/workers/c00-f03-nodes-composition-140.md` | 39 |
| `docs/pm/PM00/workers/c00-f03-run-controller-migrations-78.md` | 47 |
| `docs/pm/PM00/workers/c00-f04-build-controller-172.md` | 57 |
| `docs/pm/PM00/workers/c00-f05-f06-embedded-command-652.md` | 120 |
| `docs/pm/PM00/workers/c00-f05-f06-start-controller-646.md` | 127 |
| `docs/pm/PM00/workers/c00-f05-https-coordinator-650.md` | 110 |
| `docs/pm/PM00/workers/c00-f05-startup-preflight-648.md` | 119 |
| `docs/pm/PM00/workers/c01-f01-migrate-45.md` | 71 |
| `docs/pm/PM00/workers/c01-f02-withtx-52.md` | 52 |
| `docs/pm/PM00/workers/c01-f05-health-48.md` | 40 |
| `docs/pm/PM00/workers/c02-f01-build-router-165.md` | 67 |
| `docs/pm/PM00/workers/c02-f01-c00-f04-node-create-composition-320.md` | 133 |
| `docs/pm/PM00/workers/common-result-error.md` | 80 |
| `docs/pm/PM00/workers/concrete-http-server-631.md` | 105 |
| `docs/pm/PM00/workers/controller-runnable-config-startup-contract-640.md` | 168 |
| `docs/pm/PM00/workers/controller-startup-lifecycle-contract-619.md` | 74 |
| `docs/pm/PM00/workers/dashboard-summary-router-wiring-627.md` | 48 |
| `docs/pm/PM00/workers/http-common-adapters.md` | 88 |

该批保全了接口、Function/Issue/PR、验证与交接，但任务正文缺少统一的历史边界，存在可被误执行的旧指令：

- `common-result-error.md:80` 要求等待 Zcode Reviewer；`http-common-adapters.md:88` 要求普通任务等待正式 Reviewer。这是旧交付记录，不得恢复为本轮流程。
- 根任务 `c00-f02-open-controller-db-50.md:18`、`c00-f02-foreign-keys-correction-130.md:20,33` 仍写 PM 不 merge；`c00-f04-build-controller-172.md:53-55`、`c00-f03-nodes-composition-140.md:38` 记录 Supervisor 合并/终验。历史行为应保留原文，但不能覆盖 integrating PM 当前职责。
- `c00-f05-https-coordinator-650.md:16` 与 `c00-f05-f06-embedded-command-652.md:16-18` 把特定 Linux 用户写成启动检查前提；应明确这是当时任务环境，不能复用为新 Worker 的账号限制。
- `controller-startup-lifecycle-contract-619.md:46,68` 保留单独 ShutdownController 和旧 blocker；`controller-runnable-config-startup-contract-640.md:123` 已在后续合同明确无需独立 stateful ShutdownController，168 行另有旧“Supervisor separately authorizes creation”。`c00-f03-run-controller-migrations-78.md:23` 只含 migration 2001，后续 nodes-composition 已加入 2002。均须通过最新合同/代码消费，不能把前期切片当最终接口。
- 多个任务仍保留 OPEN/unmerged/active/current 文本，这是原交付时刻观察；没有 fresh GitHub/Session 查询，不能将其改成臆测终态，也不能据此启动旧任务。

最终处理：按用户最新删除规则清理PM00旧账号、模型、审批/合并、启动与等待指令，删除被新启动合同完全替代的619任务；其余只保留有效接口及必要验证来源。未删除业务代码。

PM01 的16份、PM02 的26份任务由独立后续agent全文审查并清理，记录见HISTORICAL_WORKERS报告；本批不冒认其阅读。PM00 README 仅定向核对历史索引与任务链接，README 全文覆盖由 PM 文档 agent 独立负责。

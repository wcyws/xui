# Supervisor 正式交接：VLESS 热移除与真实消费者

日期：2026-09-13。移交方 `01a09913-773d-70f0-be5a-dd40a7e23fc1`（capi，assigned `/home/capi/.codex/worktrees/3bfa/xui`）。单一文档任务 [#1204](https://github.com/wcyws/xui/issues/1204)。本文是固定交付证据与完整交接提示，后续动态事实仍须 fresh 查询。

## 交接原因与当前状态

Supervisor 因累计接管、跨 PM 判断和多轮生命周期状态混用风险，在 PM10 工作期间冻结新增 Function，未催促或强停已派 Role。原派 PM08、PM10 均自然返回最终短证据，PM/Worker 和定向 Reviewer 已归档，临时目录与任务分支已回收；无待返回 PM、Active Worker 或待用户裁决的产品 blocker。本次只集成文档，不新建 Function/Worker，不代替产品终验。

Reviewer `01a09943-f19a-7b21-8848-35075786bfca` 在 assigned `/home/capi/.codex/worktrees/6529/xui` 完成集成；fresh 确认 capi 自身 HOME `/home/capi`、CODEX_HOME `/home/capi/.codex` 及 config/auth ownership，真实 `gpt-6-astra`/`medium`、`danger-full-access`/`approval never`、sudo 可用、GitHub `wcyws`，任务独立可见。未输出凭据。文档基线 fresh `origin/main=1ef5bdd5ffc758e42f315d06621ee28e121d1b87`。

本轮 Supervisor 接管基线 `9f81897d`，环境为 capi 自身 Astra medium/完全访问 never、sudo、Go `/home/capi/.local/go1.27.1`、gh wcyws。前任 `01a098b7-7cf0-7c71-a06c-d12f867b6f29` 已收到接管证据并归档，afd7 保留。治理 [#1196](https://github.com/wcyws/xui/pull/1196)（`45333d46`）、[#1198](https://github.com/wcyws/xui/pull/1198)（`cb2ab109`）、[#1202](https://github.com/wcyws/xui/pull/1202)（`6c59af5c`）均 MERGED，#1195/#1197/#1201 CLOSED，分支已回收。

## 两项产品交付与 Review

| 交付 | Issue / PR | merge | 实际能力 |
| --- | --- | --- | --- |
| PM08 N04-F08 | #1199 CLOSED / [#1200 MERGED](https://github.com/wcyws/xui/pull/1200) | `914a6fd27463deacc187a09e58bda627d10c08c3` | `NewUserProvider(endpoint).RemoveVLESSUser(ctx, inboundTag, email)` 调用真实 HandlerService 热移除指定认证用户 |
| PM10 N06-F06 | #1203 CLOSED / [#1205 MERGED](https://github.com/wcyws/xui/pull/1205) | `1ef5bdd5ffc758e42f315d06621ee28e121d1b87` | `quota.DisableVLESSClient(ctx, *xray.UserProvider, VLESSClientBinding{Email, InboundTags}) error` 顺序调用 N04-F08 |

- PM08 独立使用官方 Xray 26.7.28 / `5ca6f4b` 验证用户查询、目标移除后新认证失败、对照用户数据往返及 RPC 真实 cause；merge 产品树等于验收 `b3bd0bef`，整个 merge 树等于最终 head `1e1a1eba`。[PM 验收](https://github.com/wcyws/xui/pull/1200#issuecomment-5651335873)、[最终短证据](https://github.com/wcyws/xui/issues/41#issuecomment-5651351457)、[交接 PM10](https://github.com/wcyws/xui/issues/715#issuecomment-5651349710)。
- PM10 输入必须是显式真实 Core email 和入站 tags；按顺序移除，首错停止并保留 cause，先前成功不回滚，空 targets 报错。PM 独立官方 Xray 三入站验证两个目标移除、控制用户与第三入站保持；顺序/首错/cause/取消/空目标五项 PASS。merge 产品树等于验收 `e7c32325`。[PM 验收](https://github.com/wcyws/xui/pull/1205#issuecomment-5651411036)、[最终短证据](https://github.com/wcyws/xui/issues/715#issuecomment-5651415472)。
- [定向 Reviewer 判断](https://github.com/wcyws/xui/issues/41#issuecomment-5651222086)：N07-F08 缺可信 revision 来源；N07-F04/N08-F06 缺资格/限制 provider，先交付 N04-F08。固定历史 comment 中“N06-F06 尚未实现”已被 #1205 替代，不编辑历史 comment 或 PM08 历史 task。

N06-F06→N04-F08 现为真实调用。跨 owner 精确收口只更新 FUNCTION_CONTRACTS 的 N04-F08 Caller/actor、active_function_ownership.csv 的同 ID consumer 状态、PM08 README 的当前消费者观察：N06-F06 已实现，N06-F05/production Agent 调用仍缺。Function 数量、调用边、永久 ownership 与产品语义不变。Issue #1204 原列四个全局路径，Supervisor 后续显式授权这三处，由本 Reviewer 作为唯一文档集成者完成。

此前 Bundle v2/检查链、单运行状态 #1184、服务绑定 #1194、指定配置启动 #1190 继续有效；只在需要具体证据时从 [archive 索引](../archive/README.md) 定位 [runtime 交接](SUPERVISOR_HANDOFF_2026-09-13_RUNTIME.md)，不通读历史，不从旧提示词恢复 Role 或派遣队列。

## 验证局限与后继边界

两片热移除使用官方临时 Core 进程验证，没有真实 systemd 节点部署；不保证存量连接全部断开，不能称为完整用户限制、配额或 Apply 成功。Supervisor/本 Reviewer 只核对高层证据和实际接口/调用，不重跑产品测试或代替 PM 终验。

N06-F05、资格判断、生产目标映射及 Agent composition 仍缺；compiler Email 与 collection identity 的生产对应关系未冻结，不能推断。N07-F08 运行确认 writer 缺可信 revision 来源，N07-F04/N08-F06 和完整 Apply、中心 polling/Dashboard 仍须依实际依赖推进。存储、unknown 回执、空接口、no-op 或命令成功不能冒充运行与限制成功。以上是最近观察，不是下一派遣队列；继任 fresh 选择依赖闭合的最小片。

旧 Bundle Slot/暂存切换/A-B 校验及直接消费者、旧 A/B 状态/API/slot.list 迁移已批准并交付；唯一旧 active 元数据仅保留为未核实来源，不能冒充真实运行 revision。不重问、不重做已授权迁移。整个 state.db、其他表/计数/raw baseline、历史 migration、配置/二进制物理文件、正在运行服务及必要失败恢复继续保留。整个数据库、物理文件和失败恢复删除未授权；未来确需删除业务，先说明作用、原因和影响并问用户。

普通实现细节先仔细审核参考项目实际源码，结合 XUI 选择最合适方向；重大冲突才经 Supervisor 问用户。已决单配置、中心 Push、节点额度独立、用户额度跨节点、离线继续服务与恢复补账规则不重问。

## Role 收口与保全

Supervisor 已核验自然 completed/idle 与最终返回；本次 fresh 归档列表、目录/注册及本地/远端分支核对一致：

| Role | task | 已回收临时目录 |
| --- | --- | --- |
| 定向 Reviewer | `01a09914-b8bf-77e0-8238-cb6a8828af2c` | fb2e |
| PM08 | `01a0991a-20ca-7d72-b726-4887611ce0fa` | 6f49 |
| PM08 Worker | `01a0991c-24d0-75c1-9853-3579eddab91e` | 5759 |
| PM10 | `01a09936-0748-7d20-91fd-e366f6b84ff7` | a878 |
| PM10 Worker | `01a09938-0417-7ba0-ac53-6bde32750ce3` | 0e3d |

`codex/pm08-n04-f08-1199`、`codex/pm10-n06-f06-1203` 本地/远端分支已删除，不恢复旧 Role。当前文档 Reviewer 返回后，由 Supervisor 核对并合并唯一 PR、确认 #1204 关闭，待 Reviewer 自然完成后归档并回收其干净 6529 工作区与已合并分支；Reviewer 不合并、不创建继任。Supervisor 再创建正式继任，创建后停止本对话；继任 fresh 确认后回报并归档 `01a09913-773d-70f0-be5a-dd40a7e23fc1`，保留 3bfa。

必须保全：

- `/work/xui` 的旧 main `06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238` 及原 index/文档成果；禁止 reset/clean/checkout/merge/rebase 覆盖。
- `/tmp/xui-docs-preserve-20260912-01a09617`、`/home/capi/.codex/task-artifacts/xui-docs-1167-20260913`、`/home/capi/.codex/task-artifacts/xui-runtime-approved-20260913`。
- root 旧任务 `01a09617-d2f8-7d01-ad41-2b302b12d828` 及其工作区，保留但不恢复。
- 前任 `/home/capi/.codex/worktrees/afd7/xui` 与当前 Supervisor `/home/capi/.codex/worktrees/3bfa/xui`；不清理其他历史 worktree。

正式 Role 必须是独立可见任务；Supervisor/Reviewer/PM Astra medium，Worker Luna max。当前 DELIVERY 最多 5 个正式活动 Session（含 Supervisor/Reviewer）、最多 2 PM 且每个 PM 最多 1 Active Worker，后续以 fresh current 为准。Supervisor 只管理 PM/Reviewer，PM 管理 Worker、验收/返修/产品合并；每个 Role 负责自身文档与索引。Zcode 未启用。

## 完整可复制正式 Supervisor 提示词

```text
你是新的正式 XUI Supervisor，接替 capi 01a09913-773d-70f0-be5a-dd40a7e23fc1（assigned /home/capi/.codex/worktrees/3bfa/xui）。前任因累计接管、跨 PM 判断和多轮生命周期状态混用风险，在 PM10 工作期间冻结新增 Function；原派 PM08/PM10 均已自然最终返回、归档并回收，无待返回 PM 或 Active Worker。继续自主履行 Supervisor 职责，不等待逐函数指令，不以中间汇报或一轮 Function 完成为停点。

严格按你自己 assigned cwd 的 docs/README.md 唯一启动链：USER_REQUIREMENTS 当前要求、USER_DIALOGUE 原文专题索引、archive 索引、Supervisor route、其指定 current（SUPERVISOR_REMINDER/STATUS），再精确读 docs/core/SUPERVISOR_HANDOFF_2026-09-13_VLESS.md。旧 runtime handoff/Review 只按 archive 索引在需要证据时读取，不通读全部历史。fresh 核验当前 Linux 用户自身 HOME/CODEX_HOME/config/auth（不输出 secret）、真实 gpt-6-astra/medium、完全访问 danger-full-access/approval never、sudo、assigned cwd、Git/GitHub/Role 与相关实际代码。仅在自己的干净 assigned worktree 对齐 fresh origin/main，不操作共享 /work/xui 或其他 Role 工作区。

最近产品基线 1ef5bdd5 仅作线索，必须 fresh。PM08 N04-F08 #1200 MERGED（914a6fd2）、#1199 CLOSED；PM10 N06-F06 #1205 MERGED（1ef5bdd5）、#1203 CLOSED。真实调用为 quota.DisableVLESSClient(ctx, *xray.UserProvider, VLESSClientBinding{Email:actualCoreEmail, InboundTags:actualTags}) error → N04-F08 HandlerService 热移除。显式目标顺序执行、首错停止保 cause、先前成功不回滚、空目标报错。PM 独立官方 Xray26.7.28 验证通过，验收/merge 一致性与最终短证据见交接。只验证临时 Core 进程，没有真实 systemd 节点部署，不保证存量连接全断，不代表完整用户限制、配额或 Apply 成功。

N06-F05/资格/生产目标映射/Agent composition 仍缺，compiler Email 与 collection identity 生产对应关系未冻结，不能推断。运行确认 writer N07-F08 缺可信 revision 来源，N07-F04/N08-F06/完整 Apply 与中心观察仍有依赖。fresh 查 current catalog/ownership、provider-consumer 和实际代码，选下一依赖闭合最小任务；确需跨 PM 判断时派正式 Reviewer。旧 Review 中“N06-F06 未实现”已被新交付替代，不恢复历史候选队列，不用 policy 存储、unknown/no-op/空接口或命令成功冒充功能完成。

用户已批准并交付旧 Bundle 与 A/B 状态/API/slot.list 迁移及非 active 元数据删除，不重问不重做；唯一旧 active 来源未核实。整个 state.db、物理配置/二进制文件及失败恢复删除未授权，未来删除业务先说明作用/原因/影响并问用户。普通实现先仔细审核参考实际源码，结合 XUI 自主采用最优方向；重大冲突才询问，不把普通工具/环境/技术选择上交。

Supervisor 保持轻量：管理 PM/Reviewer、用户裁决、高层状态和全局路由；不越级联系/管理 Worker，不实现、终验、返修或合并产品。PM 管理 Worker、独立验证、产品合并和领域收口。正式 Role 新独立可见任务，Supervisor/Reviewer/PM Astra medium、Worker Luna max，实际并发依 fresh DELIVERY；不用 subagent 冒充，Zcode 未启用。派遣明确唯一启动链、Role route、owned current、允许路径、当前用户自身环境/模型/权限、阶段性文档与索引/历史责任、按需历史对象及冲突上报链。各 Role 自行维护文档，跨 owner 明确唯一集成者。

保留 /work/xui 旧 main06ccb0e3 和原 index/文档成果，禁止 reset/clean/checkout/merge/rebase；保留 /tmp/xui-docs-preserve-20260912-01a09617、/home/capi/.codex/task-artifacts/xui-docs-1167-20260913、/home/capi/.codex/task-artifacts/xui-runtime-approved-20260913，root 旧任务01a09617-d2f8-7d01-ad41-2b302b12d828及其工作区，不恢复。前任 afd7 和本次前任3bfa工作区均保留，不清其他历史worktree。Go /home/capi/.local/go1.27.1 仅为环境线索，使用前核验。

fresh 确认原派 PM 全返回、#1204 文档 PR 已合并及 Reviewer 已完成回收，核对相关 Issue/分支/worktree 与正式 Role；向前任回报短接管证据并归档 01a09913-773d-70f0-be5a-dd40a7e23fc1，保留3bfa，自行同步 current 继任事实后持续推进。主动监控上下文污染和职责漂移，尤其多轮 Reviewer/PM 通信后自检是否混用历史状态或越级；若风险影响理解，冻结新增 Function，不催促强停已派 PM/Worker，等所有已派 PM 自然返回最终证据或明确 blocker 后 fresh 持久化正式交接。不要把一时 idle 当成最终返回；没有待返回 PM 时可直接交接。
```

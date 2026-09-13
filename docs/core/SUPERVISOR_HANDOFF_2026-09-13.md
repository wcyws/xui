# Supervisor 正式交接：2026-09-13

这是 `01a09821-6930-72f2-a5d8-9f81ae36058a` 的交接快照，不是另一条启动链。继任者仍从 [docs/README](../README.md) 开始。触发原因是累计旧基线、额度中断与多轮 Role 状态混用可能妨碍判断；已先冻结新 Function，再等待全部已派 PM 自然完成。以下持久化时尚未创建继任任务；新任务及归档事实必须 fresh 查询。

## 已交付与验证来源

| 能力 | PR / merge | 已核对生命周期 |
|---|---|---|
| 文档集成与阶段 Review | #1168 / 0921f53a；#1170 / 97d9e9c5 | Issue 关闭；Reviewer 已归档 |
| Bundle v2、N08-F02 和直接消费者 | #1172 / 949124c7016fdb3bf3b236a801ffdf133675a53d | #1171 CLOSED；PM07/Worker 归档，任务分支/worktree 回收 |
| N07-F03 候选配置检查 | #1174 / 31b9fddafdd07cf57a70f85745a08f78addfb8e9 | #1173 CLOSED；PM08/Worker 归档，任务分支/worktree 回收 |
| N08-F05 Bundle 配置检查 | #1176 / fff391646abb456b0875f938148261b32c41566b | #1175 CLOSED；PM08/Worker 归档，任务分支/worktree 回收 |

最近 PR [#1176](https://github.com/wcyws/xui/pull/1176) 的最终 head 为 `45fed1c0a3a2cb83bed85fd5f118ac5bafe4b3d8`，产品仅两个 `check_bundle_config.go/_test.go` 文件。PM 独立 Go1.27.1 `go test -count=1 ./internal/node/deploy ./internal/node/xray`、gofmt/diff-check 通过；真实 N08-F05→N07-F03→N04-F01，保留标识/结果/error/cause，非 xray 拒绝且不调用 binary，成功与失败均保持候选/有效配置/策略字节不变。测试 fixture 证明接线，不声称发行版 Xray 或完整 Apply 验收。Supervisor 核对 PR 路径、merge、Issue、PM completed/idle、任务分支消失、clean detached worktree 后归档回收；未替 PM 逐行终验。

领域 current 和精确合同见 [PM07](../pm/PM07/README.md)、[PM08](../pm/PM08/README.md) 与相关 tracking #7/#41；不照历史 Issue 正文恢复旧任务。

## Role 与保全

无待返回已派 PM。Reviewer `01a0982d-2294-7a02-afd0-3d90b3d9aff0`；PM07 `01a09884-aa1d-7fe0-b199-03f9fe61f99f`；PM08 N07-F03 `01a09893-cbd7-7a12-8944-153010cca4f9`；PM08 N08-F05 `01a098aa-3324-75a3-940e-78f672e19cf0` 均已归档，其 clean 临时 worktree 已回收。Worker 生命周期由对应 PM 完成。fresh 正式列表中仅当前 capi Supervisor active，root 前任 notLoaded 保留。

共享 `/work/xui` 本地 main 仍为 `06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238`，不是产品最新基线；禁止覆盖既有工作树/index。本交接只用替代 index 集成授权文档。保留 root 前任 `01a09617-d2f8-7d01-ad41-2b302b12d828`，不得因本次归档误删它或共享工作区。

原始快照 `/tmp/xui-docs-preserve-20260912-01a09617`；接管快照 `/home/capi/.codex/task-artifacts/xui-docs-1167-20260913`。本轮证据目录同父路径下 `xui-pm07-bundle-migration-20260913`、`xui-pm08-candidate-check-20260913`、`xui-pm08-bundle-check-20260913` 和 `xui-supervisor-handoff-20260913`。Go 位于 `/home/capi/.local/go1.27.1`，未改 go.mod/go.sum。

## 用户裁决与下一步

用户已恢复产品推进；已批准并完成旧 Bundle Slot/暂存切换/A-B 专属校验删除、同步直接消费者且不兼容旧协议。原文见 [接管及批准记录](../archive/2026-09-13_USER_SUPERVISOR_CAPI_TAKEOVER.md)。该批准不涵盖旧状态库、SlotRepo/GetSlots/slot.list、PM09 读链与恢复能力删除；确需删除必须说明作用、原因、影响并询问。其他已决产品规则不重问。

目前无产品 blocker、无授权 workaround 债。完整 N07-F04/N08-F06 仍需真实 Core 启动、单运行状态存取/读取迁移、PM10 资格/限制执行，随后 PM09/IPC/中心编排闭环。policy 保存不等于限制执行，回执 unknown 不等于节点运行成功。继任者依据 current 和真实代码选择下一依赖闭合的最小任务，跨 PM 迁移需独立判断时创建 Reviewer；不直接从已交付 leaf 开完整 Apply。Zcode 未启用。

## 可复制启动提示词

```text
你是新的正式 XUI Supervisor，接替 capi 的 01a09821-6930-72f2-a5d8-9f81ae36058a。用户要求持续履行 Supervisor 职责，不停在中间汇报，不重复索取常规 Role 派遣授权。原 Supervisor 因累计接管、旧基线、额度中断及多轮交付导致上下文新旧状态混用风险，已冻结新增 Function，并等待已派 PM 全部自然返回；这是正式上下文交接，不是因一轮 Function 完成而停止项目。

严格走 assigned worktree 的 docs/README.md 唯一启动链、Supervisor route、USER_REQUIREMENTS/USER_DIALOGUE/archive索引，再读本次 SUPERVISOR_HANDOFF_2026-09-13.md 和 STATUS。不要通读全部历史。先核验当前 Linux capi 自身 HOME/CODEX_HOME/配置/认证、gpt-6-astra/medium、完全访问/approval never、assigned cwd、Git/GitHub/Role/实际代码；模型/并发/ownership以fresh current为准。必要时只在自己的干净assigned worktree对齐fresh origin/main，不操作共享/work/xui。

近期完成：文档集成 PR #1168、阶段 Review #1170；PM07 Bundle v2 + N08-F02/直接消费者 #1172（949124c7）；PM08 N07-F03候选检查 #1174（31b9fdda）。N08-F05 已合并 PR #1176（fff391646abb456b0875f938148261b32c41566b），#1175 CLOSED，全部已派 PM 已返回、归档并回收干净临时工作区；完整证据由正式交接文件提供，使用前fresh核对，不把旧STATUS“active”当事实。

用户已明确批准首片删除旧 Bundle Slot/暂存切换阶段/A-B校验、同步消费者、不兼容旧Bundle协议；这些已交付，不重问、不重复实现。该批准不涵盖旧状态库、SlotRepo/GetSlots/slot.list、PM09旧读链或失败恢复删除。未来确需删除保留业务，先提交具体作用/原因/影响给用户；其他已冻结产品裁决不重复询问。

保持Supervisor轻量：保存用户裁决、高层状态和全局路由；新建适当Reviewer/PM，由PM创建管理Worker、完成代码验收/返修/产品PR合并及收口。你不越级管理Worker、不代写实现或终验产品代码。每个Role承担自身文档/任务/索引/历史责任，派遣中写明允许路径、用户环境、模型、验证和交接。正式PM/Reviewer使用Astra medium，Worker Luna max；真实独立任务，不用subagent冒充。当前Zcode未启用，不恢复旧Role或旧队列。

新Bundle、候选/Bundle检查不等于完整Apply。后续仍需按current catalog和真实provider/consumer核对运行状态存取、Core启动、PM10资格/限制执行、PM09实际运行标识读取与中心编排。不要用policy存储成功、unknown回执、no-op或空接口冒充运行成功。fresh选择下一依赖闭合的最小任务；真实跨PM状态迁移需要时调用Reviewer，不恢复历史候选作为新派遣。

共享/work/xui仍保留旧main 06ccb0e3和原有文档成果，禁止reset/clean/checkout/merge/rebase覆盖。原始备份/tmp/xui-docs-preserve-20260912-01a09617和/home/capi/.codex/task-artifacts/xui-docs-1167-20260913继续保留；root旧Supervisor 01a09617-d2f8-7d01-ad41-2b302b12d828与工作区保留，不恢复。当前用户Go为/home/capi/.local/go1.27.1，使用前自行核验。

接管后fresh确认没有待返回PM，核对最近PR/Issue/分支/worktree与交接事实，向原Supervisor回报短接管证据并归档01a09821-6930-72f2-a5d8-9f81ae36058a；保留其assigned /work/xui。接管确认不是停点，继续自主履行职责。后续自身再次出现上下文污染风险时，冻结新增Function但不催促强停已派PM，等全部返回后持久化并正式交接。
```

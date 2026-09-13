# XUI 当前状态

更新时间：2026-09-13。本文件区分文档裁决与运行事实；Git/GitHub/Role状态使用前必须重新查询。

## 当前任务

- 前轮专门文档任务已收口；用户要求继续履行 Supervisor 职责。当前高层核对后准备单配置 Apply 共享合同的 Reviewer 任务，不恢复旧 PM/Worker/Zcode。
- 上一轮完成产品规格、18PM README与541个原目录函数合同的分批审查；本轮补齐各Role、current治理、PM/Worker和来源边界审查并直接修正文档。覆盖和剩余工作见[审查进度](REVIEW_PROGRESS.md)，不能将函数覆盖等同全部文档已审。
- 默认 Supervisor/Reviewer/PM 为 `gpt-6-astra / medium`，Worker 为 `gpt-5.6-luna / max`；正式生命周期见[DELIVERY](DELIVERY.md)。
- 最新产品裁决：中心持久化并显式Push、节点单运行配置；节点A独立、用户B跨节点。中心离线继续服务并执行已有本地限制，恢复补账与同步，接受可能超额。详见[PRODUCT](PRODUCT.md)。

## 本地事实与完成边界

- 本轮本地代码基线 `06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238`，保留进入任务前已有未提交文档；没有据此声称远端最新。
- 已有Controller启动/HTTP/HTTPS/嵌入SPA、存储、凭据及节点IPC等部分实现；完整SSH接入、单配置应用、全局计量及自治运行链仍需实现与集成验证。各项具体已交付合同由所属PM README承接，不能据旧百分比或历史锁恢复调度。
- 文档修订不等于业务实现已修改、正式Role生命周期已核验或端到端测试已通过；本任务没有重验历史GitHub完成度。

## 下一步

当前 Supervisor 为 `01a09821-6930-72f2-a5d8-9f81ae36058a`，用户于 2026-09-13 指定接替 root 的中断任务。实际 Linux 用户 `capi`，使用自身 HOME/CODEX_HOME 与认证，`gpt-6-astra / medium`、assigned `/work/xui`、完全访问、approval never、sudo 可用。root 前任 `01a09617-d2f8-7d01-ad41-2b302b12d828` 为 systemError，原任务及工作区保留；本轮 PM07 `01a09884-aa1d-7fe0-b199-03f9fe61f99f` 已在独立 worktree `/home/capi/.codex/worktrees/97de/xui` 启动，实际 gpt-6-astra/medium、完全访问、approval never；Worker 生命周期由 PM07 核验与记录；本轮独立 Reviewer `01a0982d-2294-7a02-afd0-3d90b3d9aff0` 已返回结论并完成。更早前任的归档事实只作历史。

两项产品裁决已采用并收敛交接/进度残留：迟报按中心收到时间入新周期；SSH 首次自动记录，密钥或地址变化需 UI 确认。文档集成 [PR #1168](https://github.com/wcyws/xui/pull/1168) 已合并，Issue #1167 已关闭，merge commit `0921f53a807c068008bfa3261e158037831b13b5`；后续 Review 文档也已通过 PR #1170 合并；本轮派遣前 fresh origin/main 为 `97d9e9c527c3be1f10d87f3fdfd9739de3c41eef`。保全情况：前任原始 212 项备份保留，本次接管 214 项状态及文件另存于 `/home/capi/.codex/task-artifacts/xui-docs-1167-20260913`；共享本地 main 仍保留旧代码基线，保持工作树与 main 不被覆盖。集成已保留远端有效交付证据，不恢复旧规划或 Role/Zcode 指令。已合并临时分支 `codex/docs-1167-canonical-integration` 的本地/远端引用均已回收，提交/合并与工作区保留条件见 [Issue #1167](https://github.com/wcyws/xui/issues/1167) 和 PR #1168。本专门文档任务已收口；用户随后要求继续 Supervisor 工作，当前先核对合同迁移与首个派遣切片。

无效旧状态、重复快照和过时指令直接删除；有效证据按[索引](../archive/README.md)查询，不恢复旧任务进行时。

本次集成补回远端4项有效Function及相关交付证据；当前目录534函数/1571点/788边。Task、Snapshot、PATCH、counter和Web已有能力由各PM README的固定SHA证据承接，不把旧本地代码基线当远端状态。

下一项为[阶段 Review](REVIEW_2026-09-13_APPLY_CONTRACT.md)提出的 PM07 `BUNDLE-CONTRACT + N08-F02` 及现有直接消费者迁移。Reviewer 已完成；用户纠正的常规派遣等待已取消。用户已明确同意首片删除旧 Slot/切换字段、stage-slot/switch 阶段及 A/B 校验，并同步直接消费者、不给旧 Bundle 协议新增兼容层。该范围删除已经批准，PM07 按 Issue #1171 实现；旧状态库/slot.list/PM09 读链和恢复能力不在首片范围。完整 Apply 仍依赖 PM08 运行状态与 PM10 限制执行，不以本片宣称完成。

本次协调见 [Issue #1169](https://github.com/wcyws/xui/issues/1169)。删除策略已批准，PM07 冻结 wire/精确允许路径并管理 Worker；Supervisor 不越级实现或终验。Reviewer 的 Go 环境未就绪，报告未宣称测试通过，后续由 owning PM 解决工具链。

本次 Reviewer 正式任务已归档，干净临时 worktree 已回收；root 前任任务和共享 `/work/xui` 保留。

首片任务：[Issue #1171](https://github.com/wcyws/xui/issues/1171)。本次为新 PM07 独立任务，管理自己的 Worker、单一产品分支/PR、验收及合并收口；Supervisor 只核对短证据与高层生命周期。批准不等于已实现，完成状态必须核对该 Issue/PR 与真实 Role。

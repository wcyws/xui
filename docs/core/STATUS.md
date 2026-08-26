# XUI 当前状态

- 文档版本：v3.7 P0
- 更新时间：2026-08-26
- GitHub：`wcyws/xui`
- 当前阶段：Controller 已可运行；Node IPC、deployment、流量/配额与自治主链尚未整体闭环。

## 当前工作锁

- 正式 Supervisor Session `01a03979-0942-7da0-ab96-f4d829d41489` 位于 root saved project/host，系统分配
  worktree `/root/.codex/worktrees/1f21/xui`。本 Session 已从唯一启动链 fresh 接管，并在用户纠正后继续
  推进 N08-F03；没有跨 Linux 用户 fallback。
- 正式 PM08 Session `01a039a4-6490-7f30-b28e-e0d7bd573959` 已返回 N08-F03 最终短证据包；唯一 Worker
  Session `01a039ba-1333-7992-be59-3103b82c1efb` 已归档，Worker worktree、产品与 closeout branches 均已
  回收。fresh task 列表无 Active Reviewer、PM 或 Worker。
- 用户要求 N08-F03 完整收口后正式交接；当前冻结全部新调度，只完成全局 current 持久化和同 root 用户/
  项目环境的 Supervisor 换届。token/usage 不可用时报告 blocker，不得跨用户 fallback。

## 当前 blocker 与下一步

1. N08-F03 已通过 Function Issue #786、产品 PR #787 与 PM closeout PR #788 合入
   `main@7a391ca5d1487fb354e0e6400af6fd23d7fdad93`；accepted product head 为
   `8016156d9fc3bcde67236fd81a398a5085b09a24`。PM07 Bundle JSON 经完整 decode 后按 known Kind 写入本次独占
   staging，并返回 PM08-local `ExtractReport`；失败清理整树，成功 ownership 交给 future N02-F09 外围
   cleanup。无遗留 blocker、workaround 或 functional technical debt，N02-F09 尚未实现。
2. N08-F04 已通过 Issue #778、产品 PR #779 与 PM closeout PR #780 闭环；PM08 strict decode/validate
   PM10 typed contract 后只调用 N03-F23，三值、失败停止、store 单次调用及 usage/counter 不变已闭环。
3. fresh call edges 显示 PM10 C23-F09 直接依赖 PM04 C09-F08，C09-F08 又依赖尚未进入 `main` 的 PM04
   C01-F18。C01-F18 已有 open Zcode Issue #220 / PR #221；Zcode 未经用户当轮明确启用不得读取、恢复、
   管理或重复实现，因此这条 Controller policy 链当前冻结。其余顺序为 C01-F18 → C09-F08 →
   C23-F01/C23-F09 → C19-F01 → N02-F09 → identity/report contract → N05-F01。
4. N01-F01 仍受 N01-F03 及 N05-F01/N06-F01/N09-F04/N12-F06 阻塞。N04-F02 `StartSlot` 仍缺真实
   CoreSlot/systemd environment/symlink 合同；N02 仍无 accept/serve loop、startup composition 和用户可达 IPC。

下一步只做正式 Supervisor 交接，并严格保持当前 root 用户/saved project/host；若该用户无可用 token，报告
handoff blocker，不得切换其他用户。继任者从唯一启动链与本 current fresh 接管，先核验 Session、main、
GitHub、Active Role、token、open Zcode metadata、N08-F03 merged code 与 N02-F09/C23 依赖；没有用户新裁决前
保持 Zcode 未启用。handoff prompt 只作路由索引，不覆盖本文件或 fresh 事实。

## 与 N05-F01 相关的已完成前置

| 能力 | Fresh 合并证据 | 当前边界 |
| --- | --- | --- |
| N05-F02 stat name parser | #716 / #717 / `32231e1` | pure leaf，尚未接入 collector |
| N05-F03 raw delta | #722 / #723 / `6c4161f` | 保留历史累计，尚未接入 collector |
| N04-F06 Xray stats query | #734 / #739 / `1083beb` | 真实 loopback gRPC provider |
| N04-F10 Xray boot identity | #753 / #754 / `297dc07` | 真实 process identity provider |
| N05-F05 三种计量模式 | #752 / #756 / `57813c5` | pure node usage 计算 |
| N03-F10 counter baseline read | #757 / #758 / `e1b9588` | 真实 SQLite read |
| N03-F12/N05-F04 raw+boot 原子写回 | #759 / #760 / `a8c4f6a` | 单次原子累计并更新 baseline |
| N03-F23/N03-F24 current policy | #768 / #769 / #770 / #774 / `c5def76` | 已实现并完成 PM 证据回传与文档收口 |

上述已完成任务的 Worker、产品 branch 和 worktree 均已回收；详情由对应 PM current、Issue/PR 和 Git 历史
保留，本文件不复制完整流水账。

## Fresh 统计线索

- active catalog：543 Functions / 1602 points / 649 call edges。
- 保守完成进度：70/543 Functions（12.89%）、192/1602 points（11.99%）。合同纠正、文档与 bounded
  slice 不重复计数。
- tracking #715 保持 OPEN；接管时 fresh 非 Zcode、非 Dependabot open 产品 PR 为空。
- 共享 `/work/xui` fresh 只读核验为 clean `main@06ccb0e33bb68a2cf5fcdfdeac04c97fa290f238`，落后
  `origin/main@7a391ca5d1487fb354e0e6400af6fd23d7fdad93` 149 commits；不得在该共享 worktree 修改或切分支。
- Zcode 未经用户当轮明确启用，不得读取、恢复或管理。

## 已完成阶段基线

- Controller 已具备真实 SQLite、Node/Credential repository、HTTP/API/SPA、HTTP/HTTPS lifecycle、
  compile-time embedded SPA 与 retained production binary smoke。
- Node 已具备 state DB/meta、Bundle inspect/target validation/extraction、基础 IPC command leaves、Xray
  stop/restart/status/boot-id/log/stats leaves；这些能力不代表完整 Agent runtime 或 deployment 主链。
- 完整历史证据按需从 PM current、GitHub 和 [`archive/README.md`](../archive/README.md) 精确读取；不得把
  旧 checkpoint 当 live truth。

## 状态维护规则

本文件只保存当前阶段、工作锁、真实 blocker、下一步和近期仍被消费的证据。整理频率与有效完成标准只由
[`DELIVERY.md`](DELIVERY.md#文档与完成责任) 规定；不得继续追加已收口 Function 的完整流水账。
